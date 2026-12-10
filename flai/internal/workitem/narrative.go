package workitem

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/goccy/go-yaml"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
)

// Narrative is the front matter of wip/agents/<story>.md.
type Narrative struct {
	Stream  string `yaml:"stream" json:"stream"`
	Title   string `yaml:"title" json:"title"`
	Updated string `yaml:"updated" json:"updated"`
	Agent   string `yaml:"agent" json:"agent"`
	Session string `yaml:"session" json:"session"`
	// Host names the host whose flai stream open last opened the stream
	// (ADR-0064); empty in a narrative opened before it was recorded.
	Host string `yaml:"host,omitempty" json:"host,omitempty"`

	Path string `yaml:"-" json:"path"`
	Body string `yaml:"-" json:"body"`
}

// NarrativePath is wip/agents/<id>.md.
func (r *Repo) NarrativePath(storyID string) string {
	return filepath.Join(r.AgentsDir(), storyID+".md")
}

// ReadNarrative loads a narrative.
func ReadNarrative(path string) (*Narrative, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fm, body, err := SplitFrontMatter(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var n Narrative
	if err := yaml.Unmarshal([]byte(fm), &n); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	n.Path, n.Body = path, body
	return &n, nil
}

// Marshal renders the narrative document.
func (n *Narrative) Marshal() string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "stream: %s\n", n.Stream)
	fmt.Fprintf(&b, "title: %s\n", Scalar(n.Title))
	fmt.Fprintf(&b, "updated: %s\n", n.Updated)
	fmt.Fprintf(&b, "agent: %s\n", Scalar(n.Agent))
	fmt.Fprintf(&b, "session: %s\n", Scalar(n.Session))
	if n.Host != "" {
		fmt.Fprintf(&b, "host: %s\n", Scalar(n.Host))
	}
	b.WriteString("---\n")
	b.WriteString(n.Body)
	return b.String()
}

// Save writes the narrative as it is. Inside this package it is the write a
// holder of the narratives lock makes, after it has read the narrative
// inside the lock.
func (n *Narrative) Save() error {
	if err := os.MkdirAll(filepath.Dir(n.Path), 0o755); err != nil {
		return err
	}
	return atomicfile.WriteFile(n.Path, []byte(n.Marshal()), 0o644)
}

// beforeNarrativeSave runs between a read-then-save's read of a narrative
// and its save: a variable, so that a test can bring another writer's save
// in between.
var beforeNarrativeSave = func() {}

// StreamOptions identify the agent opening or logging a stream.
type StreamOptions struct {
	Agent   string
	Session string
	// Host is the name of the host opening the stream, recorded by
	// OpenStream and ReopenStream.
	Host string
	Now  time.Time
}

// ThisHost is the name this host goes by, as a narrative records it, or ""
// when the system does not say.
func ThisHost() string {
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	return h
}

// StreamExistsError is OpenStream's refusal of a story whose narrative
// exists already.
type StreamExistsError struct{ ID, Path string }

func (e *StreamExistsError) Error() string {
	return fmt.Sprintf("stream %s already exists at %s", e.ID, e.Path)
}

