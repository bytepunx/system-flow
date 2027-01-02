// Package threads manages wip/threads: conversations between the designer
// and agents anchored to a document, a heading, or a work item. Files are
// the durable channel (ADR-0020); the dashboard renders them and flai mcp
// serves them.
package threads

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/goccy/go-yaml"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/template"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Folder is the fixed subfolder under layout.wip.
const Folder = "threads"

// Statuses is the closed list: open awaits the other party, answered means
// the addressed party replied, resolved is closed.
var Statuses = []string{"open", "answered", "resolved"}

// Anchor is what a thread is about: a repository path, optionally a heading
// in it, and the work item when the path is an item file.
type Anchor struct {
	Path    string `yaml:"path" json:"path"`
	Heading string `yaml:"heading,omitempty" json:"heading,omitempty"`
	Item    string `yaml:"item,omitempty" json:"item,omitempty"`
}

// Thread is one file.
type Thread struct {
	ID           string   `yaml:"id" json:"id"`
	Title        string   `yaml:"title" json:"title"`
	Anchor       Anchor   `yaml:"anchor" json:"anchor"`
	Status       string   `yaml:"status" json:"status"`
	Participants []string `yaml:"participants" json:"participants"`
	Created      string   `yaml:"created" json:"created"`
	Updated      string   `yaml:"updated" json:"updated"`

	// Story is the story the thread is about when its anchor does not name
	// it: NewByFlai records it on a thread it opens on system-flow.yaml
	// because the story had finished (ADR-0365), so that the story's
	// acceptance or cancellation resolves the thread (S-0965). Empty, it is
	// not written. Marshal writes it after the anchor.
	Story string `yaml:"story,omitempty" json:"story,omitempty"`

	// AsksWaiver are the words of the acceptance criteria the thread asks the
	// operator to waive (ADR-0408). Empty, it is not written. Marshal writes it
	// after the story.
	AsksWaiver []string `yaml:"asks_waiver,omitempty" json:"asks_waiver,omitempty"`

	// AsksAcceptance marks a thread on which the orchestrator asks the delegate
	// to agree to the acceptance of its story, whose branch changes a protected
	// path (ADR-0433 §7). False, it is not written. Marshal writes it after the
	// criteria to waive.
	AsksAcceptance bool `yaml:"asks_acceptance,omitempty" json:"asks_acceptance,omitempty"`

	// Unknown is the front matter this flai does not know, kept for writing
	// back (S-0181).
	Unknown []workitem.Field `yaml:"-" json:"-"`

	Path string `yaml:"-" json:"path"`
	Body string `yaml:"-" json:"-"`

	// above is how many lines of the file Parse read stand above Body.
	above int

	// parse keeps Entries' parse of Body (S-0608). Read and New set it, and a
	// clone shares it, so the clones List answers of one kept thread parse
	// its entries once between them; nil, as in a Thread written as a
	// literal, parses on every call.
	parse *entriesKept
}

// entriesKept is the last parse of a thread's body, shared by the thread's
// clones and safe for concurrent readers.
type entriesKept struct {
	last atomic.Pointer[parsedEntries]
}

// parsedEntries is the entries parsed from body. Neither changes once stored.
type parsedEntries struct {
	body    string
	entries []Entry
}

// entryParses counts the parses of a body into entries, for tests.
var entryParses atomic.Int64

// Entry is one dated contribution parsed from the body. Text is the entry as
// written, its source line included. Recommendation and Source are the marks
// of ADR-0090: a recommendation awaits the operator's confirmation, and the
// source is what the entry cites. OperatorOnly is ADR-0206's mark: the
// recommendation is the operator's alone to confirm, so flai serve never
// confirms it after orchestration.permissions.confirm_after. Decision is what
// the entry decides when it is one of the delegate's that Decide wrote
// (ADR-0433 §5), nil on any other, and Leave is why it leaves the thread to the
// operator when it is one Leave wrote (ADR-0433 § 6). Overrule is the decision
// it reverses, and with what, when it is one of the operator's that
// OverruleDecision wrote (ADR-0433 § 10). Actions are the steps an entry of
// flai's own carries for the operator (ADR-0402 § 2), read from its
// flai-actions block, which Text then leaves out.
type Entry struct {
	At             string           `json:"at"`
	Author         string           `json:"author"`
	Text           string           `json:"text"`
	Recommendation bool             `json:"recommendation"`
	OperatorOnly   bool             `json:"operator_only,omitempty"`
	Source         *Source          `json:"source,omitempty"`
	Decision       *Decision        `json:"decision,omitempty"`
	Leave          *Leave           `json:"leave,omitempty"`
	Overrule       *Overrule        `json:"overrule,omitempty"`
	Actions        []actions.Action `json:"actions,omitempty"`
}

// Source is what an entry cites: a repository path, such as an ADR, a design
// document, or a convention, and optionally a heading in it.
type Source struct {
	Path    string `json:"path"`
	Heading string `json:"heading,omitempty"`
}

// ParseSource reads a reply's source as flai thread reply --source and the
// MCP tool thread_reply take it: a repository path or item ID, optionally
// followed by # and a heading in it. An empty value cites nothing. It checks
// the form only; ReplyWith checks that the path and heading exist. Its refusal
// does not quote the value, which nothing has looked for a secret in yet.
func ParseSource(v string) (Source, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return Source{}, nil
	}
	path, heading, _ := strings.Cut(v, "#")
	if path = strings.TrimSpace(path); path == "" {
		return Source{}, errors.New("the source names no file before its #: give <path> or <path>#<heading>, such as design/system/overview.md#Delivery sequence")
	}
	return Source{Path: path, Heading: strings.TrimSpace(heading)}, nil
}

// Marks are the optional marks of a reply: that it is a recommendation, that
// the recommendation is the operator's alone (ADR-0206), and the source it
// cites. The zero value is a plain reply.
type Marks struct {
	Recommendation bool
	// OperatorOnly marks a recommendation on money, a host change, or an act
	// only the operator can carry out as the operator's alone to confirm
	// (ADR-0206, ADR-0345); it needs Recommendation.
	OperatorOnly bool
	// Source is a repository path or item ID, validated as an anchor is; an
	// empty Path cites nothing.
	Source Source
	// Actions are the steps a reply of flai's own carries for the operator
	// (ADR-0402 § 2); a reply by any other author is refused them.
	Actions []actions.Action
}

// TimeoutAuthor is the author of the confirmation ConfirmByTimeout writes
// (ADR-0206).
const TimeoutAuthor = "flai serve"

// FlaiAuthor reports whether name is one of the names flai writes thread
// entries under, "flai" and "flai serve": only such an entry carries actions
// (ADR-0402 § 2).
func FlaiAuthor(name string) bool { return name == "flai" || name == TimeoutAuthor }

