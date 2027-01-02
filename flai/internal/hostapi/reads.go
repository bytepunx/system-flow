package hostapi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/metrics"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/statsread"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The dashboard's reads that a command also prints (S-0159): until then
// each started flai and read its --json, and the dashboard asks for some of
// them at every change. They are answered here, in flai serve's process,
// from the code the command prints with, and with what flai's answer was:
// the command's JSON as data, the warnings it logged, and its failure read
// as a failure of the process was, so the dashboard sees no difference.

// work is one read: what the command computes, given the project, the
// runner its git goes through, and the logger its warnings go to.
type work func(r execx.Runner, repo *workitem.Repo, log *slog.Logger) (any, error)

// answer runs a read under the phase named for it and returns what the
// command would have answered.
func answer(ctx context.Context, p channel.Project, phase string, w work) (any, *channel.Error) {
	done := perf.Track(ctx, "repo.open")
	repo, err := workitem.Open(p.Root)
	done()
	if err != nil {
		return nil, failed(err)
	}
	r := execx.Timed(ctx, execx.System{})
	repo.Git = r
	var events bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&events, &slog.HandlerOptions{Level: slog.LevelWarn}))
	done = perf.Track(ctx, phase)
	v, err := w(r, repo, log)
	done()
	ran := Ran{Events: logged(&events)}
	if err != nil {
		ran.Exit = 1
		ran.Events = append(ran.Events, map[string]any{"level": "FATAL", "msg": "command failed", "err": err.Error()})
		return outcome(ran, nil, nil)
	}
	if ran.Stdout, err = json.Marshal(v); err != nil {
		return nil, failed(err)
	}
	return outcome(ran, nil, nil)
}

// logged reads back the events a read logged, as ExecRunner reads a flai's.
func logged(b *bytes.Buffer) []map[string]any {
	var out []map[string]any
	sc := bufio.NewScanner(b)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var ev map[string]any
		if json.Unmarshal(sc.Bytes(), &ev) == nil {
			out = append(out, ev)
		}
	}
	return out
}

// idOnly decodes {"id": ...} and checks it is an item's ID.
func idOnly(raw json.RawMessage) (string, *channel.Error) {
	in, e := decode[struct {
		ID string `json:"id"`
	}](raw)
	if e != nil {
		return "", e
	}
	return in.ID, needID(in.ID)
}

// storyPullRequest is what forge.status answers: the story, its pull
// request as flai serve last read it, nil when it has read none, what flai
// last did for its branch, nil when it has pushed nothing, whether a push is
// due, and while one is, the operator's push as a served action (S-1042).
type storyPullRequest struct {
	Story       string         `json:"story"`
	PullRequest *forge.Status  `json:"pull_request"`
	Push        *keptPush      `json:"push"`
	PushDue     bool           `json:"push_due"`
	Actions     []ServedAction `json:"actions,omitempty"`
}

// keptPush is what flai last did for a story's branch under pull-request
// acceptance, the keys of serve.ForgeState the review page needs, read from
// the file flai serve keeps it in; hostapi reads it itself because serve
// imports hostapi.
type keptPush struct {
	Outcome     string `json:"outcome"`
	Reason      string `json:"reason,omitempty"`
	At          string `json:"at"`
	LastPushed  string `json:"last_pushed,omitempty"`
	PushedAt    string `json:"pushed_at,omitempty"`
	Forced      bool   `json:"forced,omitempty"`
	PullRequest int    `json:"pull_request,omitempty"`
	URL         string `json:"url,omitempty"`
	Thread      string `json:"thread,omitempty"`
}

// The outcomes of a kept push after which another is due: serve.ForgeFailed
// and serve.ForgeSkipped.
const (
	pushFailed  = "failed"
	pushSkipped = "skipped"
)

// keptPushPath is where flai serve keeps what it last did for story's
// branch under cacheDir, as serve.ForgeStatePath names it.
func keptPushPath(cacheDir, story string) string {
	return filepath.Join(cacheDir, "forge", story+".json")
}

// readKeptPush is what flai last did for story's branch under cacheDir, nil
// when it has pushed nothing, with paths in a failure given relative to root.
func readKeptPush(root, cacheDir, story string) (*keptPush, error) {
	path := keptPushPath(cacheDir, story)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New(inRepo(root, fmt.Errorf("read what flai last pushed for %s at %s: %w; check that the project's .flai-cache is readable", story, path, err)))
	}
	var st keptPush
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, errors.New(inRepo(root, fmt.Errorf("read what flai last pushed for %s at %s: %w; delete it, and flai records the next push afresh", story, path, err)))
	}
	return &st, nil
}