// OpenStream creates the narrative for a story from the template. A
// narrative that is empty or holds only whitespace, as a crash mid-write
// leaves one (I-0137), counts as none and is written afresh; one with any
// other content fails with a *StreamExistsError and is left as it is. It
// looks for the narrative and writes it under the narratives lock.
func (r *Repo) OpenStream(story *Item, opt StreamOptions) (*Narrative, error) {
	if story.Type != Story {
		return nil, fmt.Errorf("%s is a %s; streams belong to stories", story.ID, story.Type)
	}
	path := r.NarrativePath(story.ID)
	unlock, err := r.lockNarratives()
	if err != nil {
		return nil, fmt.Errorf("open %s's narrative at %s: nothing was written: %w", story.ID, path, err)
	}
	defer unlock()
	replacing := false
	if info, err := os.Stat(path); err == nil {
		if !blankFile(path, info) {
			return nil, &StreamExistsError{ID: story.ID, Path: path}
		}
		replacing = true
	}
	now := opt.Now.UTC().Format(TimeFormat)
	doc, err := r.renderItemTemplate("narrative", map[string]any{
		"id": story.ID, "title": story.Title, "now": now, "today": now[:10],
		"agent": orDefault(opt.Agent, "agent"), "session": opt.Session,
	})
	if err != nil {
		return nil, err
	}
	fm, body, err := SplitFrontMatter(doc)
	if err != nil {
		return nil, fmt.Errorf("narrative template: %w", err)
	}
	var n Narrative
	if err := yaml.Unmarshal([]byte(fm), &n); err != nil {
		return nil, fmt.Errorf("narrative template: %w", err)
	}
	n.Path, n.Body, n.Host = path, body, opt.Host
	if err := n.Save(); err != nil {
		return nil, err
	}
	if replacing {
		slog.Default().Info("empty narrative replaced from the template",
			"component", "workitem", "story", story.ID, "path", path)
	}
	return &n, nil
}

// blankFile reports whether the file at path is a regular file holding
// nothing but whitespace. A file it cannot read is not blank.
func blankFile(path string, info os.FileInfo) bool {
	if !info.Mode().IsRegular() {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && strings.TrimSpace(string(data)) == ""
}

// ReopenStream takes up a story's narrative that exists already, as on a
// host other than the one that opened it (ADR-0064): it keeps the body, and
// records the agent, session, and host opening it now where they are given
// and differ. It saves only what changed, reading the narrative and saving
// it under the narratives lock.
func (r *Repo) ReopenStream(story *Item, opt StreamOptions) (*Narrative, error) {
	unlock, err := r.lockNarratives()
	if err != nil {
		return nil, fmt.Errorf("take up %s's narrative: nothing was written: %w", story.ID, err)
	}
	defer unlock()
	n, err := ReadNarrative(r.NarrativePath(story.ID))
	if err != nil {
		return nil, err
	}
	was := n.Marshal()
	if opt.Agent != "" {
		n.Agent = opt.Agent
	}
	if opt.Session != "" {
		n.Session = opt.Session
	}
	if opt.Host != "" {
		n.Host = opt.Host
	}
	if n.Marshal() == was {
		return n, nil
	}
	n.Updated = opt.Now.UTC().Format(TimeFormat)
	if err := r.LintGuard(n.Path, was, n.Marshal()); err != nil {
		return nil, err
	}
	beforeNarrativeSave()
	if err := n.Save(); err != nil {
		return nil, err
	}
	return n, nil
}

// LogStream appends a timestamped entry to the narrative's Log section,
// reading the narrative and saving it under the narratives lock.
func (r *Repo) LogStream(storyID, entry string, opt StreamOptions) (*Narrative, error) {
	if strings.TrimSpace(entry) == "" {
		return nil, fmt.Errorf("an entry is required")
	}
	unlock, err := r.lockNarratives()
	if err != nil {
		return nil, fmt.Errorf("log to %s's narrative: nothing was written: %w", storyID, err)
	}
	defer unlock()
	var n *Narrative
	for _, cand := range idCandidates(storyID) {
		n, err = ReadNarrative(r.NarrativePath(cand))
		if !os.IsNotExist(err) {
			break
		}
	}
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("no stream for %s; open one with `flai stream open %s`", storyID, CanonicalID(storyID))
	}
	if err != nil {
		return nil, err
	}
	was := n.Marshal()
	now := opt.Now.UTC().Format(TimeFormat)
	if !strings.Contains(n.Body, "\n## Log") && !strings.HasPrefix(n.Body, "## Log") {
		n.Body = strings.TrimRight(n.Body, "\n") + "\n\n## Log\n"
	}
	// Headings are second-resolution timestamps; two entries in the same
	// second share one heading so the narrative never carries duplicate
	// headings (markdownlint MD024).
	body := strings.TrimRight(n.Body, "\n")
	if lastHeading(body) == "### "+now {
		n.Body = body + "\n\n" + strings.TrimSpace(entry) + "\n"
	} else {
		n.Body = body + "\n\n### " + now + "\n" + strings.TrimSpace(entry) + "\n"
	}
	n.Updated = now
	if opt.Agent != "" {
		n.Agent = opt.Agent
	}
	if opt.Session != "" {
		n.Session = opt.Session
	}
	if err := r.LintGuard(n.Path, was, n.Marshal()); err != nil {
		return nil, err
	}
	beforeNarrativeSave()
	if err := n.Save(); err != nil {
		return nil, err
	}
	return n, nil
}

