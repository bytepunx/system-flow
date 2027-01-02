package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/ledger"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// methodLedger is the read of the decision ledger (S-1140, ADR-0433 § 10):
// what needs the operator, what the delegate decided for them, and what of that
// is done. It takes nothing, and answers the object flai ledger --json prints,
// each line with its card. What the host cannot tell is among its problems.
const methodLedger = "ledger.get"

// ledgerGet is ledger.get, with what host says of the delegate.
func ledgerGet(now func() time.Time, host Host) channel.Method {
	return func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
		if _, e := decode[struct{}](raw); e != nil {
			return nil, e
		}
		return answer(ctx, p, methodLedger, func(r execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
			on := func(action string) func() (bool, error) {
				return func() (bool, error) { return host.enabled(action, p.Root), nil }
			}
			l, err := ledger.Open(r, repo, now(), ledger.Host{Delegate: on(ActionDelegate), Orchestrator: on(ActionOrchestrate), Undecided: func() ([]ledger.Undecided, error) {
				if host.Undecided == nil {
					return nil, errors.New("what became of the delegate's runs is not known, since no flai serve answers here")
				}
				return host.Undecided(repo, true)
			}})
			if err != nil {
				return nil, err
			}
			l.AddCards()
			return l, nil
		})
	}
}

// methodOverrule is the operator's answer in place of the delegate's newest
// decision on a thread (S-1140, ADR-0433 § 10). No host action gates it, as
// none gates a reply.
const methodOverrule = "thread.overrule"

func init() { registerWrites(fixedTable(overruleSpecs)) }

// overruleSpecs is the table of thread.overrule. It asks for the time of the
// decision, which the command does not, so that nobody overrules a decision
// they did not see. A draft story flai check refuses is Refused, with its
// findings.
func overruleSpecs() map[string]spec {
	return map[string]spec{methodOverrule: {exits: map[int]int{4: Refused}, dir: overruleDir, build: func(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
		in, e := decode[struct {
			ID         string `json:"id"`
			Answer     string `json:"answer"`
			Decision   string `json:"decision"`
			Preference string `json:"preference"`
			Applies    string `json:"applies"`
		}](raw)
		if e != nil {
			return nil, "", e
		}
		if !threadID.MatchString(in.ID) {
			return nil, "", bad("%q is not a thread", in.ID)
		}
		if strings.TrimSpace(in.Answer) == "" {
			return nil, "", bad("answer is required: what holds in place of the decision")
		}
		if _, err := time.Parse(workitem.TimeFormat, in.Decision); err != nil {
			return nil, "", bad("decision is required: the time of the decision you read, such as 2027-01-02T09:30:00Z, which ledger.get gives as the line's decision")
		}
		preference, applies := text(in.Preference), text(in.Applies)
		if applies != "" && preference == "" {
			return nil, "", bad("applies says when a preference applies: give preference too, or leave it out")
		}
		args := []string{"thread", "overrule", in.ID, "--by=" + owner(p), "--decision=" + in.Decision}
		if preference != "" {
			args = append(args, "--preference="+preference)
		}
		if applies != "" {
			args = append(args, "--applies="+applies)
		}
		return append(args, "--", strings.TrimSpace(in.Answer)), "", nil
	}}}
}

// overruleDir is the project's folder, where flai thread overrule runs, once
// the thread is there: one that is not is NotFound, and nothing runs.
func overruleDir(p channel.Project, raw json.RawMessage) (string, *channel.Error) {
	in, e := decode[struct {
		ID string `json:"id"`
	}](raw)
	if e != nil {
		return "", e
	}
	repo, err := openRepo(p.Root)
	if err != nil {
		return "", failed(err)
	}
	if _, err := threads.Get(repo, threads.CanonicalID(in.ID)); err != nil {
		return "", &channel.Error{Code: NotFound, Message: hostRelative(p.Root, err.Error())}
	}
	return p.Root, nil
}

// methodStrike strikes one of the operator's standing preferences, so that it
// no longer applies (S-1140, ADR-0433 § 9). No host action gates it.
const methodStrike = "preference.strike"

func init() { registerWrites(fixedTable(strikeSpecs)) }

// strikeSpecs is the table of preference.strike. The command names who strikes:
// the configuration's author, or the project's owner where it has none.
func strikeSpecs() map[string]spec {
	return map[string]spec{methodStrike: one(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
		in, e := decode[struct {
			ID     string `json:"id"`
			Reason string `json:"reason"`
		}](raw)
		if e != nil {
			return nil, "", e
		}
		id, ok := preferences.ParseID(in.ID)
		if !ok {
			return nil, "", bad("%q is not a preference's number, such as P-03", in.ID)
		}
		args := []string{"preference", "strike"}
		if reason := text(in.Reason); reason != "" {
			args = append(args, "--reason="+reason)
		}
		return append(args, "--", id), "", nil
	})}
}
