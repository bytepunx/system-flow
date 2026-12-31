// Package issues manages design/issues: recurring friction recorded with
// a count and cost. See design/system/continuous-improvement.md and ADR-0014.
package issues

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-yaml"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/template"
	"github.com/bytepunx/system-flow/flai/internal/usage"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Folder is the fixed subfolder under layout.design.
const Folder = "issues"

// SummaryFile is the generated table of open issues.
const SummaryFile = "summary.md"

// Classes is the closed list.
var Classes = []string{"defect", "blocker", "efficiency", "impression"}

// Issue is one file.
type Issue struct {
	ID            string `yaml:"id" json:"id"`
	Title         string `yaml:"title" json:"title"`
	Class         string `yaml:"class" json:"class"`
	Status        string `yaml:"status" json:"status"`
	Count         int    `yaml:"count" json:"count"`
	Cost          string `yaml:"cost" json:"cost,omitempty"` // average per occurrence, Go duration
	FirstReported string `yaml:"first_reported" json:"first_reported"`
	LastReported  string `yaml:"last_reported" json:"last_reported"`
	Updated       string `yaml:"updated" json:"updated"`
	// Usage is what strategic agents spent on the issue: its Strategic
	// entries alone (S-0227).
	Usage *usage.Usage `yaml:"usage" json:"usage,omitempty"`

	// Unknown is the front matter this flai does not know, kept for writing
	// back (S-0181).
	Unknown []workitem.Field `yaml:"-" json:"-"`

	Path string `yaml:"-" json:"path"`
	Body string `yaml:"-" json:"-"`

	// written is the files the last Save wrote, absolute; Changed reports
	// them (S-0275).
	written []string
}

// Dir is <layout.design>/issues.
func Dir(r *workitem.Repo) string {
	return filepath.Join(r.Manifest.Dir(r.Root, "design"), Folder)
}

// SummaryPath is summary.md's path relative to the repository root,
// slash-separated, as git names it: the file WriteSummary writes.
func SummaryPath(r *workitem.Repo) string {
	return filepath.ToSlash(filepath.Join(r.Manifest.Layout["design"], Folder, SummaryFile))
}

var idPattern = regexp.MustCompile(`^I-\d{3,}$`)

// Parse decodes an issue document, keeping front-matter fields this flai
// does not know in Unknown (S-0181).
func Parse(doc string) (*Issue, error) {
	fm, body, err := workitem.SplitFrontMatter(doc)
	if err != nil {
		return nil, err
	}
	var is Issue
	if err := yaml.Unmarshal([]byte(fm), &is); err != nil {
		return nil, err
	}
	is.Unknown = workitem.UnknownFields(fm, is)
	is.Body = body
	return &is, nil
}

// Read loads one file.
func Read(path string) (*Issue, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	is, err := Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	is.Path = path
	return is, nil
}

// Validate checks the schema of one issue.
func (is *Issue) Validate() error {
	var errs []string
	if !idPattern.MatchString(is.ID) {
		errs = append(errs, fmt.Sprintf("id %q must look like I-0001", is.ID))
	}
	if is.Title == "" {
		errs = append(errs, "title is required")
	}
	if !contains(Classes, is.Class) {
		errs = append(errs, fmt.Sprintf("class %q must be one of %s", is.Class, strings.Join(Classes, ", ")))
	}
	if is.Status != "open" && is.Status != "closed" {
		errs = append(errs, fmt.Sprintf("status %q must be open or closed", is.Status))
	}
	if is.Count < 1 {
		errs = append(errs, "count must be at least 1")
	}
	if is.Cost != "" {
		if _, err := time.ParseDuration(is.Cost); err != nil {
			errs = append(errs, fmt.Sprintf("cost %q is not a duration like 20m", is.Cost))
		}
	}
	for name, v := range map[string]string{"first_reported": is.FirstReported, "last_reported": is.LastReported, "updated": is.Updated} {
		if _, err := time.Parse(workitem.TimeFormat, v); err != nil {
			errs = append(errs, fmt.Sprintf("%s %q is not a UTC timestamp", name, v))
		}
	}
	errs = append(errs, usageErrors(is.Usage)...)
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// Marshal renders the document with the same hand-written style as items.
func (is *Issue) Marshal() string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", is.ID)
	fmt.Fprintf(&b, "title: %s\n", workitem.Scalar(is.Title))
	fmt.Fprintf(&b, "class: %s\n", is.Class)
	fmt.Fprintf(&b, "status: %s\n", is.Status)
	fmt.Fprintf(&b, "count: %d\n", is.Count)
	if is.Cost != "" {
		fmt.Fprintf(&b, "cost: %s\n", is.Cost)
	}
	fmt.Fprintf(&b, "first_reported: %s\n", is.FirstReported)
	fmt.Fprintf(&b, "last_reported: %s\n", is.LastReported)
	fmt.Fprintf(&b, "updated: %s\n", is.Updated)
	b.WriteString(usageBlock(is.Usage))
	workitem.WriteFields(&b, is.Unknown)
	b.WriteString("---\n")
	b.WriteString(is.Body)
	return b.String()
}