// actionsInfo is the info string of the fenced block that holds an entry's
// actions as a JSON array (ADR-0402 § 2).
const actionsInfo = "flai-actions"

// actionsBlock matches one flai-actions block, its JSON in the first group.
var actionsBlock = regexp.MustCompile("(?ms)^```" + actionsInfo + "\n(.*?)\n```[ \t]*$")

// actionsText renders list as the fenced block an entry carries, empty for
// none.
func actionsText(list []actions.Action) (string, error) {
	if len(list) == 0 {
		return "", nil
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return "", fmt.Errorf("write the entry's actions: %w", err)
	}
	return "```" + actionsInfo + "\n" + string(data) + "\n```", nil
}

// takeActions reads the flai-actions blocks of an entry's text, each whose
// JSON is an array of actions, and answers the text without them. A block
// whose JSON does not read stays in the text, and so does every block after it.
func takeActions(text string) (string, []actions.Action) {
	var out []actions.Action
	for {
		loc := actionsBlock.FindStringSubmatchIndex(text)
		if loc == nil {
			return text, out
		}
		var list []actions.Action
		if json.Unmarshal([]byte(text[loc[2]:loc[3]]), &list) != nil {
			return text, out
		}
		out = append(out, list...)
		before, after := strings.TrimRight(text[:loc[0]], "\n"), strings.TrimLeft(text[loc[1]:], "\n")
		switch {
		case before == "":
			text = after
		case after == "":
			text = before
		default:
			text = before + "\n\n" + after
		}
	}
}

// withActions adds the block of list to an entry's text written by author,
// refusing actions to an author that is not flai's own (ADR-0402 § 2).
func withActions(text, author string, list []actions.Action) (string, error) {
	if len(list) == 0 {
		return text, nil
	}
	if !FlaiAuthor(author) {
		return "", fmt.Errorf("only flai writes actions on a thread entry, and %s is not flai: write the entry without them", author)
	}
	block, err := actionsText(list)
	if err != nil {
		return "", err
	}
	return text + "\n\n" + block, nil
}

const (
	// recommendationMark ends the heading of a recommendation entry.
	recommendationMark = " (recommendation)"
	// decisionMark ends the heading of a decision of the delegate's (ADR-0433
	// §5).
	decisionMark = " (decision)"
	// leftMark ends the heading of an entry by which the delegate leaves the
	// thread to the operator (ADR-0433 § 6), which Leave alone writes.
	leftMark = " (left)"
	// overruleMark ends the heading of an entry by which the operator reverses
	// a decision of the delegate's (ADR-0433 § 10), which OverruleDecision alone
	// writes.
	overruleMark = " (overrule)"
	// sourcePrefix starts an entry's last paragraph when it cites a source.
	sourcePrefix = "Source: "
	// sourceHeading separates a source's path from its heading.
	sourceHeading = " § "
	// confirmPrefix starts the entry Confirm and ConfirmByTimeout write.
	confirmPrefix = "Confirmed the recommendation of "
	// operatorOnlyPrefix starts the paragraph that marks a recommendation for
	// the operator alone (ADR-0206).
	operatorOnlyPrefix = "For the operator alone: "
	// operatorOnlyLine is that paragraph, written above the source line.
	operatorOnlyLine = operatorOnlyPrefix + "flai serve does not confirm this after orchestration.permissions.confirm_after."
	// openedForOperatorLine is the paragraph that ends an opening entry its
	// opener marked for the operator alone (ADR-0345).
	openedForOperatorLine = operatorOnlyPrefix + "flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after."
	// needsCredentialPrefix starts the paragraph by which an opening entry
	// says that its question needs a credential (ADR-0433 § 6).
	needsCredentialPrefix = "Needs a credential: "
	// needsCredentialLine is that paragraph.
	needsCredentialLine = needsCredentialPrefix + "the operator answers this thread, and the credential itself is never written on it."
)

var (
	storyAgent   = regexp.MustCompile(`^agent-S-\d+$`)
	looseID      = regexp.MustCompile(`^(?i:th)-?0*(\d+)$`)
	entryHeading = regexp.MustCompile(`(?m)^### (\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z) (.+)$`)
)

// Dir is <layout.wip>/threads, always in the main checkout.
func Dir(r *workitem.Repo) string { return filepath.Join(r.WipDir(), Folder) }

// CanonicalID pads a thread ID typed in any form (th-7, TH-007) to TH-0007.
func CanonicalID(id string) string {
	m := looseID.FindStringSubmatch(strings.TrimSpace(id))
	if m == nil {
		return id
	}
	return fmt.Sprintf("TH-%0*s", workitem.IDWidth, m[1])
}

// Parse decodes a thread document, keeping front-matter fields this flai
// does not know in Unknown (S-0181).
func Parse(doc string) (*Thread, error) {
	fm, body, err := workitem.SplitFrontMatter(doc)
	if err != nil {
		return nil, err
	}
	var th Thread
	if err := yaml.Unmarshal([]byte(fm), &th); err != nil {
		return nil, err
	}
	th.Unknown = workitem.UnknownFields(fm, th)
	th.Body, th.above = body, strings.Count(doc[:len(doc)-len(body)], "\n")
	th.parse = &entriesKept{}
	return &th, nil
}

// Read loads one file.
func Read(path string) (*Thread, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	th, err := Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	th.Path = path
	return th, nil
}