// keptPullRequest is story's kept pull request status under cacheDir,
// without its events, with paths in a failure given relative to root.
func keptPullRequest(root, cacheDir, story string) (storyPullRequest, error) {
	st, ok, err := forge.ReadStatus(cacheDir, story)
	if err != nil {
		return storyPullRequest{}, errors.New(inRepo(root, err))
	}
	out := storyPullRequest{Story: story}
	if ok {
		st.Events = nil
		out.PullRequest = &st
	}
	return out, nil
}

// storyForge is what forge.status answers for it in repo at root: its kept
// pull request and push, and whether a push is due, with the operator's push
// served for host while it is. A push is due when the project accepts
// through pull requests, it is in a state its acceptance leaves from, and
// flai holds no push for it or its last failed or was skipped. It reads only
// what flai serve keeps, never git or the forge.
func storyForge(host Host, root string, repo *workitem.Repo, it *workitem.Item) (storyPullRequest, error) {
	out, err := keptPullRequest(root, repo.CacheDir(), it.ID)
	if err != nil {
		return storyPullRequest{}, err
	}
	if out.Push, err = readKeptPush(root, repo.CacheDir(), it.ID); err != nil {
		return storyPullRequest{}, err
	}
	again := out.Push == nil || out.Push.Outcome == pushFailed || out.Push.Outcome == pushSkipped
	out.PushDue = again && repo.Manifest.Acceptance.PullRequest() && repo.Flow().AwaitsAcceptance(it.Type, it.Status)
	if out.PushDue {
		out.Actions = serveActions(host, root, []actions.Action{actions.PushStory(it.ID)})
	}
	return out, nil
}

// servedPublishing is publish.preview's answer while the clone lags its
// remote: what preview.Publish answers, with the remote's actions served.
type servedPublishing struct {
	*preview.Publishing
	Remote servedRemote `json:"remote"`
}

// servedRemote is a release.RemoteTags with its actions as the host API
// serves them for the project (ADR-0402 § 1).
type servedRemote struct {
	*release.RemoteTags
	Actions []ServedAction `json:"actions"`
}

// flights shares one computation between the requests that ask for the same
// answer while it runs (S-0607): the dashboard asks for stats.get again on
// every item change, often twice within a few seconds. Each table of
// methods has its own.
type flights struct {
	mu sync.Mutex
	m  map[string]*flight
}

// flight is one computation in progress and, once done is closed, its answer.
type flight struct {
	done chan struct{}
	v    any
	err  *channel.Error
}

// flightHook, when a test sets it, is called with false as a shared
// computation starts and with true as a request joins one in progress.
var flightHook func(joined bool)

// do answers with the computation in flight for key, or starts compute for
// it. compute runs under context.WithoutCancel(ctx), so the end of the
// request that started it does not end it for the others; each request
// stops waiting when its own ctx ends. Once it ends, the key is gone, so a
// later request computes again and no answer is ever kept. A request that
// joins records the time it waited under phase; the one that started it
// records what compute records.
func (f *flights) do(ctx context.Context, key, phase string, compute func(context.Context) (any, *channel.Error)) (any, *channel.Error) {
	hook := flightHook
	f.mu.Lock()
	if f.m == nil {
		f.m = map[string]*flight{}
	}
	fl, joined := f.m[key]
	if !joined {
		fl = &flight{done: make(chan struct{})}
		f.m[key] = fl
		go func(ctx context.Context) {
			if hook != nil {
				hook(false)
			}
			fl.v, fl.err = compute(ctx)
			f.mu.Lock()
			delete(f.m, key)
			f.mu.Unlock()
			close(fl.done)
		}(context.WithoutCancel(ctx))
	}
	f.mu.Unlock()
	if joined {
		if hook != nil {
			hook(true)
		}
		defer perf.Track(ctx, phase)()
	}
	select {
	case <-fl.done:
		return fl.v, fl.err
	case <-ctx.Done():
		return nil, failed(ctx.Err())
	}
}

