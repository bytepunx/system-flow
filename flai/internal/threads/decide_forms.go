package threads

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/protected"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Two kinds of thread take an answer that words do not give (ADR-0433 §5): a
// permission prompt, which a decision allows or denies, and a waiver ask, of
// which it waives criteria by number. The decision carries each as data, in
// paragraphs of its own.

// PermissionAllow and PermissionDeny are what a decision on a permission prompt
// says of the write.
const (
	PermissionAllow = "allow"
	PermissionDeny  = "deny"
)

// The paragraphs of the two forms, which follow the choice.
const (
	permissionName = "Permission:"
	waivesName     = "Waives:"
	leavesOpenName = "Leaves open:"
)

// Decide answers a thread for the operator as the delegate (ADR-0433 §5), as
// decided has it. A refused decision writes nothing. The waiver of a criterion
// it waives is the caller's to write, on the story and before the decision
// (CheckDecide). Who may call it is the caller's to judge.
func Decide(r *workitem.Repo, id string, opt DecideOptions, now time.Time) (*Thread, error) {
	th, err := decided(r, id, opt, now)
	if err != nil {
		return nil, err
	}
	return th, th.Save()
}

// CheckDecide refuses what Decide would refuse and writes nothing, so that a
// caller can ask it before it writes the waivers a decision gives. Decide
// takes the same decision once they are written.
func CheckDecide(r *workitem.Repo, id string, opt DecideOptions) error {
	_, err := decided(r, id, opt, time.Now())
	return err
}

// hasForm reports whether the options give a form that takes effect by itself,
// beside the words of an answer.
func (o DecideOptions) hasForm() bool {
	return o.Permission != "" || len(o.Waive) > 0 || o.Accept != nil
}

// formFits refuses a form of decision the thread does not take, and every
// decision on a prompt to write what defines the delegate. It runs before the
// options are looked through for a secret, so it quotes none of them.
func formFits(r *workitem.Repo, th *Thread, opt DecideOptions) error {
	if opt.hasForm() && strings.TrimSpace(opt.Act) != "" {
		// Such a decision takes effect at once, and an act holds it back.
		return fmt.Errorf("a decision on %s that allows, denies, waives, or agrees leaves the operator no act to carry out first: leave the act out, or give an answer that names it", th.ID)
	}
	if th.AsksAcceptance || opt.Accept != nil {
		return acceptFits(r, th, opt)
	}
	if !th.AsksPermission() {
		switch {
		case opt.Permission != "":
			return fmt.Errorf("%s is no permission prompt, so there is nothing on it to allow or deny: confirm the recommendation, or give an answer", th.ID)
		case len(opt.Waive) > 0 && len(th.AsksWaiver) == 0:
			return fmt.Errorf("%s asks for no waiver, so there is no criterion to waive on it: confirm the recommendation, or give an answer", th.ID)
		}
		return nil
	}
	if given := opt.Permission == PermissionAllow || opt.Permission == PermissionDeny; !given || opt.Confirm || opt.Answer != "" || len(opt.Waive) > 0 {
		return fmt.Errorf("%s is a permission prompt, whose agent is held until the write is allowed or denied: allow it or deny it, and give no confirmation, no answer, and no waiver", th.ID)
	}
	path, ok := th.promptPath()
	if !ok {
		return fmt.Errorf("which path %s asks to write cannot be told for sure from its title and its first entry, so neither can whether it defines the delegate: %s", th.ID, leaveIt)
	}
	if len(protected.DefinesRole(Delegate, r.Manifest.Layout["design"], []string{path})) > 0 {
		return fmt.Errorf("%s asks to write %q, which can define the delegate, and the delegate neither allows nor denies a change of its own powers: %s", th.ID, path, leaveIt)
	}
	return nil
}

// promptPathEnd is what follows the path in the first entry of a permission
// prompt, as ask.Request.Text writes it.
var promptPathEnd = regexp.MustCompile("` in \\S+'s worktree\\. ")

// promptPath is the path a permission prompt asks to write, or false when it
// cannot be told for sure. The first entry names it as it is, and the title,
// which flai writes of the same path, must agree. The entry also shows what
// would be written, which anyone can word: when the words that end the path
// are there twice, either may be the end, so neither counts.
func (th *Thread) promptPath() (string, bool) {
	m := permissionTitle.FindStringSubmatch(th.Title)
	es := th.Entries()
	if m == nil || len(es) == 0 {
		return "", false
	}
	rest, asks := strings.CutPrefix(es[0].Text, fmt.Sprintf("%s asks to %s `", es[0].Author, m[1]))
	ends := promptPathEnd.FindAllStringIndex(rest, 2)
	if !asks || len(ends) != 1 {
		return "", false
	}
	path := rest[:ends[0][0]]
	return path, workitem.CleanTitle(fmt.Sprintf("Allow %s %s?", m[1], path)) == th.Title
}

// follows reports whether allowing or denying, as permission says, is what the
// recommendation on a permission prompt recommends.
func follows(recommended *Entry, permission string) bool {
	switch ReadPermission(recommended.Text) {
	case Allows:
		return permission == PermissionAllow
	case Refuses:
		return permission == PermissionDeny
	}
	return false
}

