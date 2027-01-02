package overrule

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// An overrule on a done item or on a document makes a draft story for what has
// to change (ADR-0433 § 10), as flai issue story makes one. Its Notes name the
// decision by its thread and its time, by which a second call finds it.

// draftTitleMax is how many bytes of the thread's title the story's holds.
const draftTitleMax = 140

// draftMark is the sentence of a draft's Notes that says which overrule it was
// made for.
func draftMark(th *threads.Thread, at string) string {
	return fmt.Sprintf("flai drafted this story for the overrule of the decision of %s on %s.", at, th.ID)
}

// takeDraft finds the draft story made for the overrule, or judges the one to
// make, and answers the ID it has or will have.
func (rd *Reader) takeDraft(j *judged, d threads.Entry, opt Options, now time.Time) (string, error) {
	mark := draftMark(j.th, d.At)
	for _, it := range rd.items {
		if it.Type == workitem.Story && strings.Contains(it.Body, mark) {
			j.made = it
			return it.ID, nil
		}
	}
	id, err := rd.repo.NextID(workitem.Story)
	if err != nil {
		return "", err
	}
	if j.draft, err = rd.draft(j.th, j.does, d, id, opt, now); err != nil {
		return "", fmt.Errorf("the draft story for the overrule on %s cannot be written: %w", j.th.ID, err)
	}
	return id, nil
}

// draft is the draft story for the overrule opt of the decision d on th, id
// the ID it will have.
func (rd *Reader) draft(th *threads.Thread, e *Effects, d threads.Entry, id string, opt Options, now time.Time) (*workitem.NewOptions, error) {
	n := &workitem.NewOptions{Type: workitem.Story, Title: draftTitle(th.Title), Nature: e.Drafts, Owner: opt.By, Draft: true, Now: now, Touches: rd.touches(th, e)}
	if it := rd.byID[workitem.CanonicalID(e.Item)]; it != nil {
		work := rd.workOf(it)
		if n.Tags, n.Topics = it.Tags, work.Topics; len(n.Tags) == 0 {
			n.Tags = work.Tags
		}
		if epic := rd.byID[workitem.CanonicalID(work.Parent)]; epic != nil && epic.Type == workitem.Epic && !epic.Closed() && !epic.Archived {
			n.Parent = epic.ID
		}
	}
	// A quote reads better, and a fenced block holds what the lint refuses in
	// one, such as a heading.
	file := filepath.Join(rd.repo.ItemDir(workitem.Story, false), workitem.FileName(id, n.Title))
	lint := func() error { return rd.repo.LintGuard(file, "", "# "+id+" "+n.Title+"\n\n"+n.Body) }
	n.Body = rd.draftBody(th, e, d, opt.Answer, quote)
	err := lint()
	var refused *mdlint.Error
	if errors.As(err, &refused) {
		n.Body = rd.draftBody(th, e, d, opt.Answer, func(s string) string { return quote(mdlint.Fenced(s)) })
		err = lint()
	}
	return n, err
}

// draftTitle says what the story is for, in the words of the thread's title.
func draftTitle(about string) string {
	if len(about) > draftTitleMax {
		about = strings.ToValidUTF8(about[:draftTitleMax], "")
		if i := strings.LastIndex(about, " "); i > draftTitleMax/2 {
			about = about[:i]
		}
	}
	return "Follow the operator's answer to: " + about
}

// touches are the files known to need a change: the one an overruled allow let
// through, and the document the thread is on. The planner predicts the rest,
// and so a folder is not named.
func (rd *Reader) touches(th *threads.Thread, e *Effects) []string {
	var out []string
	if e.Allowed != nil && e.Allowed.Path != "" {
		out = append(out, e.Allowed.Path)
	}
	if e.Standing == threads.OnNoItem {
		if info, err := os.Stat(rd.onFile(th)); err == nil && info.Mode().IsRegular() {
			out = append(out, th.Anchor.Path)
		}
	}
	kept := out[:0]
	for _, p := range out {
		if workitem.CheckTouch(p) == nil {
			kept = append(kept, p)
		}
	}
	return kept
}

// onFile is the file the thread's anchor names.
func (rd *Reader) onFile(th *threads.Thread) string {
	return filepath.Join(mainRoot(rd.repo), filepath.FromSlash(th.Anchor.Path))
}

// draftBody is the story below its heading, with what others wrote set by
// quoted.
func (rd *Reader) draftBody(th *threads.Thread, e *Effects, d threads.Entry, answer string, quoted func(string) string) string {
	on, file := "`"+th.Anchor.Path+"`", rd.onFile(th)
	if it := rd.byID[workitem.CanonicalID(e.Item)]; it != nil {
		on, file = it.ID, it.Path
	}
	if _, err := os.Stat(file); err == nil {
		on = rd.link(on, file)
	}
	choice := d.Decision.Choice
	if rec := confirmed(th, d.Decision); rec != "" {
		choice = rec
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## Goal\n\nThe operator overruled a decision that the delegate made for them on %s, which is on %s. What was built on the decision follows the operator's answer instead.\n", rd.link(th.ID, th.Path), on)
	fmt.Fprintf(&b, "\nThe delegate decided this at %s:\n\n%s\n", d.At, quoted(d.Decision.Verdict))
	fmt.Fprintf(&b, "\nIts choice was:\n\n%s\n", quoted(choice))
	fmt.Fprintf(&b, "\nThe operator's answer is:\n\n%s\n", quoted(strings.TrimSpace(answer)))
	b.WriteString("\n## Acceptance criteria\n- [ ] What was built on the decision now follows the operator's answer\n\n## Tasks\n\n## Notes\n")
	fmt.Fprintf(&b, "\n%s\n", draftMark(th, d.At))
	if e.Allowed != nil {
		fmt.Fprintf(&b, "\n%s\n", e.Allowed.sentence(e.Work, false))
	}
	for _, cannot := range e.CannotUndo {
		fmt.Fprintf(&b, "\n%s\n", cannot)
	}
	return b.String()
}

// confirmed is the text of the recommendation that d confirms, empty when it
// confirms none or that one is not found.
func confirmed(th *threads.Thread, d *threads.Decision) string {
	if d.Confirms == nil {
		return ""
	}
	for _, e := range th.Entries() {
		if e.Recommendation && e.At == d.Confirms.At && e.Author == d.Confirms.Author {
			return e.Text
		}
	}
	return ""
}

// link is a link named name from a story's file to the file at to.
func (rd *Reader) link(name, to string) string {
	rel, err := filepath.Rel(rd.repo.ItemDir(workitem.Story, false), to)
	if err != nil {
		return name
	}
	return "[" + name + "](" + (&url.URL{Path: filepath.ToSlash(rel)}).EscapedPath() + ")"
}

// quote sets text as a quote, every line of it, so that none reads as a part
// of the document around it.
func quote(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight("> "+l, " \t")
	}
	return strings.Join(lines, "\n")
}