// Validate checks the schema of one thread.
func (th *Thread) Validate() error {
	var errs []string
	if !workitem.IsThreadID(th.ID) {
		errs = append(errs, fmt.Sprintf("id %q must look like TH-0001", th.ID))
	}
	if strings.TrimSpace(th.Title) == "" {
		errs = append(errs, "title is required")
	}
	if th.Anchor.Path == "" {
		errs = append(errs, "anchor.path is required")
	}
	if th.Story != "" && workitem.TypeOfID(workitem.CanonicalID(th.Story)) != workitem.Story {
		errs = append(errs, fmt.Sprintf("story %q must be a story ID such as S-0001", th.Story))
	}
	if !contains(Statuses, th.Status) {
		errs = append(errs, fmt.Sprintf("status %q must be one of %s", th.Status, strings.Join(Statuses, ", ")))
	}
	if len(th.Participants) == 0 {
		errs = append(errs, "participants must name at least the opener")
	}
	for name, v := range map[string]string{"created": th.Created, "updated": th.Updated} {
		if _, err := time.Parse(workitem.TimeFormat, v); err != nil {
			errs = append(errs, fmt.Sprintf("%s %q is not a UTC timestamp", name, v))
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// Marshal renders the document in the same hand-written style as items.
func (th *Thread) Marshal() string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", th.ID)
	fmt.Fprintf(&b, "title: %s\n", workitem.Scalar(th.Title))
	b.WriteString("anchor:\n")
	fmt.Fprintf(&b, "  path: %s\n", workitem.Scalar(th.Anchor.Path))
	if th.Anchor.Heading != "" {
		fmt.Fprintf(&b, "  heading: %s\n", workitem.Scalar(th.Anchor.Heading))
	}
	if th.Anchor.Item != "" {
		fmt.Fprintf(&b, "  item: %s\n", th.Anchor.Item)
	}
	if th.Story != "" {
		fmt.Fprintf(&b, "story: %s\n", th.Story)
	}
	if len(th.AsksWaiver) > 0 {
		b.WriteString("asks_waiver:\n")
		for _, words := range th.AsksWaiver {
			fmt.Fprintf(&b, "  - %s\n", workitem.Scalar(words))
		}
	}
	if th.AsksAcceptance {
		b.WriteString("asks_acceptance: true\n")
	}
	fmt.Fprintf(&b, "status: %s\n", th.Status)
	fmt.Fprintf(&b, "participants: %s\n", workitem.FlowList(th.Participants))
	fmt.Fprintf(&b, "created: %s\n", th.Created)
	fmt.Fprintf(&b, "updated: %s\n", th.Updated)
	workitem.WriteFields(&b, th.Unknown)
	b.WriteString("---\n")
	b.WriteString(th.Body)
	return b.String()
}

// Save writes the thread to its path.
func (th *Thread) Save() error {
	if err := os.MkdirAll(filepath.Dir(th.Path), 0o755); err != nil {
		return err
	}
	return atomicfile.WriteFile(th.Path, []byte(th.Marshal()), 0o644)
}

// Entries answers the dated entries of the body, in order. The body is
// parsed once and the parse kept while the body stays the same; a body
// changed since, as Reply and Resolve change it, is parsed again. Each call
// answers its own slice, so a caller's change leaves the kept parse alone.
func (th *Thread) Entries() []Entry {
	if th.parse == nil {
		return parseEntries(th.Body)
	}
	if p := th.parse.last.Load(); p != nil && p.body == th.Body {
		return slices.Clone(p.entries)
	}
	p := &parsedEntries{body: th.Body, entries: parseEntries(th.Body)}
	th.parse.last.Store(p)
	return slices.Clone(p.entries)
}

// parseEntries parses the dated entries from body, in order.
func parseEntries(body string) []Entry {
	entryParses.Add(1)
	locs := entryHeading.FindAllStringSubmatchIndex(body, -1)
	var out []Entry
	for i, loc := range locs {
		end := len(body)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		e := Entry{At: body[loc[2]:loc[3]], Text: strings.TrimSpace(body[loc[1]:end])}
		e.Author, e.Recommendation = strings.CutSuffix(body[loc[4]:loc[5]], recommendationMark)
		if FlaiAuthor(e.Author) {
			e.Text, e.Actions = takeActions(e.Text)
		}
		e.OperatorOnly = e.Recommendation && hasLine(e.Text, operatorOnlyPrefix)
		e.Source = sourceOf(e.Text)
		if e.Author == Delegate+decisionMark {
			e.Author, e.Decision = Delegate, decisionOf(e.Text, e.Source)
		}
		if e.Author == Delegate+leftMark {
			e.Author, e.Leave = Delegate, leaveOf(e.Text)
		}
		if by, marked := strings.CutSuffix(e.Author, overruleMark); marked {
			e.Author, e.Overrule = by, overruleOf(e.Text)
		}
		out = append(out, e)
	}
	return out
}

// hasLine reports whether a line of text starts with prefix.
func hasLine(text, prefix string) bool {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

// sourceOf reads the source an entry's text cites in its last paragraph,
// "Source: <path>" or "Source: <path> § <heading>", or nil.
func sourceOf(text string) *Source {
	i := strings.LastIndex(text, "\n\n")
	if i < 0 {
		return nil
	}
	last := text[i+2:]
	if !strings.HasPrefix(last, sourcePrefix) || strings.Contains(last, "\n") {
		return nil
	}
	path, heading, _ := strings.Cut(strings.TrimPrefix(last, sourcePrefix), sourceHeading)
	if path = strings.TrimSpace(path); path == "" {
		return nil
	}
	return &Source{Path: path, Heading: strings.TrimSpace(heading)}
}

// sourceLine renders a source as an entry's last paragraph.
func sourceLine(s Source) string {
	if s.Heading == "" {
		return sourcePrefix + s.Path
	}
	return sourcePrefix + s.Path + sourceHeading + s.Heading
}

// Confirms reports whether the entry is a confirmation Confirm or
// ConfirmByTimeout wrote, alone or joined with another entry of its author's
// in the same second. No entry by an author named delegate is one, and no
// overrule, whatever a line of its answer says.
func (e Entry) Confirms() bool {
	return e.Author != Delegate && e.Overrule == nil && hasLine(e.Text, confirmPrefix)
}

// ConfirmsByTimeout reports whether the entry is the confirmation flai serve
// wrote with ConfirmByTimeout in the operator's absence (ADR-0206).
func (e Entry) ConfirmsByTimeout() bool { return e.Author == TimeoutAuthor && e.Confirms() }

// WroteSince reports whether an entry after the given one, in the thread's
// order, is by an author that by accepts, such as OperatorName for the
// thread's story. It is false when the thread has no entry of after's time
// and author.
func (th *Thread) WroteSince(after Entry, by func(author string) bool) bool {
	seen := false
	for _, e := range th.Entries() {
		switch {
		case seen && by(e.Author):
			return true
		case e.At == after.At && e.Author == after.Author:
			seen = true
		}
	}
	return false
}

// AgentAuthor reports whether author is a story's agent (agent-S-nnnn) or a
// planner (planner-…): the openers whose threads flai serve may confirm a
// recommendation on (ADR-0206), and the authors whose newest entry on a
// thread awaiting the operator gives the orchestrator a reason (ADR-0350).
func AgentAuthor(author string) bool {
	return storyAgent.MatchString(author) || workitem.IsPlanner("", author)
}

// OpenedByAgent reports whether the thread's opener is an AgentAuthor, whose
// threads flai serve may confirm a recommendation on (ADR-0206).
func (th *Thread) OpenedByAgent() bool { return AgentAuthor(th.Opener()) }

// OpenedForOperatorAlone reports whether the thread's opener marked it for
// the operator alone (ADR-0345): a line of the first entry, the opener's,
// starts "For the operator alone: ". A mark in a later entry is not the
// opener's and does not count.
func (th *Thread) OpenedForOperatorAlone() bool {
	es := th.Entries()
	return len(es) > 0 && hasLine(es[0].Text, operatorOnlyPrefix)
}

// OpenedNeedingCredential reports whether the thread's opener marked its
// question as one that needs a credential (ADR-0433 § 6), so that only the
// operator answers it: a line of the first entry starts "Needs a
// credential: ". A mark in a later entry is not the opener's and does not
// count.
func (th *Thread) OpenedNeedingCredential() bool {
	es := th.Entries()
	return len(es) > 0 && hasLine(es[0].Text, needsCredentialPrefix)
}

// PendingRecommendation is the recommendation awaiting the operator's
// confirmation, or nil: the newest entry by someone other than the opener,
// when it is a recommendation, no entry after it confirms it, decides the
// thread, or overrules a decision on it, and the thread is not resolved. An
// entry by an author named delegate that is no decision is passed over.
func (th *Thread) PendingRecommendation() *Entry {
	if !th.Open() {
		return nil
	}
	es := th.Entries()
	if len(es) == 0 {
		return nil
	}
	opener := es[0].Author
	for i := len(es) - 1; i > 0; i-- {
		e := es[i]
		if e.Confirms() || e.Overrule != nil {
			return nil
		}
		if e.Author == opener || e.answersNothing(opener) {
			continue
		}
		if e.Recommendation {
			return &e
		}
		return nil
	}
	return nil
}

// Opener is the author of the first entry, or the first participant.
func (th *Thread) Opener() string {
	if e := th.Entries(); len(e) > 0 {
		return e[0].Author
	}
	if len(th.Participants) > 0 {
		return th.Participants[0]
	}
	return ""
}

// Open reports whether the thread still needs someone.
func (th *Thread) Open() bool { return th.Status != "resolved" }

// OrchestratorsOwn reports whether the thread is the orchestrator's alone:
// the orchestrator opened it and wrote every entry on it. One entry by
// anyone else, the operator or an agent, makes it a thread others take part
// in. An open thread of the orchestrator's own still holds a story; the
// orchestrator's acceptance names it apart, as the orchestrator's to resolve
// (ADR-0189).
func (th *Thread) OrchestratorsOwn() bool {
	if !workitem.IsOrchestrator(th.Opener()) {
		return false
	}
	for _, e := range th.Entries() {
		if !workitem.IsOrchestrator(e.Author) {
			return false
		}
	}
	return true
}

// kept keeps every thread file's parse between calls, so that a long-running
// flai (serve, mcp) parses again only the threads that changed (S-0602).
var kept = workitem.NewKeptFiles(Read, (*Thread).clone)

// clone copies th, its slices included, so that a caller's change leaves
// what is kept as it was. The copy shares th's kept parse of its entries,
// which it parses again once its body changes.
func (th *Thread) clone() *Thread {
	c := *th
	c.Participants = slices.Clone(th.Participants)
	c.AsksWaiver = slices.Clone(th.AsksWaiver)
	c.Unknown = slices.Clone(th.Unknown)
	return &c
}

// isThreadFile says whether name is a thread file's name, TH-*.md.
func isThreadFile(name string) bool {
	ok, _ := filepath.Match("TH-*.md", name)
	return ok
}

// List loads every thread, sorted by ID, parsing again only the files that
// changed since the last call (S-0602).
func List(r *workitem.Repo) ([]*Thread, error) {
	files, err := kept.List(Dir(r), isThreadFile)
	if err != nil {
		return nil, err
	}
	var out []*Thread
	for _, f := range files {
		if f.Err != nil {
			return nil, f.Err
		}
		if f.Parsed {
			workitem.WarnUnknown(f.Path, f.Value.Unknown)
		}
		out = append(out, f.Value)
	}
	sort.Slice(out, func(i, j int) bool { return num(out[i].ID) < num(out[j].ID) })
	return out, nil
}

// Get finds one thread by ID in any padding.
func Get(r *workitem.Repo, id string) (*Thread, error) {
	canon := CanonicalID(id)
	for _, cand := range []string{id, canon} {
		matches, _ := filepath.Glob(filepath.Join(Dir(r), cand+"-*.md"))
		if len(matches) > 0 {
			return kept.Read(matches[0])
		}
	}
	return nil, fmt.Errorf("%s not found", id)
}

// For returns the threads anchored to a repository path or an item ID.
func For(r *workitem.Repo, pathOrItem string) ([]*Thread, error) {
	all, err := List(r)
	if err != nil {
		return nil, err
	}
	want := strings.TrimSuffix(filepath.ToSlash(pathOrItem), "/")
	// An item is matched in any padding, the anchor's included: S-4, S-004,
	// and S-0004 name one story, and older projects anchored with three digits.
	canon := workitem.CanonicalID(want)
	var out []*Thread
	for _, th := range all {
		if th.Anchor.Path == want || (th.Anchor.Item != "" && workitem.CanonicalID(th.Anchor.Item) == canon) {
			out = append(out, th)
		}
	}
	return out, nil
}

// NextID allocates the next TH-nnnn.
func NextID(r *workitem.Repo) string {
	max := 0
	matches, _ := filepath.Glob(filepath.Join(Dir(r), "TH-*.md"))
	for _, m := range matches {
		if n := num(strings.SplitN(filepath.Base(m), "-", 3)[0] + "-" + strings.SplitN(filepath.Base(m), "-", 3)[1]); n > max {
			max = n
		}
	}
	return fmt.Sprintf("TH-%0*d", workitem.IDWidth, max+1)
}

// NewOptions describe a thread to open.
type NewOptions struct {
	Title   string
	On      string // repository path or item ID
	Heading string
	Author  string
	Text    string
	Now     time.Time
	// OperatorOnly marks the thread for the operator alone: its answer is an
	// act only the operator can carry out, so flai serve confirms no
	// recommendation on it after orchestration.permissions.confirm_after
	// (ADR-0345).
	OperatorOnly bool
	// NeedsCredential marks the question as one that needs a credential: its
	// answer means giving, creating, renewing, revoking, or widening a key, a
	// token, a password, or a login, so neither the delegate nor flai serve's
	// timeout answers it (ADR-0433 § 6). It is refused with AskWaiver.
	NeedsCredential bool
	// AskWaiver are the numbers of the acceptance criteria, of the story On
	// names, that the thread asks the operator to waive (ADR-0408). It marks
	// the thread for the operator alone, as OperatorOnly does.
	AskWaiver []int
	// AskAcceptance marks the thread as a request for the acceptance of the
	// story On names (Thread.AsksAcceptance). The package agreement sets it,
	// once it judged what the story's branch changes.
	AskAcceptance bool
	// Actions are the steps the opening entry carries for the operator, only
	// when Author is flai's own (ADR-0402 § 2).
	Actions []actions.Action

	// story is the story NewByFlai records on a thread it moves to
	// system-flow.yaml (Thread.Story).
	story string
}

// New opens a thread. The anchor is validated: an item must exist, a path
// must exist under the repository, and a heading must be present in the file.
// An item that is finished, named by its ID or its file's path, is refused
// with a *FinishedError (ADR-0365).
func New(r *workitem.Repo, opt NewOptions) (*Thread, error) {
	if opt.Title = workitem.CleanTitle(opt.Title); opt.Title == "" {
		return nil, fmt.Errorf("a title is required")
	}
	if strings.TrimSpace(opt.Author) == "" {
		return nil, fmt.Errorf("an author is required (--by, FLAI_AGENT, or config author)")
	}
	if err := checkAuthor(opt.Author); err != nil {
		return nil, err
	}
	anchor, err := ResolveAnchor(r, opt.On, opt.Heading)
	if err != nil {
		return nil, err
	}
	if err := finished(r, anchor); err != nil {
		return nil, err
	}
	if opt.NeedsCredential && len(opt.AskWaiver) > 0 {
		return nil, errors.New("a thread that asks for a waiver needs no credential: give one of the two, and ask for the credential on a thread of its own")
	}
	asks, err := askedWords(r, anchor, opt.AskWaiver)
	if err != nil {
		return nil, err
	}
	if err := asksAcceptance(r, anchor, opt); err != nil {
		return nil, err
	}
	now := opt.Now.UTC().Format(workitem.TimeFormat)
	th := &Thread{
		ID: NextID(r), Title: opt.Title, Anchor: anchor, Story: opt.story, AsksWaiver: asks, AsksAcceptance: opt.AskAcceptance, Status: "open",
		Participants: []string{opt.Author}, Created: now, Updated: now,
		parse: &entriesKept{},
	}
	th.Path = filepath.Join(Dir(r), th.ID+"-"+orSlug(th.Title)+".md")
	where := anchor.Path
	if anchor.Heading != "" {
		where += " § " + anchor.Heading
	}
	text := strings.TrimSpace(opt.Text)
	if opt.OperatorOnly || len(asks) > 0 {
		text += "\n\n" + openedForOperatorLine
	}
	if opt.NeedsCredential {
		text += "\n\n" + needsCredentialLine
	}
	if text, err = withActions(text, opt.Author, opt.Actions); err != nil {
		return nil, err
	}
	th.Body = fmt.Sprintf("\n# %s %s\n\nOn %s.\n\n## Entries\n\n### %s %s\n%s\n", th.ID, th.Title, where, now, opt.Author, EscapeHeadings(strings.TrimSpace(text)))
	if err := r.LintGuard(th.Path, "", th.Marshal()); err != nil {
		return nil, err
	}
	if err := th.Save(); err != nil {
		return nil, err
	}
	return th, nil
}

// ResolveAnchor turns a path or item ID (plus optional heading) into a
// validated anchor. The path of an item's file anchors to the item, as its
// ID does, wherever the file is now. A story's narrative stays a path anchor,
// so that a heading in it is checked there, and its story is the item the
// thread is on all the same (itemOf, S-0965). It takes a finished item, which
// a reply's source may be; New is what refuses to open a thread on one.
func ResolveAnchor(r *workitem.Repo, on, heading string) (Anchor, error) {
	on = strings.TrimSpace(on)
	if on == "" {
		return Anchor{}, fmt.Errorf("an anchor is required: --on <path> or --on <item ID>")
	}
	var a Anchor
	if id := itemAt(r, on); id != "" {
		if it, err := r.Get(id); err == nil {
			on = it.ID
		}
	}
	if workitem.TypeOfID(workitem.CanonicalID(on)) != "" && !strings.Contains(on, "/") && !strings.HasSuffix(on, ".md") {
		it, err := r.Get(on)
		if err != nil {
			return Anchor{}, err
		}
		a.Item = it.ID
		rel, err := filepath.Rel(r.MainRoot, it.Path)
		if err != nil {
			return Anchor{}, err
		}
		a.Path = filepath.ToSlash(rel)
	} else {
		rel := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(on)), "./")
		abs := filepath.Join(r.Root, filepath.FromSlash(rel))
		if _, err := os.Stat(abs); err != nil {
			if _, err2 := os.Stat(filepath.Join(r.MainRoot, filepath.FromSlash(rel))); err2 != nil {
				return Anchor{}, fmt.Errorf("anchor %s does not exist in the repository", rel)
			}
		}
		a.Path = rel
	}
	if heading != "" {
		abs := filepath.Join(r.Root, filepath.FromSlash(a.Path))
		data, err := os.ReadFile(abs)
		if err != nil {
			data, err = os.ReadFile(filepath.Join(r.MainRoot, filepath.FromSlash(a.Path)))
		}
		if err != nil {
			return Anchor{}, err
		}
		if !HasHeading(string(data), heading) {
			return Anchor{}, fmt.Errorf("heading %q is not in %s", heading, a.Path)
		}
		a.Heading = strings.TrimSpace(heading)
	}
	return a, nil
}

// HasHeading reports whether a markdown document has the heading (any level,
// case-insensitive, ignoring surrounding whitespace).
func HasHeading(doc, heading string) bool {
	want := strings.ToLower(strings.TrimSpace(heading))
	for _, line := range strings.Split(doc, "\n") {
		if !strings.HasPrefix(line, "#") {
			continue
		}
		text := strings.ToLower(strings.TrimSpace(strings.TrimLeft(line, "#")))
		if text == want {
			return true
		}
	}
	return false
}

// Reply appends a plain entry. The status becomes answered when someone
// other than the opener replies and open when the opener follows up, so a
// resolved thread reopens on any reply; one on a finished item is refused
// with a *FinishedError, as opening a thread there is (ADR-0365): such a thread
// takes an overrule alone (OverruleDecision). While the act of a decision waits
// for the operator, only their reply answers the thread (WaitingAct).
func Reply(r *workitem.Repo, id, author, text string, now time.Time) (*Thread, error) {
	return ReplyWith(r, id, author, text, now, Marks{})
}

// ReplyWith appends an entry with marks (ADR-0090). A plain reply, with or
// without a source, sets the status as Reply does. A recommendation leaves
// the status as it was, so the thread still awaits the operator, who makes it
// the answer with Confirm; it is refused on a resolved thread, from the
// thread's opener, and on a permission thread when it begins with neither
// allow nor refuse. The operator-alone mark, which needs a recommendation, is
// written as its own paragraph above the source line (ADR-0206). A source
// must exist in the repository, and its heading in it, as an anchor must.
func ReplyWith(r *workitem.Repo, id, author, text string, now time.Time, marks Marks) (*Thread, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("a reply needs text")
	}
	if strings.TrimSpace(author) == "" {
		return nil, fmt.Errorf("an author is required")
	}
	if err := checkAuthor(author); err != nil {
		return nil, err
	}
	if marks.OperatorOnly && !marks.Recommendation {
		return nil, fmt.Errorf("only a recommendation is marked for the operator alone: mark the reply a recommendation too, or drop the operator-alone mark")
	}
	th, err := Get(r, id)
	if err != nil {
		return nil, err
	}
	if !th.Open() && !marks.Recommendation {
		if err := finished(r, th.Anchor); err != nil {
			return nil, fmt.Errorf("%s is resolved, and a reply would open it again: %w", th.ID, err)
		}
	}
	text = strings.TrimSpace(text)
	if d := th.WaitingAct(r); d != nil && Resolves(Entry{Text: text}) && !OperatorName(r, StoryOf(r, th), author) {
		return nil, fmt.Errorf("a reply on %s that begins as a resolve does would read as the end of the wait for the act the delegate's decision of %s left the operator: write it in other words, or resolve the thread with flai thread resolve", th.ID, d.At)
	}
	if marks.OperatorOnly {
		text += "\n\n" + operatorOnlyLine
	}
	if text, err = withActions(text, author, marks.Actions); err != nil {
		return nil, err
	}
	if marks.Source.Path != "" {
		a, err := ResolveAnchor(r, marks.Source.Path, marks.Source.Heading)
		if err != nil {
			return nil, fmt.Errorf("the source of a reply on %s: %w", th.ID, err)
		}
		marks.Source = Source{Path: a.Path, Heading: a.Heading}
		text += "\n\n" + sourceLine(marks.Source)
	}
	heading := author
	if marks.Recommendation {
		if !th.Open() {
			return nil, fmt.Errorf("%s is resolved: a recommendation needs a thread that awaits an answer", th.ID)
		}
		if author == th.Opener() {
			return nil, fmt.Errorf("%s opened %s: a recommendation answers someone else's thread", author, th.ID)
		}
		if err := checkPermissionRecommendation(th, text); err != nil {
			return nil, err
		}
		heading += recommendationMark
	}
	was := th.Marshal()
	stamp := now.UTC().Format(workitem.TimeFormat)
	th.Body = appendEntry(th.Body, stamp, heading, text)
	switch {
	case marks.Recommendation, author == Delegate && author != th.Opener(), th.WaitingAct(r) != nil:
		// the thread still awaits the operator, whom the delegate answers for
		// with Decide alone, or who has an act to carry out that this entry is
		// not their word on: the status stays as it was
	case author == th.Opener():
		th.Status = "open"
	default:
		th.Status = "answered"
	}
	if !contains(th.Participants, author) {
		th.Participants = append(th.Participants, author)
	}
	th.Updated = stamp
	return th, save(r, th, was)
}