// takeForm gives the decision the data of opt's form, and the words of its
// choice where opt has none. It refuses a criterion that is not one to waive,
// and a confirmation alone on a waiver ask with a criterion open, which would
// read as a waiver and waive nothing. An answer alone passes there: it says
// what the agent is to do instead.
func (d *Decision) takeForm(r *workitem.Repo, th *Thread, opt DecideOptions) error {
	if opt.Accept != nil {
		return d.takeAgreement(r, th, *opt.Accept)
	}
	if d.Permission = opt.Permission; d.Permission != "" {
		d.Choice = "the write is allowed, for the one path and call it asks about."
		if d.Permission == PermissionDeny {
			d.Choice = "the write is denied."
		}
		return nil
	}
	ask := th.WaiverAsk(r)
	if ask == nil || !opt.Confirm && len(opt.Waive) == 0 {
		return nil
	}
	if ask.Error != "" {
		return fmt.Errorf("%s asks for a waiver, and its criteria could not be read (%s): %s", th.ID, ask.Error, leaveIt)
	}
	if len(opt.Waive) == 0 {
		if len(ask.Unsettled) > 0 {
			return fmt.Errorf("%s asks for a waiver, and %s neither ticked nor waived, so a confirmation would read as a waiver and waive nothing: name the criteria to waive with it, give an answer that says what the agent is to do instead, or %s", th.ID, criteriaAre(ask.Unsettled), leaveIt)
		}
		return nil
	}
	for _, n := range opt.Waive {
		if err := ask.waivable(n); err != nil {
			return err
		}
	}
	d.Waives = slices.Compact(slices.Sorted(slices.Values(opt.Waive)))
	for _, n := range slices.Sorted(slices.Values(ask.Unsettled)) {
		if !slices.Contains(d.Waives, n) {
			d.LeavesOpen = append(d.LeavesOpen, n)
		}
	}
	if d.Choice == "" {
		d.Choice = fmt.Sprintf("the waiver of what it names below, of %s.", ask.Story)
	}
	return nil
}

// waivable refuses to waive criterion n of the story unless the thread asks
// about it and it is neither ticked nor waived. One the delegate waived on this
// very thread passes: the waiver is written before the decision, and the same
// call is made again when the decision was not written after it.
func (a *WaiverAsk) waivable(n int) error {
	reworded := 0
	for _, c := range a.Criteria {
		switch {
		case c.N == 0:
			reworded++
		case c.N != n:
			continue
		case c.Ticked:
			return fmt.Errorf("criterion %d of %s is ticked, so it needs no waiver: leave it out", n, a.Story)
		case c.Waived != nil && (c.Waived.By != Delegate || c.Waived.Thread != a.thread):
			where := ""
			if c.Waived.Thread != "" {
				where = " on " + c.Waived.Thread
			}
			return fmt.Errorf("criterion %d of %s is waived already, by %s at %s%s: leave it out", n, a.Story, c.Waived.By, c.Waived.At, where)
		default:
			return nil
		}
	}
	if reworded > 0 {
		return fmt.Errorf("%s does not ask about criterion %d of %s as it is worded now, and %d of those it asked about changed or went since: leave it out, and say in an answer that the agent is to ask again about the words as they are", a.thread, n, a.Story, reworded)
	}
	return fmt.Errorf("%s does not ask about criterion %d of %s: waive only those it asks about", a.thread, n, a.Story)
}

// formText is the paragraphs of the decision's form, none for an answer or a
// confirmation alone. readForm reads them back.
func (d Decision) formText() []string {
	var out []string
	if d.Permission != "" {
		out = append(out, permissionName+" "+d.Permission)
	}
	if len(d.Waives) > 0 {
		out = append(out, waivesName+" "+numbers(d.Waives))
	}
	if len(d.LeavesOpen) > 0 {
		out = append(out, leavesOpenName+" "+numbers(d.LeavesOpen))
	}
	return append(out, agreementText(d.Accepts)...)
}

// readForm reads the paragraphs of the form from a decision's fields, or
// answers false when they are not as formText writes them.
func (d *Decision) readForm(fields map[string]string) bool {
	permission, prompt := fields[permissionName]
	waives, waiver := fields[waivesName]
	leaves, part := fields[leavesOpenName]
	if prompt && (waiver || permission != PermissionAllow && permission != PermissionDeny) || part && !waiver {
		return false
	}
	accepts, ok := readAgreement(fields)
	if !ok || accepts != nil && (prompt || waiver) {
		return false
	}
	d.Accepts = accepts
	d.Permission, d.Waives, d.LeavesOpen = permission, criterionNumbers(waives), criterionNumbers(leaves)
	if waiver && d.Waives == nil || part && d.LeavesOpen == nil {
		return false
	}
	return !slices.ContainsFunc(d.LeavesOpen, func(n int) bool { return slices.Contains(d.Waives, n) })
}

// criterionNumbers reads the criteria numbers flai wrote with numbers, rising
// and each once, or nil when text is not so.
func criterionNumbers(text string) []int {
	var ns []int
	for _, word := range strings.Split(text, ", ") {
		n, err := strconv.Atoi(word)
		if err != nil || n < 1 || len(ns) > 0 && n <= ns[len(ns)-1] {
			return nil
		}
		ns = append(ns, n)
	}
	if numbers(ns) != text {
		return nil // such as 01 or +1
	}
	return ns
}

// settles reports whether the decision asks nothing more of the work of a
// story that waits in review: it allows or denies a write, waives each
// criterion its thread asks about that was open, or agrees to the acceptance.
func (d *Decision) settles() bool {
	return d != nil && (d.Permission != "" || d.Accepts != nil || len(d.Waives) > 0 && len(d.LeavesOpen) == 0)
}