// The sections SetStreamState and WriteStreamState write.
const (
	ContextSection       = "Context"
	CurrentState         = "Current state"
	NextSteps            = "Next steps"
	DecisionsSection     = "Decisions"
	OpenQuestionsSection = "Open questions"
)

// NarrativeSections are a narrative's second-level headings, without "## ",
// in the order the narrative template gives them.
var NarrativeSections = []string{ContextSection, CurrentState, NextSteps, DecisionsSection, OpenQuestionsSection, "Log"}

// StreamText is what WriteStreamState writes to a story's narrative. Current,
// Next, and Context each replace their section's text; an empty one leaves
// its section alone. Each entry of Decisions is appended as a bullet under
// ## Decisions, and each entry of Questions as a dated bullet under ## Open
// questions, above the block that mirrors threads; a blank entry is dropped.
type StreamText struct {
	Current   string
	Next      string
	Context   string
	Decisions []string
	Questions []string
}

// StreamRefusedError is SetStreamState's refusal of a story whose narrative
// state it may not write: one not in progress or in review, or one with no
// narrative.
type StreamRefusedError struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

func (e *StreamRefusedError) Error() string { return e.Reason }

// StreamState is what SetStreamState did to a story's narrative.
type StreamState struct {
	Stream string `json:"stream"`
	Path   string `json:"path"`
	// Updated is the narrative's updated stamp after the write, or as it was
	// when nothing changed.
	Updated string `json:"updated"`
	// Written are the sections given text, in the order the narrative
	// template gives them: Context, Current state, Next steps, Decisions, and
	// Open questions.
	Written []string `json:"written"`
	// Changed is false when the narrative already held the text given, and
	// nothing was written.
	Changed bool `json:"changed"`
}

// stateHeading is a line that would end a section written into a narrative:
// a first- or second-level heading.
var stateHeading = regexp.MustCompile(`^ {0,3}#{1,2}(\s|$)`)

// SetStreamState replaces what is under a story's narrative's ## Current
// state with current and under ## Next steps with next, as WriteStreamState
// does given those two alone.
func (r *Repo) SetStreamState(storyID, current, next string, opt StreamOptions) (*StreamState, error) {
	return r.WriteStreamState(storyID, StreamText{Current: current, Next: next}, opt)
}