// Confirm makes the pending recommendation the answer (ADR-0090): it appends
// an entry by author naming the recommendation's time and author, citing its
// source, and sets the status to answered. It is refused when no
// recommendation is pending, to the recommendation's own author, and to the
// delegate, which decides with Decide.
func Confirm(r *workitem.Repo, id, author string, now time.Time) (*Thread, error) {
	if strings.TrimSpace(author) == "" {
		return nil, fmt.Errorf("an author is required")
	}
	if err := checkAuthor(author); err != nil {
		return nil, err
	}
	if author == Delegate {
		return nil, errors.New("the delegate confirms no recommendation in the operator's name: it decides the thread with flai thread decide")
	}
	return confirm(r, id, author, now, func(th *Thread, p *Entry) (string, error) {
		if p.Author == author {
			return "", fmt.Errorf("%s made the recommendation on %s and cannot confirm it: the operator confirms it", author, th.ID)
		}
		return "", nil
	})
}

// ConfirmByTimeout is flai serve's confirmation of the pending
// recommendation in the operator's absence (ADR-0206): an entry by
// TimeoutAuthor, written as Confirm writes the operator's and saying it came
// after the given confirm_after with no answer from the operator, with the
// status answered. It is refused when no recommendation is pending, when it
// or the thread's opening entry is marked for the operator alone (ADR-0206,
// ADR-0345), when the opener or the delegate marked the thread as needing a
// credential or an act of a decision waits for the operator (ADR-0433 §§ 6, 7), when it was written less than after before now, and when the
// operator, the manifest's owner or the story's owner, wrote on the thread
// since it. Which threads it is asked for is the caller's.
func ConfirmByTimeout(r *workitem.Repo, id string, after time.Duration, now time.Time) (*Thread, error) {
	if after <= 0 {
		return nil, fmt.Errorf("confirming by timeout needs orchestration.permissions.confirm_after longer than zero, not %s: unset, nothing is confirmed", after)
	}
	return confirm(r, id, TimeoutAuthor, now, func(th *Thread, p *Entry) (string, error) {
		if p.OperatorOnly {
			return "", fmt.Errorf("the recommendation of %s %s on %s is marked for the operator alone: only the operator confirms it", p.At, p.Author, th.ID)
		}
		if th.OpenedForOperatorAlone() {
			return "", fmt.Errorf("%s's opener %s marked it for the operator alone (ADR-0345): only the operator confirms the recommendation of %s %s on it, with flai thread confirm %s or on the dashboard", th.ID, th.Opener(), p.At, p.Author, th.ID)
		}
		if l := th.leftFor(r, LeftForCredential); l != nil {
			return "", fmt.Errorf("the delegate marked %s as needing a credential at %s (ADR-0433): only the operator confirms the recommendation of %s %s on it, with flai thread confirm %s or on the dashboard", th.ID, l.At, p.At, p.Author, th.ID)
		}
		if d := th.WaitingAct(r); d != nil {
			return "", fmt.Errorf("the act the delegate's decision of %s on %s names waits for the operator (ADR-0433): only they answer it", d.At, th.ID)
		}
		if th.OpenedNeedingCredential() {
			return "", fmt.Errorf("%s's opener %s marked it as needing a credential (ADR-0433): only the operator confirms the recommendation of %s %s on it, with flai thread confirm %s or on the dashboard", th.ID, th.Opener(), p.At, p.Author, th.ID)
		}
		at, err := time.Parse(workitem.TimeFormat, p.At)
		if err != nil {
			return "", fmt.Errorf("the recommendation on %s has no readable time %q: %w", th.ID, p.At, err)
		}
		if waited := now.Sub(at); waited < after {
			return "", fmt.Errorf("the recommendation of %s %s on %s has waited %s, less than confirm_after %s: it is not confirmed yet", p.At, p.Author, th.ID, readableDuration(waited.Truncate(time.Second)), readableDuration(after))
		}
		story := StoryOf(r, th)
		if th.WroteSince(*p, func(name string) bool { return OperatorName(r, story, name) }) {
			return "", fmt.Errorf("the operator wrote on %s after the recommendation of %s %s: it is theirs to confirm", th.ID, p.At, p.Author)
		}
		return " after " + readableDuration(after) + " with no answer from the operator (orchestration.permissions.confirm_after)", nil
	})
}