func readMethods(now func() time.Time, host Host) map[string]channel.Method {
	stats := &flights{}
	return map[string]channel.Method{
		// item.show: what flai edit --show prints, an item's own words and
		// the hash an edit gives back (S-0085).
		"item.show": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			id, e := idOnly(raw)
			if e != nil {
				return nil, e
			}
			return answer(ctx, p, "item.show", func(_ execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
				return itemedit.Show(repo, id)
			})
		},

		// item.move.preview: what cancelling an item would take with it, as
		// flai move <id> cancelled --dry-run prints it (ADR-0028).
		"item.move.preview": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			id, e := idOnly(raw)
			if e != nil {
				return nil, e
			}
			by := owner(p)
			return answer(ctx, p, "cancel.preview", func(r execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
				it, err := repo.Get(id)
				if err != nil {
					return nil, err
				}
				// flai validates the move before it lists anything, and a
				// cancellation needs a reason
				return preview.Cancel(r, repo, it, by, "preview", now())
			})
		},

		// accept.preview: what would block an acceptance, as flai accept
		// --dry-run prints it, the tiers marked queue that did not run at the
		// story's head among them while the merge queue batches (ADR-0221),
		// and the blocker kluster while the kluster host action is on and the
		// story's namespace was not deployed, or its checks did not pass, at
		// its head (ADR-0254 §5a). For a story the operator's Accept would
		// enqueue, while the queue batches and is not held, it lists no
		// verify_behind_main and names the stale tiers the batch runs
		// instead; a queue state that cannot be read counts as held
		// (ADR-0308). For a story waiting in the state before the validating
		// lane it previews the operator's approval, naming the lane under
		// approves, and holds on none of these (ADR-0399). agreement is the
		// delegate's to the protected paths the story changes, while it
		// stands, and delegate_settings the delegate's settings it changes,
		// which the operator alone accepts (ADR-0433 §7).
		"accept.preview": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			id, e := idOnly(raw)
			if e != nil {
				return nil, e
			}
			by := owner(p)
			return answer(ctx, p, "accept.preview", func(r execx.Runner, repo *workitem.Repo, log *slog.Logger) (any, error) {
				it, err := repo.Get(id)
				if err != nil {
					return nil, err
				}
				batches := mergequeue.Batches(host.enabled(ActionMergeQueue, p.Root), repo.Manifest, repo.Flow())
				held := false
				if batches {
					st, err := mergequeue.ReadState(repo.CacheDir())
					held = err != nil || st.Held
				}
				return preview.AcceptWith(r, repo, it, by, now(), log, preview.AcceptOptions{Approval: true, QueueBatches: batches, QueueHeld: held,
					KlusterOn: host.enabled(ActionKluster, p.Root), ChecksOn: host.enabled(ActionChecks, p.Root),
					DelegateOn: func() (bool, error) { return host.enabled(ActionDelegate, p.Root), nil }})
			})
		},

		// stream.diff: a story branch against the main branch, as flai
		// stream diff prints it (S-0041).
		"stream.diff": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			id, e := idOnly(raw)
			if e != nil {
				return nil, e
			}
			return answer(ctx, p, "stream.diff", func(r execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
				it, err := repo.Get(id)
				if err != nil {
					return nil, err
				}
				return storygit.StoryDiff(r, repo, it.ID)
			})
		},

		// forge.status: a story's pull request, its required checks and its
		// reviews, as flai serve last read them from the forge (S-0394,
		// ADR-0167), and what flai last did for its branch, whether a push is
		// due, and while one is, Push to the forge as a served action
		// (S-1042). It reads only the kept state, never the forge or git, so
		// it needs no host action.
		"forge.status": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			id, e := idOnly(raw)
			if e == nil {
				e = needStory(id)
			}
			if e != nil {
				return nil, bad("%s; forge.status reads a story's pull request, so give a story's ID, such as S-0001", e.Message)
			}
			return answer(ctx, p, "forge.status", func(_ execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
				it, err := repo.Get(id)
				if err != nil {
					return nil, err
				}
				return storyForge(host, p.Root, repo, it)
			})
		},

		// order.by: the ready column's order by a policy, as flai order --by
		// <policy> prints it (S-0217). An empty policy is the manifest's
		// orchestration.policy, fifo when it sets none. It never applies the
		// order, which is a write.
		"order.by": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			in, e := decode[struct {
				Policy string `json:"policy"`
			}](raw)
			if e != nil {
				return nil, e
			}
			if in.Policy != "" && !slices.Contains(workitem.OrderPolicies, in.Policy) {
				return nil, bad("policy must be one of %s", strings.Join(workitem.OrderPolicies, ", "))
			}
			return answer(ctx, p, "order.by", func(_ execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
				policy := in.Policy
				if policy == "" {
					policy = repo.Manifest.Orchestration.PolicyOrDefault()
				}
				got, _, _, err := repo.ReadyOrderByPolicy(policy)
				return got, err
			})
		},

		// promote.candidates: the backlog stories that could go to ready and
		// why each other one cannot, as flai promote --candidates prints them
		// (S-0217); limit caps the candidates, 0 for all.
		"promote.candidates": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			in, e := decode[struct {
				Limit int `json:"limit"`
			}](raw)
			if e != nil {
				return nil, e
			}
			if in.Limit < 0 {
				return nil, bad("limit is a number of candidates, 0 for all")
			}
			return answer(ctx, p, "promote.candidates", func(_ execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
				return repo.PromotionCandidates(in.Limit)
			})
		},

		// release.evaluate: whether the release policy is met, with its
		// figures, as flai release --evaluate prints it (S-0217).
		"release.evaluate": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, e
			}
			return answer(ctx, p, "release.evaluate", func(r execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
				if err := execx.Require(r, "git", "What is released is read from git tags; install git."); err != nil {
					return nil, err
				}
				return release.EvaluateRepo(r, repo.Root, repo.Manifest, repo)
			})
		},

		// stats.get: flow metrics, as flai stats prints them.
		"stats.get": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			in, e := decode[struct {
				Since  string `json:"since"`
				Type   string `json:"type"`
				By     string `json:"by"`
				Bucket string `json:"bucket"`
			}](raw)
			if e != nil {
				return nil, e
			}
			if in.Since != "" && !sinceValue.MatchString(in.Since) {
				return nil, bad("since is a number and d, w, or h")
			}
			if !itemType[in.Type] {
				return nil, bad("type must be epic, story, or task")
			}
			if in.By != "" && in.By != "nature" && in.By != "type" && in.By != "parent" {
				return nil, bad("by must be nature, type, or parent")
			}
			if in.Bucket != "" && in.Bucket != metrics.BucketHour && in.Bucket != metrics.BucketDay && in.Bucket != metrics.BucketWeek {
				return nil, bad("bucket must be hour, day, or week")
			}
			since := in.Since
			if since == "" {
				since = metrics.DefaultWindow
			}
			// the same report asked for while one is computed gets that one
			key := strings.Join([]string{p.Root, since, in.Type, in.By, in.Bucket}, "\x00")
			return stats.do(ctx, key, "stats.compute", func(ctx context.Context) (any, *channel.Error) {
				return answer(ctx, p, "stats.compute", func(r execx.Runner, repo *workitem.Repo, log *slog.Logger) (any, error) {
					window, err := metrics.ParseWindow(since)
					if err != nil {
						return nil, err
					}
					if err := metrics.CheckBucket(in.Bucket, window); err != nil {
						return nil, err
					}
					items, opt, err := statsread.Read(r, repo, log)
					if err != nil {
						return nil, err
					}
					opt.Now, opt.Since, opt.Type, opt.By, opt.Bucket = now(), window, in.Type, in.By, in.Bucket
					return metrics.Compute(items, opt), nil
				})
			})
		},

		// ledger.get: the decision ledger, with what the host knows of the
		// delegate (S-1140).
		methodLedger: ledgerGet(now, host),

		// main.status: how git stands in the main checkout, asked of the clone
		// alone (S-1096).
		methodMainStatus: mainStatusRead(host),

		// publish.preview: everything release.Pending would release, without
		// changing anything, so the board can show it before the operator
		// asks for it (S-0087). While the clone lags its remote, the remote
		// carries the button that takes its commits, served (S-1096).
		"publish.preview": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, e
			}
			return answer(ctx, p, "release.pending", func(r execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
				pub, err := preview.Publish(r, repo)
				if err != nil || pub.Remote == nil || len(pub.Remote.Actions) == 0 {
					return pub, err
				}
				return servedPublishing{Publishing: pub, Remote: servedRemote{RemoteTags: pub.Remote, Actions: serveActions(host, p.Root, pub.Remote.Actions)}}, nil
			})
		},
	}
}