// WriteStreamState writes text to a story's narrative: it replaces what is
// under ## Context, ## Current state, and ## Next steps with the texts given
// for them, appends each decision as a bullet under ## Decisions and each
// question as a bullet dated today under ## Open questions, above the block
// that mirrors threads, which it keeps byte for byte; it leaves every other
// section as it was, and writes wip/agents/index.md again. An empty text
// leaves its section alone; a missing section is inserted where the template
// puts it. It stamps updated, and records the agent and session given, as
// LogStream does, and appends nothing to the log. It refuses, with a
// *StreamRefusedError, a story not in progress or in review, a state of the
// active or the waiting kind (ADR-0301 §2), and one with no narrative, and,
// with an *mdlint.Error, text the project's lint rejects. It reads the
// narrative, saves it, and writes the index under the narratives lock.
func (r *Repo) WriteStreamState(storyID string, text StreamText, opt StreamOptions) (*StreamState, error) {
	current, next, context := strings.TrimSpace(text.Current), strings.TrimSpace(text.Next), strings.TrimSpace(text.Context)
	decisions, questions := entries(text.Decisions), entries(text.Questions)
	if current == "" && next == "" && context == "" && len(decisions) == 0 && len(questions) == 0 {
		return nil, fmt.Errorf("nothing to write to %s's narrative: give the current state, the next steps, the context, a decision, or a question", storyID)
	}
	texts := []struct{ name, text string }{{ContextSection, context}, {CurrentState, current}, {NextSteps, next}}
	checked := slices.Clone(texts)
	for _, d := range decisions {
		checked = append(checked, struct{ name, text string }{"decision", d})
	}
	for _, q := range questions {
		checked = append(checked, struct{ name, text string }{"question", q})
	}
	for _, t := range checked {
		for _, l := range strings.Split(t.text, "\n") {
			if stateHeading.MatchString(l) {
				return nil, fmt.Errorf("the %s text for %s holds the heading %q, which would end the section: use ### or deeper for a heading inside it", strings.ToLower(t.name), storyID, l)
			}
		}
	}
	story, err := r.Get(storyID)
	if err != nil {
		return nil, err
	}
	if story.Type != Story {
		return nil, fmt.Errorf("%s is a %s; narratives belong to stories, so give its story's ID", story.ID, story.Type)
	}
	if kind := r.Flow().Kind(story.Status); !underwayKind(kind) {
		start := pullTarget(r.Flow())
		reason := fmt.Sprintf("%s is %s, and only a story in progress or in review has its narrative's state written; move it to %s first with `flai move %s %s`", story.ID, story.Status, start, story.ID, start)
		if closedKind(kind) {
			reason = fmt.Sprintf("%s is %s, so its narrative is finished and keeps the state it closed with; write new work's state in the narrative of the story that takes it up", story.ID, story.Status)
		}
		return nil, &StreamRefusedError{ID: story.ID, Status: story.Status, Reason: reason}
	}
	unlock, err := r.lockNarratives()
	if err != nil {
		return nil, fmt.Errorf("write %s's narrative state: nothing was written: %w", story.ID, err)
	}
	defer unlock()
	n, err := ReadNarrative(r.NarrativePath(story.ID))
	if os.IsNotExist(err) {
		return nil, &StreamRefusedError{ID: story.ID, Status: story.Status,
			Reason: fmt.Sprintf("%s is %s but has no narrative at %s; open one with `flai stream open %s`", story.ID, story.Status, r.NarrativePath(story.ID), story.ID)}
	}
	if err != nil {
		return nil, err
	}
	res := &StreamState{Stream: n.Stream, Path: n.Path, Written: []string{}}
	body := n.Body
	for _, t := range texts {
		if t.text != "" {
			body = replaceSection(body, t.name, t.text)
			res.Written = append(res.Written, t.name)
		}
	}
	if len(decisions) > 0 {
		body = appendBullets(body, DecisionsSection, decisions)
		res.Written = append(res.Written, DecisionsSection)
	}
	if len(questions) > 0 {
		day := opt.Now.UTC().Format("2006-01-02")
		dated := make([]string, len(questions))
		for i, q := range questions {
			dated[i] = day + ": " + q
		}
		body = appendBullets(body, OpenQuestionsSection, dated)
		res.Written = append(res.Written, OpenQuestionsSection)
	}
	if body == n.Body {
		res.Updated = n.Updated
		return res, nil
	}
	was := n.Marshal()
	n.Body = body
	n.Updated = opt.Now.UTC().Format(TimeFormat)
	if opt.Agent != "" {
		n.Agent = opt.Agent
	}
	if opt.Session != "" {
		n.Session = opt.Session
	}
	if err := r.LintGuard(n.Path, was, n.Marshal()); err != nil {
		return nil, err
	}
	beforeNarrativeSave()
	if err := n.Save(); err != nil {
		return nil, err
	}
	res.Updated, res.Changed = n.Updated, true
	// the index is written under the narratives lock this already holds,
	// which is not taken twice
	items, err := r.List(false)
	if err == nil {
		err = r.writeIndexLocked(items, opt.Now)
	}
	if err != nil {
		return nil, fmt.Errorf("write the narratives' index after writing %s's state, which was written; any flai move writes the index again: %w", story.ID, err)
	}
	return res, nil
}