// readableDuration writes d as Go does without its zero trailing units:
// 48h0m0s is 48h, 1h30m0s is 1h30m.
func readableDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}

// confirm appends a confirmation of the pending recommendation by author:
// check refuses it with an error or returns what the confirmation says after
// the recommendation's time and author. The entry cites the recommendation's
// source, and the status becomes answered.
func confirm(r *workitem.Repo, id, author string, now time.Time, check func(th *Thread, p *Entry) (string, error)) (*Thread, error) {
	th, err := Get(r, id)
	if err != nil {
		return nil, err
	}
	p := th.PendingRecommendation()
	if p == nil {
		return nil, fmt.Errorf("%s has no recommendation awaiting confirmation: confirm one that is the newest reply by someone other than the opener", th.ID)
	}
	more, err := check(th, p)
	if err != nil {
		return nil, err
	}
	text := fmt.Sprintf("%s%s %s%s.", confirmPrefix, p.At, p.Author, more)
	if p.Source != nil {
		text += "\n\n" + sourceLine(*p.Source)
	}
	was := th.Marshal()
	stamp := now.UTC().Format(workitem.TimeFormat)
	th.Body = appendEntry(th.Body, stamp, author, text)
	th.Status = "answered"
	if !contains(th.Participants, author) {
		th.Participants = append(th.Participants, author)
	}
	th.Updated = stamp
	return th, save(r, th, was)
}

