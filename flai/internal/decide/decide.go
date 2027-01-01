// Package decide makes a decision of the delegate's in any of its forms, and
// opens the request for an acceptance that one of them answers (ADR-0433 §5,
// §7). flai thread decide and the MCP tool thread_decide both call Decide, so
// that the two cannot drift. Who may call it is theirs to judge.
package decide

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Form is the form a decision takes when it is neither a confirmation nor an
// answer. None of its fields set is one of those two.
type Form struct {
	// Allow and Deny decide a permission prompt.
	Allow, Deny bool
	// Waive are the numbers of the criteria to waive.
	Waive []int
	// Accept agrees to the acceptance the thread asks for, at Commit, the hash
	// of the commit that was read.
	Accept bool
	Commit string
	// Spell writes an argument's name as the caller takes it, such as --waive
	// or waive. Nil leaves the name as it is.
	Spell func(name string) string
}

// Given names the arguments of f that were given, in the words Spell takes.
func (f Form) Given() []string {
	var out []string
	for _, a := range []struct {
		name  string
		given bool
	}{{"allow", f.Allow}, {"deny", f.Deny}, {"waive", len(f.Waive) > 0}, {"accept", f.Accept}, {"commit", strings.TrimSpace(f.Commit) != ""}} {
		if a.given {
			out = append(out, a.name)
		}
	}
	return out
}

// Decide answers thread id as the delegate, in form, or as opt confirms or
// answers. Everything it may be refused for is judged before the first write,
// and a refusal writes nothing.
//
// A waiver is two writes: the story's first, so that no thread says something
// was waived that was not. When the thread's fails after it, the error says
// so, and the same call made again writes the decision alone.
func Decide(r execx.Runner, repo *workitem.Repo, id string, form Form, opt threads.DecideOptions, now time.Time) (*threads.Thread, error) {
	if err := form.fits(opt); err != nil {
		return nil, err
	}
	switch {
	case form.Accept:
		return agreement.Agree(r, repo, id, form.Commit, opt, now)
	case form.Allow:
		opt.Permission = threads.PermissionAllow
	case form.Deny:
		opt.Permission = threads.PermissionDeny
	case len(form.Waive) > 0:
		opt.Waive = form.Waive
		w, err := judgeWaiver(repo, id, opt)
		if err != nil {
			return nil, err
		}
		return w.write(r, repo, now)
	}
	return threads.Decide(repo, id, opt, now)
}

// fits refuses two forms in one call, a commit with no agreement, and an
// agreement with no commit. It leaves a call with no form, and one that both
// confirms and answers, to threads.Decide.
func (f Form) fits(opt threads.DecideOptions) error {
	spell := f.Spell
	if spell == nil {
		spell = func(name string) string { return name }
	}
	var given []string
	for _, form := range []struct {
		name  string
		given bool
	}{{"waive", len(f.Waive) > 0}, {"confirm", opt.Confirm}, {"answer", strings.TrimSpace(opt.Answer) != ""}, {"allow", f.Allow}, {"deny", f.Deny}, {"accept", f.Accept}} {
		if form.given {
			given = append(given, spell(form.name))
		}
	}
	commit := strings.TrimSpace(f.Commit) != ""
	switch {
	case len(given) > 1 && len(f.Waive) > 0:
		return fmt.Errorf("%s and %s do not go together, since a call takes one form: to waive, give %s alone and say in %s what the agent is to do about the rest", given[0], given[1], given[0], spell("reason"))
	case len(given) > 1 && (f.Allow || f.Deny || f.Accept):
		return fmt.Errorf("%s and %s do not go together, since a call takes one form: give the one the thread asks for", given[0], given[1])
	case f.Accept && !commit:
		return fmt.Errorf("%s needs %s: the hash of the commit whose protected files you read, the head of the story's branch", spell("accept"), spell("commit"))
	case commit && !f.Accept:
		return fmt.Errorf("%[1]s goes with %[2]s alone: give %[2]s to agree to the acceptance at that commit, or leave %[1]s out", spell("commit"), spell("accept"))
	}
	return nil
}