// Section is one second-level section of a narrative.
type Section struct {
	// Name is the heading without "## ".
	Name string
	// Line is the heading's line, 1-based in the text it was found in.
	Line int
	// Text is what is under the heading up to the next second-level
	// heading, without the blank lines at either end.
	Text string
}

// NarrativeSection finds the section headed "## <name>" in text, a
// narrative's body or its whole file; ok is false when text has none.
func NarrativeSection(text, name string) (s Section, ok bool) {
	lines := strings.Split(text, "\n")
	start, end := sectionSpan(lines, name)
	if start < 0 {
		return Section{}, false
	}
	under := lines[start+1 : end]
	for len(under) > 0 && strings.TrimSpace(under[0]) == "" {
		under = under[1:]
	}
	for len(under) > 0 && strings.TrimSpace(under[len(under)-1]) == "" {
		under = under[:len(under)-1]
	}
	return Section{Name: name, Line: start + 1, Text: strings.Join(under, "\n")}, true
}

// listMarker is the indent and list marker that open a line, which
// scripts/close-out.sh strips before it asks whether a line says anything.
var listMarker = regexp.MustCompile(`^\s*([-*]|[0-9]+\.)?\s*`)

// Written reports whether the section says something: a line with more than
// a list marker, as the close-out requires of Current state and Next steps.
// The template's lone "1." under Next steps is not written.
func (s Section) Written() bool {
	for _, l := range strings.Split(s.Text, "\n") {
		if listMarker.ReplaceAllString(l, "") != "" {
			return true
		}
	}
	return false
}

// sectionSpan is the index in lines of the heading "## <name>" and of the
// next second-level heading after it, or len(lines) when none follows; start
// is -1 when lines have no such heading.
func sectionSpan(lines []string, name string) (start, end int) {
	start = -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "## "+name {
			start = i
			break
		}
	}
	if start < 0 {
		return -1, -1
	}
	for i := start + 1; i < len(lines); i++ {
		if narrativeSectionHeading.MatchString(lines[i]) {
			return start, i
		}
	}
	return start, len(lines)
}

// replaceSection puts text under body's "## <name>", in place of what was
// there, with one blank line after the heading and one before the next.
// Without such a heading it inserts one before the first section that
// follows it in NarrativeSections, or at the end when none does.
func replaceSection(body, name, text string) string {
	lines := strings.Split(body, "\n")
	start, end := sectionSpan(lines, name)
	if start < 0 {
		at := len(lines)
		for _, later := range NarrativeSections[slices.Index(NarrativeSections, name)+1:] {
			if s, _ := sectionSpan(lines, later); s >= 0 {
				at = s
				break
			}
		}
		if at == len(lines) {
			lines = append(strings.Split(strings.TrimRight(body, "\n"), "\n"), "", "## "+name)
			start, end = len(lines)-1, len(lines)
		} else {
			heading := []string{"## " + name}
			if at > 0 && strings.TrimSpace(lines[at-1]) != "" {
				heading = []string{"", "## " + name}
			}
			lines = slices.Concat(lines[:at], heading, lines[at:])
			start = at + len(heading) - 1
			end = start + 1
		}
	}
	out := slices.Concat(lines[:start+1], []string{""}, strings.Split(text, "\n"), []string{""}, lines[end:])
	return strings.Join(out, "\n")
}