// save writes the thread unless the change brings markdown the project's
// lint rejects (S-0179).
func save(r *workitem.Repo, th *Thread, was string) error {
	if err := r.LintGuard(th.Path, was, th.Marshal()); err != nil {
		return err
	}
	return th.Save()
}

// Resolve closes a thread, recording who did it and why. On a thread that asks
// for a waiver the entry says first what became of each criterion, and the
// resolve is refused with an *UnsettledWaiverError, writing nothing, when it
// leaves one neither ticked nor waived with no reason and no answer before it
// (ADR-0408).
func Resolve(r *workitem.Repo, id, author, reason string, now time.Time) (*Thread, error) {
	if err := checkAuthor(author); err != nil {
		return nil, err
	}
	th, err := Get(r, id)
	if err != nil {
		return nil, err
	}
	reason = strings.TrimSpace(reason)
	waivers, err := waiverNote(r, th, reason)
	if err != nil {
		return nil, err
	}
	was := th.Marshal()
	stamp := now.UTC().Format(workitem.TimeFormat)
	note := "Resolved."
	if said := strings.TrimSpace(waivers + " " + reason); said != "" {
		note = "Resolved: " + said
	}
	th.Body = appendEntry(th.Body, stamp, orDefault(author, "unknown"), note)
	th.Status = "resolved"
	if author != "" && !contains(th.Participants, author) {
		th.Participants = append(th.Participants, author)
	}
	th.Updated = stamp
	return th, save(r, th, was)
}