// waiver is a decision that waives criteria, judged and not yet written.
type waiver struct {
	thread, story string
	// hash is the story's file as it was before it was judged.
	hash string
	opt  threads.DecideOptions
}

// judgeWaiver refuses what the decision opt on thread id, which waives
// criteria, may be refused for, and writes nothing.
func judgeWaiver(repo *workitem.Repo, id string, opt threads.DecideOptions) (*waiver, error) {
	th, err := threads.Get(repo, id)
	if err != nil {
		return nil, err
	}
	// The story is read before it is judged, so that one changed in between is
	// refused at the write. A thread with no story asks for no waiver, which
	// CheckDecide says better than the failed read does.
	v, readErr := itemedit.Show(repo, threads.StoryOf(repo, th))
	if err := threads.CheckDecide(repo, id, opt); err != nil {
		return nil, err
	}
	if readErr != nil {
		return nil, fmt.Errorf("the story %s asks about cannot be read, so nothing is waived: %w", th.ID, readErr)
	}
	if strings.ContainsAny(strings.TrimSpace(opt.Reason), "\r\n") {
		return nil, fmt.Errorf("the decision on %s waives criteria, and the story keeps its reason with each waiver, where a reason is one line: say why in one line. Nothing was written", th.ID)
	}
	opt.Waive = slices.Compact(slices.Sorted(slices.Values(opt.Waive)))
	return &waiver{thread: th.ID, story: v.ID, hash: v.Hash, opt: opt}, nil
}

// write writes the waivers on the story, by the delegate whoever runs flai,
// and then the decision on the thread. It commits neither, as flai criteria
// waive and flai thread decide do not. The story's agent is told of the edit
// as it is of the operator's.
func (w *waiver) write(r execx.Runner, repo *workitem.Repo, now time.Time) (*threads.Thread, error) {
	edit := itemedit.WaiversEdit{Waive: w.opt.Waive, Reason: w.opt.Reason, Thread: w.thread}
	_, err := itemedit.Apply(repo, r, w.story, itemedit.Change{Waivers: &edit}, itemedit.Options{Hash: w.hash, By: threads.Delegate, NoCommit: true, Now: now})
	if _, changed := docedit.IsConflict(err); changed {
		return nil, fmt.Errorf("%s changed while the decision on %s was made, so nothing is waived and nothing is decided: read the story again and decide on it as it is now: %w", w.story, w.thread, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%s of %s cannot be waived, so %s is not decided: %w", criteria(w.opt.Waive), w.story, w.thread, withFindings(err))
	}
	th, err := threads.Decide(repo, w.thread, w.opt, now)
	if err != nil {
		return nil, fmt.Errorf("the waiver of %s of %s is written, by %s, and the decision on %s is not: %w. Once that is put right, make the same call again: it keeps the waiver and writes the decision", criteria(w.opt.Waive), w.story, threads.Delegate, w.thread, err)
	}
	return th, nil
}

// withFindings is err with what flai check found, when it refused the edit.
func withFindings(err error) error {
	r, ok := docedit.IsRefused(err)
	if !ok || len(r.Findings) == 0 {
		return err
	}
	found := make([]string, len(r.Findings))
	for i, f := range r.Findings {
		found[i] = fmt.Sprintf("%s:%d: %s: %s", f.Path, f.Line, f.Rule, f.Message)
	}
	return fmt.Errorf("%w: %s", err, strings.Join(found, "; "))
}

// criteria names criteria by their numbers.
func criteria(ns []int) string {
	words := make([]string, len(ns))
	for i, n := range ns {
		words[i] = strconv.Itoa(n)
	}
	if len(words) == 1 {
		return "criterion " + words[0]
	}
	return "criteria " + strings.Join(words, ", ")
}