// saveLinted writes the issue unless its markdown brings a finding of the
// project's lint that before, the file's text until now, does not have
// (S-1107, ADR-0425): it then returns the *mdlint.Error and writes nothing.
// Every write of text from outside to an issue there is saves through it; New
// lints the issue and the summary with it itself.
func (is *Issue) saveLinted(r *workitem.Repo, before string) error {
	if r == nil {
		return fmt.Errorf("no project given to lint %s in", is.ID)
	}
	if err := r.LintGuard(is.Path, before, is.Marshal()); err != nil {
		return err
	}
	return is.Save()
}

// Save writes the issue as it is, unlinted: for text already in the
// repository, as a rebase's merge, a fold, or a story's link writes it.
func (is *Issue) Save() error {
	is.written = nil
	if err := os.MkdirAll(filepath.Dir(is.Path), 0o755); err != nil {
		return err
	}
	if err := atomicfile.WriteFile(is.Path, []byte(is.Marshal()), 0o644); err != nil {
		return err
	}
	is.written = []string{is.Path}
	return nil
}

// Changed is the files the last write of is (by New, Bump, BumpWith, Close,
// or Save) wrote, relative to r's root and slash-separated: the issue's file,
// or none when is was only read or nothing was written, as when NewOrBump or
// RecordOnce finds the occurrence already recorded. summary.md is not among
// them: WriteSummary, which the callers run after, writes SummaryPath(r).
func (is *Issue) Changed(r *workitem.Repo) ([]string, error) {
	out := []string{}
	for _, p := range is.written {
		rel, err := filepath.Rel(r.Root, p)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("%s was written at %s, outside the checkout %s; record it in the checkout whose branch it is committed on", is.ID, p, r.Root)
		}
		out = append(out, filepath.ToSlash(rel))
	}
	return out, nil
}

// kept keeps every issue file parsed between calls, so that a long-running
// flai (serve, mcp) parses again only the issues that changed (S-0602).
var kept = workitem.NewKeptFiles(Read, (*Issue).clone)

// clone copies is and everything it refers to, so that a caller's change to
// it never reaches the kept parse.
func (is *Issue) clone() *Issue {
	c := *is
	c.Usage = is.Usage.Clone()
	c.Unknown = slices.Clone(is.Unknown)
	c.written = slices.Clone(is.written)
	return &c
}

// listed says whether a file of the issues folder is an issue: every
// markdown file but the summary and the README.
func listed(name string) bool {
	return strings.HasSuffix(name, ".md") && name != SummaryFile && name != "README.md"
}