// appendEntry adds a dated entry to the body. Entries are headed by their
// second and author, and a recommendation's mark; one with the same heading
// as the last joins that entry, as narrative log entries and issue instances
// do (I-0043): a second identical heading fails the duplicate-heading rule
// (MD024). A line of text that reads as an entry's heading is escaped.
func appendEntry(body, stamp, author, text string) string {
	body = strings.TrimRight(body, "\n")
	text = EscapeHeadings(strings.TrimSpace(text))
	heading := fmt.Sprintf("### %s %s", stamp, author)
	if locs := entryHeading.FindAllStringIndex(body, -1); len(locs) > 0 {
		last := locs[len(locs)-1]
		if body[last[0]:last[1]] == heading {
			return body + "\n\n" + text + "\n"
		}
	}
	return body + "\n\n" + heading + "\n" + text + "\n"
}

// EscapeHeadings writes a backslash before each line of an entry's text that
// parseEntries would take for the heading of another entry, in a fenced block
// too, so that no text reads back as an entry by whoever the line names
// (I-0616). It is how each entry's text is kept.
func EscapeHeadings(text string) string {
	return entryHeading.ReplaceAllString(text, `\${0}`)
}

// checkAuthor refuses an author name that a heading could not hold as it is:
// one that ends in a mark, which only flai writes, or that has a line break.
func checkAuthor(name string) error {
	for _, mark := range []string{recommendationMark, decisionMark, leftMark, overruleMark} {
		if mark = strings.TrimSpace(mark); strings.HasSuffix(strings.TrimSpace(name), mark) {
			return fmt.Errorf("the author %q ends in %s, a mark flai writes itself on an entry: give the name without it", name, mark)
		}
	}
	if strings.ContainsAny(name, "\r\n") {
		return fmt.Errorf("the author %q has a line break: give the name on one line", name)
	}
	return nil
}

// StoryOf returns the story a thread is about, which the narrative mirror,
// the inbox, and a story's acceptance or cancellation take it to belong to:
// the story its story field records, the anchored story, the parent of an
// anchored task, or the story whose narrative, live or archived, the anchor's
// path is (S-0965). Empty for any other thread.
func StoryOf(r *workitem.Repo, th *Thread) string {
	if th.Story != "" {
		return th.Story
	}
	if th.Anchor.Item == "" {
		return narrativeAt(r, th.Anchor.Path)
	}
	return storyOfItem(r, th.Anchor.Item)
}

// Unresolved returns, in thread ID order, the threads not resolved, open or
// answered, whose StoryOf is story: on the story, on one of its tasks, on its
// narrative, or naming it in their story field (ADR-0377 §2). The rule
// no-open-question refuses a story's move to review over them (ADR-0410 §1).
// A thread file that cannot be read is an error naming the file, since it
// may be one of the story's.
func Unresolved(r *workitem.Repo, story string) ([]*Thread, error) {
	story = workitem.CanonicalID(strings.TrimSpace(story))
	if story == "" {
		return nil, nil
	}
	all, err := List(r)
	if err != nil {
		return nil, err
	}
	var out []*Thread
	for _, th := range all {
		if th.Open() && workitem.CanonicalID(StoryOf(r, th)) == story {
			out = append(out, th)
		}
	}
	return out, nil
}

// storyOfItem is the story an item is or belongs to: a story's own ID, a
// task's parent, and empty for an epic or an item that cannot be read.
func storyOfItem(r *workitem.Repo, id string) string {
	switch workitem.TypeOfID(workitem.CanonicalID(id)) {
	case workitem.Story:
		return id
	case workitem.Task:
		if it, err := r.Get(id); err == nil {
			return it.Parent
		}
	}
	return ""
}

// OperatorName says whether name is one of the operator's names for a thread
// on story: the manifest's owner and the story's owner, those ADR-0097 takes
// an answer from, or "designer" when neither is named, as the dashboard's
// inbox.designer reads it (ADR-0181).
func OperatorName(r *workitem.Repo, story, name string) bool {
	owner := r.Manifest.Owner
	if owner != "" && name == owner {
		return true
	}
	storyOwner := ""
	if story != "" {
		if it, err := r.Get(story); err == nil {
			storyOwner = it.Owner
		}
	}
	if storyOwner != "" {
		return name == storyOwner
	}
	return owner == "" && name == "designer"
}