// entries are the texts given, each trimmed, with one leading list marker
// dropped, since each is written as a bullet of its own, and the blank ones
// left out.
func entries(texts []string) []string {
	var out []string
	for _, t := range texts {
		t = strings.TrimSpace(t)
		if m := leadingMarker.FindStringIndex(t); m != nil {
			t = strings.TrimSpace(t[m[1]:])
		}
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// leadingMarker is a bullet's marker opening a text: a dash, star, or plus
// and the space after it.
var leadingMarker = regexp.MustCompile(`^[-*+][ \t]+`)

// appendBullets adds each entry as a bullet at the end of body's "## <name>",
// its later lines indented under it, with blank lines around the list where
// the section has other text. Under ## Open questions the bullets go above
// the block that mirrors threads, which is left byte for byte as it was.
// Without such a heading it inserts the section where the template puts it.
func appendBullets(body, name string, entries []string) string {
	var list []string
	for _, e := range entries {
		for i, l := range strings.Split(e, "\n") {
			switch {
			case i == 0:
				list = append(list, "- "+l)
			case strings.TrimSpace(l) == "":
				list = append(list, "")
			default:
				list = append(list, "  "+l)
			}
		}
	}
	lines := strings.Split(body, "\n")
	start, end := sectionSpan(lines, name)
	if start < 0 {
		return replaceSection(body, name, strings.Join(list, "\n"))
	}
	at := end
	for i := start + 1; i < end; i++ {
		if strings.Contains(lines[i], "<!-- threads:start -->") {
			at = i
			break
		}
	}
	for at > start+1 && strings.TrimSpace(lines[at-1]) == "" {
		at--
	}
	if prev := lines[at-1]; at == start+1 || !narrativeBullet.MatchString(prev) && !narrativeContinuation.MatchString(prev) {
		list = append([]string{""}, list...)
	}
	if at < len(lines) && strings.TrimSpace(lines[at]) != "" {
		list = append(list, "")
	}
	return strings.Join(slices.Concat(lines[:at], list, lines[at:]), "\n")
}

var narrativeSectionHeading = regexp.MustCompile(`^##\s`)
var narrativeBullet = regexp.MustCompile(`^\s*[-*]\s+(.*\S)\s*$`)
var narrativeContinuation = regexp.MustCompile(`^\s{2,}\S`)

// OpenQuestions are the bullets under a narrative's ## Open questions,
// outside the block flai generates to mirror threads (a mirrored thread is
// tracked, and closes, as a thread; a hand-written bullet stays until it is
// answered with AnswerOpenQuestion or removed by hand).
func OpenQuestions(body string) []string {
	lines := strings.Split(body, "\n")
	start := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "## Open questions" {
			start = i
			break
		}
	}
	if start < 0 {
		return nil
	}
	var out []string
	generated := false
	for _, line := range lines[start+1:] {
		if narrativeSectionHeading.MatchString(line) {
			break
		}
		switch {
		case strings.Contains(line, "<!-- threads:start -->"):
			generated = true
		case strings.Contains(line, "<!-- threads:end -->"):
			generated = false
		case !generated:
			if m := narrativeBullet.FindStringSubmatch(line); m != nil {
				out = append(out, m[1])
			} else if len(out) > 0 && narrativeContinuation.MatchString(line) {
				out[len(out)-1] += " " + strings.TrimSpace(line)
			}
		}
	}
	return out
}

// AnswerOpenQuestion removes the bullet under a story's narrative's ## Open
// questions matching question (exactly as OpenQuestions returns it, so the
// caller passes back a title an inbox entry already showed) and records the
// answer under ## Decisions (design/system/agent-narrative.md: "Answered
// questions move to Decisions"). It refuses if none matches, so an answer
// can never silently land nowhere. It reads the narrative and saves it under
// the narratives lock.
func (r *Repo) AnswerOpenQuestion(storyID, question, answer, by string, now time.Time) (*Narrative, error) {
	unlock, err := r.lockNarratives()
	if err != nil {
		return nil, fmt.Errorf("answer %q in %s's narrative: nothing was written: %w", question, storyID, err)
	}
	defer unlock()
	var n *Narrative
	for _, cand := range idCandidates(storyID) {
		n, err = ReadNarrative(r.NarrativePath(cand))
		if !os.IsNotExist(err) {
			break
		}
	}
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("no stream for %s; open one with `flai stream open %s`", storyID, CanonicalID(storyID))
	}
	if err != nil {
		return nil, err
	}
	was := n.Marshal()

	lines := strings.Split(n.Body, "\n")
	secStart := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "## Open questions" {
			secStart = i
			break
		}
	}
	if secStart < 0 {
		return nil, fmt.Errorf("%s's narrative has no ## Open questions section", n.Stream)
	}
	secEnd := len(lines)
	for i := secStart + 1; i < len(lines); i++ {
		if narrativeSectionHeading.MatchString(lines[i]) {
			secEnd = i
			break
		}
	}

	bStart, bEnd, generated := -1, -1, false
	for i := secStart + 1; i < secEnd; {
		switch {
		case strings.Contains(lines[i], "<!-- threads:start -->"):
			generated, i = true, i+1
		case strings.Contains(lines[i], "<!-- threads:end -->"):
			generated, i = false, i+1
		case generated:
			i++
		default:
			m := narrativeBullet.FindStringSubmatch(lines[i])
			if m == nil {
				i++
				continue
			}
			text, j := m[1], i+1
			for j < secEnd && narrativeContinuation.MatchString(lines[j]) {
				text += " " + strings.TrimSpace(lines[j])
				j++
			}
			if text == question {
				bStart, bEnd = i, j
				i = secEnd // found it; stop
			} else {
				i = j
			}
		}
	}
	if bStart < 0 {
		return nil, fmt.Errorf("%s's narrative has no open question matching %q", n.Stream, question)
	}
	lines = append(lines[:bStart], lines[bEnd:]...)
	// The bullet's blank lines above and below meet where it was: keep one
	// (markdownlint MD012, I-0139).
	for bStart > 0 && bStart < len(lines) && strings.TrimSpace(lines[bStart-1]) == "" && strings.TrimSpace(lines[bStart]) == "" {
		lines = append(lines[:bStart], lines[bStart+1:]...)
	}

	entry := fmt.Sprintf("- %s: %s — %s (answered by %s)", now.UTC().Format("2006-01-02"), question, strings.TrimSpace(answer), orDefault(by, "designer"))
	dStart := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "## Decisions" {
			dStart = i
			break
		}
	}
	if dStart < 0 {
		n.Body = strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n\n## Decisions\n" + entry + "\n"
	} else {
		dEnd := len(lines)
		for i := dStart + 1; i < len(lines); i++ {
			if narrativeSectionHeading.MatchString(lines[i]) {
				dEnd = i
				break
			}
		}
		for dEnd > dStart+1 && strings.TrimSpace(lines[dEnd-1]) == "" {
			dEnd--
		}
		out := append([]string{}, lines[:dEnd]...)
		out = append(out, entry)
		out = append(out, lines[dEnd:]...)
		n.Body = strings.Join(out, "\n")
	}
	n.Updated = now.UTC().Format(TimeFormat)
	if err := r.LintGuard(n.Path, was, n.Marshal()); err != nil {
		return nil, err
	}
	beforeNarrativeSave()
	if err := n.Save(); err != nil {
		return nil, err
	}
	return n, nil
}

