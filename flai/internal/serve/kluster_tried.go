package serve

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// What the kluster pass last tried for each story's namespace, kept in a file
// per namespace, so that a look does not try a head again where it was tried.

// klusterTried is what the pass last did for a story's namespace, kept in
// klusterTriedPath, so that a head is tried once in a state, State, whether
// a record was written or the deploy was refused before it, and a failed
// teardown is tried again only once the story has moved to another column
// than Teardown names. Outcome is the deploy's, passed or failed; for a checks
// run alone it is running until the run ends and passed after, the run's own
// outcome being in the namespace's record, or refused when no check ran. It
// keeps too the send back a failure at Head made of the story, if one did. A
// file from before State was kept has none, and stands for every state.
type klusterTried struct {
	Story    string           `json:"story"`
	Head     string           `json:"head,omitempty"`
	State    string           `json:"state,omitempty"`
	Outcome  string           `json:"outcome,omitempty"`
	Teardown string           `json:"teardown,omitempty"` // the story's column when a teardown failed
	SentBack *klusterSentBack `json:"sent_back,omitempty"`
	At       time.Time        `json:"at"`
}

// klusterSentBack is the pass's send back of a story from a state whose runs
// name a cluster step, review in the baseline, along the workflow's
// transition with the send-back effect out of it, to in-progress in the
// baseline, after its deploy or its checks run failed (ADR-0254 §5a,
// ADR-0301, ADR-0312 §4): the head it failed at, the thread it opened or
// added to, the move's reason, the state it moved the story to, and the
// move's time, to the second, as the story's transition keeps it. The next
// deploy the story's return to the state queues writes what the pass tried
// afresh, without it.
type klusterSentBack struct {
	Head   string    `json:"head"`
	Thread string    `json:"thread"`
	Reason string    `json:"reason"`
	To     string    `json:"to,omitempty"`
	At     time.Time `json:"at"`
}

// klusterKept is whether it stands where the send back t records put it:
// not archived, its newest move by flai at or after the send back, to the
// state the send back moved it to. Such a story's agent is started on the
// send back's thread; once it moves on, to review, cancelled, or anywhere
// else, or someone else moves it back, it is not. Its namespace stays either
// way while it is underway (ADR-0292 §3). A send back kept before its state
// was, by a flai serve that ran only the baseline, is judged by the baseline:
// its newest move a move with the send-back effect.
func klusterKept(it *workitem.Item, t klusterTried) bool {
	n := len(it.Transitions)
	if t.SentBack == nil || it.Archived || n == 0 {
		return false
	}
	last := it.Transitions[n-1]
	at, err := time.Parse(workitem.TimeFormat, last.At)
	if err != nil || last.By != sendBackBy || at.Before(t.SentBack.At) || last.To != it.Status {
		return false
	}
	if t.SentBack.To != "" {
		return it.Status == t.SentBack.To
	}
	return n > 1 && baselineFlow.Gives(it.Type, it.Transitions[n-2].To, last.To, workflow.EffectSendBack)
}

// triedIn reports whether t's head was tried in state: t names state, or
// no state, as a file from before State was kept.
func (t klusterTried) triedIn(state string) bool {
	return t.State == "" || t.State == state
}

// klusterTriedPath is where the pass keeps what it last did for namespace ns.
func klusterTriedPath(root, ns string) string {
	return filepath.Join(kluster.Dir(root), "serve", ns+".json")
}

func readKlusterTried(root, ns string) (klusterTried, bool) {
	data, err := os.ReadFile(klusterTriedPath(root, ns))
	if err != nil {
		return klusterTried{}, false
	}
	var t klusterTried
	if json.Unmarshal(data, &t) != nil {
		return klusterTried{}, false
	}
	return t, true
}

func writeKlusterTried(root, ns string, t klusterTried) error {
	path := klusterTriedPath(root, ns)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("make the folder of flai serve's kluster jobs: %w", err)
	}
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return fmt.Errorf("encode what flai serve did for %s: %w", ns, err)
	}
	if err := atomicfile.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write what flai serve did for %s: %w", ns, err)
	}
	return nil
}

// klusterTriedNamespaces are the story namespaces the pass has tried, by
// their tried files, with the story each names.
func klusterTriedNamespaces(root string) map[string]string {
	files, _ := filepath.Glob(filepath.Join(kluster.Dir(root), "serve", "*.json"))
	out := map[string]string{}
	for _, f := range files {
		ns := strings.TrimSuffix(filepath.Base(f), ".json")
		if t, ok := readKlusterTried(root, ns); ok && t.Story != "" {
			out[ns] = t.Story
		}
	}
	return out
}

// tried keeps t as what the pass last did for its story's namespace in
// repo's main checkout; a failure to keep it is logged.
func (p *klusterPass) tried(repo *workitem.Repo, t klusterTried) {
	ns, _ := kluster.StoryNamespace(t.Story)
	if err := writeKlusterTried(mainCheckout(repo), ns, t); err != nil {
		p.o.Logger.Warn("kluster job not recorded", "component", "serve", "root", p.e.Root, "story", t.Story, "err", err.Error())
	}
}

// ranChecks keeps that j, a checks run alone the looks queued, has ended: what
// was tried at its head no longer says it is running, a send back the run
// made kept with it, but passed, the run's own outcome being in the
// namespace's record, or refused when outcome says that no check ran.
func (p *klusterPass) ranChecks(repo *workitem.Repo, j klusterJob, outcome string) {
	ns, _ := kluster.StoryNamespace(j.story)
	t, ok := readKlusterTried(mainCheckout(repo), ns)
	if !ok || t.Head != j.head || t.Outcome != kluster.OutcomeRunning {
		return
	}
	t.Outcome = kluster.OutcomePassed
	if outcome == kluster.OutcomeRefused {
		t.Outcome = kluster.OutcomeRefused
	}
	p.tried(repo, t)
}

// untried puts what the pass tried for story's namespace back as it stood
// before a job flai serve's stop cut: before, or nothing when had says there
// was none, so the next serve's first look queues the cut one again at the
// same head (ADR-0335 §2). What was tried keeps a head for a job that ended,
// and, as running, for a checks run alone under way, which a killed flai
// serve leaves so and lookReview counts as not tried.
func (p *klusterPass) untried(repo *workitem.Repo, story string, before klusterTried, had bool) {
	if had {
		p.tried(repo, before)
		return
	}
	ns, _ := kluster.StoryNamespace(story)
	p.forget(mainCheckout(repo), ns)
}

// forget removes what the pass tried for namespace ns.
func (p *klusterPass) forget(root, ns string) {
	if err := os.Remove(klusterTriedPath(root, ns)); err != nil && !errors.Is(err, os.ErrNotExist) {
		p.o.Logger.Warn("kluster job's record of what flai serve tried not removed", "component", "serve", "root", p.e.Root, "namespace", ns, "err", err.Error())
	}
}