// List loads every issue, sorted by ID. A missing folder is an empty list.
// Each file is parsed again only when it changed since the last call (S-0602).
func List(r *workitem.Repo) ([]*Issue, error) {
	files, err := kept.List(Dir(r), listed)
	if err != nil {
		return nil, err
	}
	var out []*Issue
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

// Get finds one issue by ID, given in any padding (I-12, I-012, I-0012).
func Get(r *workitem.Repo, id string) (*Issue, error) {
	canon := workitem.CanonicalID(id)
	for _, cand := range []string{id, canon, fmt.Sprintf("I-%03s", strings.TrimPrefix(canon, "I-"))} {
		matches, _ := filepath.Glob(filepath.Join(Dir(r), cand+"-*.md"))
		if len(matches) > 0 {
			return kept.Read(matches[0])
		}
	}
	return nil, fmt.Errorf("%s not found", id)
}

// NextID allocates the next issue ID, zero-padded to workitem.IDWidth: one
// past the highest in this checkout, on main, in any worktree, and on any
// story branch (I-0065). A nil run is execx.System.
func NextID(r *workitem.Repo, run execx.Runner) string {
	if run == nil {
		run = execx.System{}
	}
	var names []string
	matches, _ := filepath.Glob(filepath.Join(Dir(r), "I-*.md"))
	for _, m := range matches {
		names = append(names, filepath.Base(m))
	}
	if folder, err := filepath.Rel(r.Root, Dir(r)); err == nil {
		names = append(names, storygit.FolderNames(run, r, filepath.ToSlash(folder))...)
	}
	max := 0
	for _, name := range names {
		if m := fileIDPattern.FindStringSubmatch(name); m != nil {
			if n, _ := strconv.Atoi(m[1]); n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("I-%0*d", workitem.IDWidth, max+1)
}

// fileIDPattern is an issue file's name, capturing its number.
var fileIDPattern = regexp.MustCompile(`^I-(\d+)-.*\.md$`)

// NewOptions describe an issue to record. Story is the story the first
// instance belongs to, or empty for none. Impact, when given, is written as
// its Impact section. Report is the analysis report under design/analysis
// that found it, or empty for none: the instance names it and the
// Remediation section links it (S-0224). Project is the project the
// occurrence comes from when that is not the one the issue is in, or empty:
// the instance names it (S-0978). Runner reads the other worktrees and
// branches for the next number; nil is execx.System.
type NewOptions struct {
	Title, Class, Cost, Note, Story string
	Impact                          Impact
	Report                          string
	Project                         string
	Now                             time.Time
	Runner                          execx.Runner
}

// check refuses what New would refuse, before anything is written, and
// returns the story and the report, normalised, or empty for none.
func (opt NewOptions) check(r *workitem.Repo) (story, report string, err error) {
	if workitem.CleanTitle(opt.Title) == "" {
		return "", "", fmt.Errorf("a title is required")
	}
	if !contains(Classes, opt.Class) {
		return "", "", fmt.Errorf("--class must be one of %s", strings.Join(Classes, ", "))
	}
	if opt.Cost != "" {
		if _, err := time.ParseDuration(opt.Cost); err != nil {
			return "", "", fmt.Errorf("--cost must be a duration like 20m: %w", err)
		}
	}
	if story, err = storyID(opt.Story); err != nil {
		return "", "", err
	}
	if err := opt.Impact.Validate(); err != nil {
		return "", "", err
	}
	if report, err = reportPath(r, opt.Report); err != nil {
		return "", "", err
	}
	return story, report, nil
}

// New creates an issue file with count 1; the issue's Changed reports it.
// The title is written as workitem.CleanTitle gives it. Text the project's
// markdown lint rejects, in the issue's file or its title in summary.md, is
// refused with an *mdlint.Error (S-1107). Anything it refuses leaves nothing
// written.
func New(r *workitem.Repo, opt NewOptions) (*Issue, error) {
	opt.Title = workitem.CleanTitle(opt.Title)
	story, report, err := opt.check(r)
	if err != nil {
		return nil, err
	}
	now := opt.Now.UTC().Format(workitem.TimeFormat)
	id := NextID(r, opt.Runner)
	note := strings.TrimSpace(opt.Note)
	if note == "" {
		note = "First occurrence."
	}
	is := &Issue{ID: id, Title: opt.Title, Class: opt.Class, Status: "open", Count: 1, Cost: normalise(opt.Cost),
		FirstReported: now, LastReported: now, Updated: now,
		Path: filepath.Join(Dir(r), id+"-"+template.CutSlug(template.Slug(opt.Title), template.SlugMax)+".md"),
		Body: fmt.Sprintf("\n# %s %s\n\n## Description\n%s\n\n## Instances\n\n### %s\n%s%s%s%s\n\n## Remediation\n", id, opt.Title, opt.Title, now, storyLine(story), projectLine(opt.Project), reportLine(report), note)}
	if !opt.Impact.IsZero() {
		is.Body = setImpact(is.Body, opt.Impact)
	}
	if report != "" {
		linkReport(is, r.Root, report)
	}
	if err := is.Validate(); err != nil {
		return nil, err
	}
	if err := r.LintGuard(is.Path, "", is.Marshal()); err != nil {
		return nil, err
	}
	if err := lintSummaryWith(r, is, opt.Now); err != nil {
		return nil, err
	}
	if err := is.Save(); err != nil {
		return nil, err
	}
	return is, nil
}

// lintSummaryWith refuses a new issue whose title brings a finding of the
// project's lint to summary.md that its own file does not have (S-1107): the
// summary holds every open issue's title, and a rule such as MD049 wants one
// style of emphasis in a document. Only a new issue adds a title, so a bump
// or a close needs no such check.
func lintSummaryWith(r *workitem.Repo, is *Issue, now time.Time) error {
	list, err := List(r)
	if err != nil {
		return err
	}
	return r.LintGuard(filepath.Join(Dir(r), SummaryFile), Summary(list, now), Summary(append(slices.Clone(list), is), now))
}

// BumpOptions describe another occurrence of an issue. Story is the story it
// belongs to, or empty for none; Cost its wall-clock cost, or empty. Impact
// replaces the Impact lines it gives and keeps the others. Report is the
// analysis report under design/analysis that found it, or empty for none: the
// instance names it and the Remediation section links it, once (S-0224).
// Project is the project the occurrence comes from when that is not the one
// the issue is in, or empty: the instance names it (S-0978).
type BumpOptions struct {
	Story, Cost, Note string
	Impact            Impact
	Report            string
	Project           string
	Now               time.Time
}

// Bump records another occurrence: count, last_reported, averaged cost, and
// a new instance in the body naming the story it belongs to, if any. r is the
// project the issue is in. The issue's Changed reports the file it wrote.
func Bump(r *workitem.Repo, is *Issue, story, cost, note string, now time.Time) error {
	return BumpWith(r, is, BumpOptions{Story: story, Cost: cost, Note: note, Now: now})
}

// BumpWith records another occurrence as Bump does, and with it the impact
// and the report opt gives. r is the project the issue is in. Text the
// project's markdown lint rejects is refused with an *mdlint.Error, but not
// what the issue already held (S-1107). Anything it refuses leaves the issue
// as it was. The issue's Changed reports the file it wrote.
func BumpWith(r *workitem.Repo, is *Issue, opt BumpOptions) error {
	if is.Status != "open" {
		return fmt.Errorf("%s is closed; reopen it by editing status, or record a new issue", is.ID)
	}
	if r == nil {
		return fmt.Errorf("no project given to bump %s in", is.ID)
	}
	story, err := storyID(opt.Story)
	if err != nil {
		return err
	}
	var d time.Duration
	if opt.Cost != "" {
		if d, err = time.ParseDuration(opt.Cost); err != nil {
			return fmt.Errorf("--cost must be a duration like 20m: %w", err)
		}
	}
	if err := opt.Impact.Validate(); err != nil {
		return err
	}
	report, err := reportPath(r, opt.Report)
	if err != nil {
		return err
	}
	next := is.clone()
	ts := opt.Now.UTC().Format(workitem.TimeFormat)
	if opt.Cost != "" {
		if next.Cost == "" {
			next.Cost = normalise(opt.Cost)
		} else {
			old, _ := time.ParseDuration(next.Cost)
			avg := (old*time.Duration(next.Count) + d) / time.Duration(next.Count+1)
			next.Cost = normalise(avg.Round(time.Minute).String())
		}
	}
	next.Count++
	next.LastReported, next.Updated = ts, ts
	note := strings.TrimSpace(opt.Note)
	if note == "" {
		note = "Occurred again."
	}
	next.Body = insertInstance(next.Body, ts, story, projectLine(opt.Project)+reportLine(report)+note)
	if !opt.Impact.IsZero() {
		next.Body = setImpact(next.Body, opt.Impact)
	}
	if report != "" {
		linkReport(next, r.Root, report)
	}
	if err := next.saveLinted(r, is.Marshal()); err != nil {
		return err
	}
	*is = *next
	return nil
}

// Close marks the issue closed with a reason under Remediation. r is the
// project the issue is in. A reason the project's markdown lint rejects is
// refused with an *mdlint.Error, leaving the issue as it was (S-1107). The
// file stays where it is; the issue's Changed reports it.
func Close(r *workitem.Repo, is *Issue, reason string, now time.Time) error {
	if strings.TrimSpace(reason) == "" {
		return fmt.Errorf("--reason is required")
	}
	if is.Status == "closed" {
		return fmt.Errorf("%s is already closed", is.ID)
	}
	next := is.clone()
	ts := now.UTC().Format(workitem.TimeFormat)
	next.Status, next.Updated = "closed", ts
	next.Body = strings.TrimRight(next.Body, "\n") + fmt.Sprintf("\nClosed %s: %s\n", ts, strings.TrimSpace(reason))
	if err := next.saveLinted(r, is.Marshal()); err != nil {
		return err
	}
	*is = *next
	return nil
}

// insertInstance adds an occurrence at the end of the Instances section,
// before the section after it, Impact or Remediation, its story line first.
// Instances are headed by their timestamp, to the second. Two recorded in the
// same second share the heading, as narrative log entries do (I-0011): a
// second identical heading fails the duplicate-heading rule. The joined note
// names its story unless that instance already does.
func insertInstance(body, ts, story, note string) string {
	head, tail := strings.TrimRight(body, "\n"), ""
	if _, end, ok := section(body, "## Instances"); ok && end < len(body) {
		head, tail = strings.TrimRight(body[:end], "\n"), body[end:]
	} else if !ok {
		if idx := strings.Index(body, "\n## Remediation"); idx >= 0 {
			head, tail = strings.TrimRight(body[:idx], "\n"), body[idx+1:]
		}
	}
	entry := fmt.Sprintf("### %s\n%s%s\n\n", ts, storyLine(story), note)
	if last := strings.LastIndex(head, "\n### "); last >= 0 {
		heading, instance, _ := strings.Cut(head[last+1:], "\n")
		if strings.TrimSpace(heading) == "### "+ts {
			line := storyLine(story)
			if line != "" && contains(strings.Split(instance, "\n"), strings.TrimSuffix(line, "\n")) {
				line = ""
			}
			entry = line + note + "\n\n"
		}
	}
	return head + "\n\n" + entry + tail
}

// Summary renders summary.md: open issues, most expensive first.
func Summary(list []*Issue, now time.Time) string {
	type row struct {
		total time.Duration
		text  string
	}
	var rows []row
	for _, is := range list {
		if is.Status != "open" {
			continue
		}
		avg, total := "-", "-"
		var tot time.Duration
		if is.Cost != "" {
			d, _ := time.ParseDuration(is.Cost)
			tot = d * time.Duration(is.Count)
			avg, total = normalise(is.Cost), normalise(tot.String())
		}
		rows = append(rows, row{tot, fmt.Sprintf("| [%s](%s) | %s | %s | %d | %s | %s | %s |", is.ID, filepath.Base(is.Path), is.Class, tableCell(is.Title), is.Count, avg, total, is.LastReported)})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].total > rows[j].total })
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntitle: Open issues\nupdated: %s\nstatus: active\n---\n\n# Open issues\n\nMost expensive first. Total is count times average cost. Generated by `flai issue summary`.\n\n", now.UTC().Format(workitem.TimeFormat))
	b.WriteString("| ID | Class | Title | Count | Avg cost | Total cost | Last reported |\n|----|-------|-------|-------|----------|------------|---------------|\n")
	for _, r := range rows {
		b.WriteString(r.text + "\n")
	}
	return b.String()
}

// tableCell is text as a cell of a markdown table: each pipe the text does
// not escape already is escaped, since a pipe ends the cell even inside a code
// span (MD056, S-1107).
func tableCell(text string) string {
	var b strings.Builder
	escaped := false
	for _, c := range text {
		if c == '|' && !escaped {
			b.WriteByte('\\')
		}
		escaped = c == '\\' && !escaped
		b.WriteRune(c)
	}
	return b.String()
}

// WriteSummary regenerates summary.md, at SummaryPath(r).
func WriteSummary(r *workitem.Repo, now time.Time) ([]*Issue, error) {
	list, err := List(r)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(Dir(r), 0o755); err != nil {
		return nil, err
	}
	return list, atomicfile.WriteFile(filepath.Join(Dir(r), SummaryFile), []byte(Summary(list, now)), 0o644)
}

// SummaryTable returns the table part of the summary for embedding, or ""
// when there are no open issues.
func SummaryTable(list []*Issue) string {
	open := 0
	for _, is := range list {
		if is.Status == "open" {
			open++
		}
	}
	if open == 0 {
		return ""
	}
	s := Summary(list, time.Time{})
	i := strings.Index(s, "| ID |")
	if i < 0 {
		return ""
	}
	return s[i:]
}

// normalise trims zero components: 1h0m0s to 1h, 30m0s to 30m. Seconds that
// are not zero stay: 30s is 30s, not 3.
func normalise(d string) string {
	if strings.HasSuffix(d, "m0s") {
		d = strings.TrimSuffix(d, "0s")
	}
	if strings.HasSuffix(d, "h0m") {
		d = strings.TrimSuffix(d, "0m")
	}
	return d
}

func num(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "I-"))
	return n
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