// ActiveNarratives lists narratives under wip/agents: the S-*.md files, so
// not the strategic agents' activity documents. A file that does not parse,
// such as an empty one, is not among them: unreadable names its stream, from
// its file name, so that one story's broken narrative fails no other story's
// command (I-0129).
func (r *Repo) ActiveNarratives() (narratives []*Narrative, unreadable []string) {
	matches, _ := filepath.Glob(filepath.Join(r.AgentsDir(), "S-*.md"))
	for _, m := range matches {
		n, err := ReadNarrative(m)
		if err != nil {
			unreadable = append(unreadable, strings.TrimSuffix(filepath.Base(m), ".md"))
			continue
		}
		narratives = append(narratives, n)
	}
	sort.Slice(narratives, func(i, j int) bool { return lessID(narratives[i].Stream, narratives[j].Stream) })
	return narratives, unreadable
}

// WriteIndex regenerates wip/agents/index.md from the active narratives and,
// under a heading of their own, the strategic agents' activity documents, in
// the order of the project's ActivityKinds. It lists the narratives and
// writes the index under the narratives lock, so that the index is not
// written from a listing made before another writer's save.
func (r *Repo) WriteIndex(items []*Item, now time.Time) error {
	unlock, err := r.lockNarratives()
	if err != nil {
		return fmt.Errorf("write the narratives' index %s: nothing was written: %w", filepath.Join(r.AgentsDir(), "index.md"), err)
	}
	defer unlock()
	return r.writeIndexLocked(items, now)
}