// OperatorReply is the operator's newest reply on an open thread of a story's,
// as OperatorReplies finds it: the thread, the entry, and whether flai wrote
// on the thread after it.
type OperatorReply struct {
	Thread string
	Entry  Entry
	// FlaiAfter is true when an entry by FlaiAuthor follows the reply, such as
	// flai's note that it could not send the story back for it.
	FlaiAfter bool
}

// OperatorReplies answers, for each open thread whose StoryOf is story, and
// each resolved while the act of a decision waited for the operator, in
// ID order, the newest entry written after since by one of the operator's
// names for it (OperatorName) that is not flai's, an agent's (AgentAuthor), a
// strategic agent's, or a resolve: the operator's reply since the story came
// to wait for its acceptance (S-1061). Entries carry their second only, so one in
// since's second is not after it. A thread whose newest entry is a
// recommendation awaiting confirmation gives none, being the operator's to
// answer still; a confirmation of the operator's is a reply, and so is a
// decision of the delegate's, which answers for them (ADR-0433 §5), save one
// that asks nothing more of the story (Decision.settles). A thread
// where the act of a decision waits for the operator gives none (WaitingAct);
// a resolve after since that ended such a wait gives that decision, which
// answers only then (ADR-0436), save the resolve of an agent of the story's,
// which knows, or of flai's, which settles a thread and does no act.
func OperatorReplies(r *workitem.Repo, story string, since time.Time) ([]OperatorReply, error) {
	all, err := List(r)
	if err != nil {
		return nil, err
	}
	own := ownerNames(r, Owner{Kind: OwnerStory, Name: "agent-" + story, Story: story})
	var out []OperatorReply
	for _, th := range all {
		if !th.Open() && th.ActResolved(r) == nil || StoryOf(r, th) != story || th.WaitingAct(r) != nil {
			continue
		}
		es := th.Entries()
		if p := th.PendingRecommendation(); p != nil && len(es) > 0 && es[len(es)-1].At == p.At && es[len(es)-1].Author == p.Author {
			continue
		}
		flaiAfter := false
		for i := len(es) - 1; i >= 0; i-- {
			e := es[i]
			if at, err := time.Parse(workitem.TimeFormat, e.At); err != nil || !at.After(since) {
				break
			}
			if Resolves(e) {
				if d := th.actIn(r, es[:i]); d != nil {
					if !FlaiAuthor(e.Author) && !own(e.Author) {
						out = append(out, OperatorReply{Thread: th.ID, Entry: *d, FlaiAfter: flaiAfter})
					}
					break
				}
			}
			if FlaiAuthor(e.Author) {
				flaiAfter = true
				continue
			}
			if e.Decision.settles() {
				continue
			}
			if e.Decision == nil && (AgentAuthor(e.Author) || workitem.IsActivityKind(e.Author) || Resolves(e) || !OperatorName(r, story, e.Author)) {
				continue
			}
			out = append(out, OperatorReply{Thread: th.ID, Entry: e, FlaiAfter: flaiAfter})
			break
		}
	}
	return out, nil
}

// Resolves reports whether the entry is the note Resolve writes, "Resolved."
// or "Resolved: <reason>".
func Resolves(e Entry) bool {
	return e.Text == "Resolved." || strings.HasPrefix(e.Text, "Resolved: ")
}

const (
	mirrorStart = "<!-- threads:start -->"
	mirrorEnd   = "<!-- threads:end -->"
)

// MirrorNarrative rewrites the generated block under "## Open questions" in
// the story's narrative to list its unresolved threads, so a fresh agent
// sees them without the dashboard. Missing narrative: nothing to do.
func MirrorNarrative(r *workitem.Repo, storyID string) error {
	path := r.NarrativePath(storyID)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil // no narrative yet, nothing to mirror into
	}
	if err != nil {
		return err
	}
	all, err := List(r)
	if err != nil {
		return err
	}
	var lines []string
	for _, th := range all {
		if th.Open() && StoryOf(r, th) == storyID {
			lines = append(lines, fmt.Sprintf("- %s (%s, %s, %s): %s", th.ID, th.Status, th.Opener(), th.Updated[:10], th.Title))
		}
	}
	doc := string(data)
	block := ""
	if len(lines) > 0 {
		block = mirrorStart + "\nThreads on this story (flai thread show <id>):\n" + strings.Join(lines, "\n") + "\n" + mirrorEnd + "\n"
	}
	if i := strings.Index(doc, mirrorStart); i >= 0 {
		j := strings.Index(doc, mirrorEnd)
		if j < i {
			return fmt.Errorf("%s: malformed threads block", path)
		}
		before, after := doc[:i], strings.TrimPrefix(doc[j+len(mirrorEnd):], "\n")
		if block == "" && strings.HasSuffix(before, "\n\n") {
			// the block went with a blank line above it: keep one, not two (MD012)
			after = strings.TrimLeft(after, "\n")
		}
		doc = before + block + after
	} else if block != "" {
		h := "## Open questions"
		i := strings.Index(doc, "\n"+h)
		if i < 0 {
			return nil
		}
		eol := strings.Index(doc[i+1:], "\n")
		if eol < 0 {
			doc += "\n" + block
		} else {
			at := i + 1 + eol + 1
			doc = doc[:at] + block + doc[at:]
		}
	}
	if doc == string(data) {
		return nil
	}
	return atomicfile.WriteFile(path, []byte(doc), 0o644)
}

func num(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "TH-"))
	return n
}

func orSlug(title string) string {
	if s := template.CutSlug(template.Slug(title), template.SlugMax); s != "" {
		return s
	}
	return "thread"
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// View is a thread as flai prints it and the dashboard reads it: the front
// matter, the path relative to the repository, the entries, the story the
// thread belongs to, and the recommendation awaiting the operator's
// confirmation, null when there is none. A thread that asks the operator to
// waive criteria has waiver_ask too, what became of each (ADR-0408).
func View(r *workitem.Repo, th *Thread) map[string]any {
	path := th.Path
	if rel, err := filepath.Rel(r.MainRoot, th.Path); err == nil {
		path = filepath.ToSlash(rel)
	}
	v := map[string]any{
		"id": th.ID, "title": th.Title, "anchor": th.Anchor, "status": th.Status,
		"participants": th.Participants, "created": th.Created, "updated": th.Updated,
		"path": path, "entries": th.Entries(), "story": StoryOf(r, th),
		"pending_recommendation": th.PendingRecommendation(),
	}
	if ask := th.WaiverAsk(r); ask != nil {
		v["waiver_ask"] = ask
	}
	if th.NeedsCredential(r) {
		v["needs_credential"] = true
	}
	if th.AwaitsCredential(r) {
		v["awaits_credential"] = true
	}
	if l := th.Left(r); l != nil {
		v["left"] = l
	}
	if d := th.WaitingAct(r); d != nil {
		v["waiting_act"] = d
	}
	return v
}