// writeIndexLocked is WriteIndex's listing and write, made by a holder of the
// narratives lock, such as WriteStreamState, which has saved a narrative
// under it.
func (r *Repo) writeIndexLocked(items []*Item, now time.Time) error {
	kinds, err := r.ActivityKinds()
	if err != nil {
		return err
	}
	narratives, unreadable := r.ActiveNarratives()
	status := map[string]string{}
	for _, it := range items {
		status[it.ID] = it.Status
	}
	// A narrative that does not parse is listed as such, in its stream's
	// place, rather than failing the index; flai check names the fault.
	streams := make([]string, 0, len(narratives)+len(unreadable))
	row := map[string]string{}
	for _, n := range narratives {
		streams = append(streams, n.Stream)
		row[n.Stream] = fmt.Sprintf("| [%s](%s.md) | %s | %s | %s | %s |\n", n.Stream, n.Stream, n.Title, orDefault(status[n.Stream], "unknown"), n.Agent, n.Updated)
	}
	for _, id := range unreadable {
		streams = append(streams, id)
		row[id] = fmt.Sprintf("| [%s](%s.md) | unreadable, see flai check | %s | | |\n", id, id, orDefault(status[id], "unknown"))
	}
	sort.Slice(streams, func(i, j int) bool { return lessID(streams[i], streams[j]) })
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntitle: Active streams\nupdated: %s\n---\n\n# Active streams\n\n", now.UTC().Format(TimeFormat))
	b.WriteString("| Stream | Title | Status | Last agent | Updated |\n|--------|-------|--------|------------|---------|\n")
	for _, id := range streams {
		b.WriteString(row[id])
	}
	// An activity document that does not parse is listed as such rather than
	// failing the index, which every move rewrites; flai check names the fault.
	var rows []string
	for _, kind := range kinds {
		a, err := ReadActivity(r.ActivityPath(kind))
		switch {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			rows = append(rows, fmt.Sprintf("| [%s](%s.md) | unreadable, see flai check | | | |\n", kind, kind))
		default:
			rows = append(rows, fmt.Sprintf("| [%s](%s.md) | %d | %s USD | %d | %s |\n", a.Kind, a.Kind, a.TasksCompleted, formatCost(a.AccruedCost), a.AccruedSeconds, orDefault(a.LastRun, "none")))
		}
	}
	if len(rows) > 0 {
		b.WriteString("\n## Strategic agents\n\n| Agent | Activities | Cost | Seconds | Last run |\n|-------|------------|------|---------|----------|\n")
		for _, row := range rows {
			b.WriteString(row)
		}
	}
	if err := os.MkdirAll(r.AgentsDir(), 0o755); err != nil {
		return err
	}
	return atomicfile.WriteFile(filepath.Join(r.AgentsDir(), "index.md"), []byte(b.String()), 0o644)
}

// lastHeading returns the last markdown heading line in body, or "".
func lastHeading(body string) string {
	lines := strings.Split(body, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(lines[i], "#") {
			return strings.TrimSpace(lines[i])
		}
	}
	return ""
}
