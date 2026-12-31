// Package release computes and applies semver releases on acceptance, per
// design/conventions/git.md: the component an item delivers to gets the
// delivery-type bump, other touched components a patch.
package release

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Bump levels.
const (
	Major = "major"
	Minor = "minor"
	Patch = "patch"
	// None is the level of an item that is accepted but cuts no release:
	// a research story (ADR-0025) or an experiment (ADR-0066).
	None = "none"
)

// Version is a parsed semver.
type Version struct{ Major, Minor, Patch int }

func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }

// MarshalJSON writes a Version as its plain "X.Y.Z" string, not the struct
// fields: flaiover reads From/To as strings (found in S-0087's T-0318 review,
// where the done column's Publish banner showed "[object Object]" for them).
func (v Version) MarshalJSON() ([]byte, error) { return json.Marshal(v.String()) }

// UnmarshalJSON reads a Version from its plain "X.Y.Z" string, the mirror of MarshalJSON.
func (v *Version) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, ok := ParseVersion(s)
	if !ok {
		return fmt.Errorf("%q is not a version", s)
	}
	*v = parsed
	return nil
}

// Bumped returns the next version for a level.
func (v Version) Bumped(level string) Version {
	switch level {
	case Major:
		return Version{v.Major + 1, 0, 0}
	case Minor:
		return Version{v.Major, v.Minor + 1, 0}
	default:
		return Version{v.Major, v.Minor, v.Patch + 1}
	}
}

var semverRe = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

// ParseVersion reads X.Y.Z with an optional v.
func ParseVersion(s string) (Version, bool) {
	m := semverRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return Version{}, false
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	c, _ := strconv.Atoi(m[3])
	return Version{a, b, c}, true
}

// Step is one component's release.
type Step struct {
	Component manifest.Project `json:"component"`
	Delivered bool             `json:"delivered"` // the item delivers to this component
	Level     string           `json:"level"`
	From      Version          `json:"from"`
	To        Version          `json:"to"`
	Tag       string           `json:"tag,omitempty"`     // code components: <name>/vX.Y.Z
	Version   string           `json:"version,omitempty"` // template kind: file to bump
	Files     []string         `json:"files"`             // touched files that mapped here
}

// Plan is the computed release for an item.
type Plan struct {
	Item      string   `json:"item"`
	Title     string   `json:"title"`
	Level     string   `json:"level"`
	Commits   []string `json:"commits"`
	Untouched []string `json:"untouched_files"` // touched files mapping to no component
	Steps     []Step   `json:"steps"`
	Skipped   string   `json:"skipped,omitempty"` // reason nothing releases
	// Unreleased names the components whose files the item's commits touched
	// although it cuts no release: code landing on main without a version.
	Unreleased []Unreleased `json:"unreleased,omitempty"`
}

// Unreleased is a component a no-release item touched.
type Unreleased struct {
	Component string   `json:"component"`
	Files     []string `json:"files"`
}

// LevelFor maps an item's type and nature to a bump level. A research story,
// an experiment, and an epic, whose stories carry their own bumps, are
// accepted without a release (None; ADR-0025, ADR-0066, ADR-0078).
func LevelFor(it *workitem.Item) (string, error) {
	if it.Type == workitem.Epic {
		return None, nil
	}
	switch it.Nature {
	case "feature":
		return Minor, nil
	case "remediation", "improvement":
		return Patch, nil
	case "research", "experiment":
		return None, nil
	}
	return "", fmt.Errorf("%s has nature %q, no release rule", it.ID, it.Nature)
}

// Commits returns the hashes of commits whose message names the item.
func Commits(r execx.Runner, root, id string) ([]string, error) {
	out, err := r.Run(root, "git", "log", "--format=%H", "--fixed-strings", "--grep=["+id+"]")
	if err != nil {
		return nil, err
	}
	var hashes []string
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		if l != "" {
			hashes = append(hashes, l)
		}
	}
	return hashes, nil
}

// TouchedFiles lists files changed by the commits.
func TouchedFiles(r execx.Runner, root string, commits []string) ([]string, error) {
	seen := map[string]bool{}
	var files []string
	for _, c := range commits {
		out, err := r.Run(root, "git", "diff-tree", "--no-commit-id", "--name-only", "-r", "--root", c)
		if err != nil {
			return nil, err
		}
		for _, f := range strings.Split(strings.TrimSpace(out), "\n") {
			if f != "" && !seen[f] {
				seen[f] = true
				files = append(files, f)
			}
		}
	}
	sort.Strings(files)
	return files, nil
}

// CurrentVersion finds a component's latest version: the highest
// <name>/vX.Y.Z tag for code components, template.yaml for the template.
func CurrentVersion(r execx.Runner, root string, p manifest.Project) (Version, error) {
	if p.Kind == "template" {
		return templateVersion(root, p)
	}
	out, err := r.Run(root, "git", "tag", "--list", p.Name+"/v*")
	if err != nil {
		return Version{}, err
	}
	return highestTag(strings.Split(strings.TrimSpace(out), "\n"), p.Name), nil
}

// LastRelease is a component's newest release, as this clone's git has it:
// for a code component its highest <name>/vX.Y.Z tag and the commit it tags,
// for the template its version and the commit that last changed its
// template.yaml (S-0643). By and At are the tag's tagger and date, or the
// commit's author and date for a lightweight tag or the template. Version is
// empty for a component with no release yet.
type LastRelease struct {
	Component string `json:"component"`
	Version   string `json:"version,omitempty"`
	Tag       string `json:"tag,omitempty"`
	File      string `json:"file,omitempty"`
	Commit    string `json:"commit,omitempty"`
	By        string `json:"by,omitempty"`
	At        string `json:"at,omitempty"`
}

// String names the release in one line, such as cli/v1.2.0 at 1a2b3c4d
// by Alex on 2026-11-09T16:57:57Z.
func (l LastRelease) String() string {
	if l.Version == "" {
		return l.Component + ": no release yet"
	}
	name := l.Tag
	if name == "" {
		name = l.Component + " " + l.Version
		if l.File != "" {
			name += " (" + l.File + ")"
		}
	}
	commit := l.Commit
	if len(commit) > 12 {
		commit = commit[:12]
	}
	s := name
	if commit != "" {
		s += " at " + commit
	}
	if l.By != "" {
		s += " by " + l.By
	}
	if l.At != "" {
		s += " on " + l.At
	}
	return s
}

// LastReleases is each component's newest release, in the manifest's order:
// what a publish that found nothing pending was covered by (S-0643).
func LastReleases(r execx.Runner, root string, m manifest.Manifest) ([]LastRelease, error) {
	out := make([]LastRelease, 0, len(m.Projects))
	for _, p := range m.Projects {
		l, err := lastRelease(r, root, p)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

// lastRelease is one component's LastRelease.
func lastRelease(r execx.Runner, root string, p manifest.Project) (LastRelease, error) {
	l := LastRelease{Component: p.Name}
	if p.Kind == "template" {
		v, err := templateVersion(root, p)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return l, nil
			}
			return l, err
		}
		file := filepath.ToSlash(filepath.Join(p.Path, "template.yaml"))
		l.Version, l.File = v.String(), file
		log, err := r.Run(root, "git", "log", "-1", "--format=%H%x00%an%x00%aI", "--", file)
		if err != nil {
			return l, fmt.Errorf("reading the commit that last set %s's version in %s: %w", p.Name, file, err)
		}
		if f := strings.Split(strings.TrimSpace(log), "\x00"); len(f) == 3 {
			l.Commit, l.By, l.At = f[0], f[1], utcStamp(f[2])
		}
		return l, nil
	}
	v, err := CurrentVersion(r, root, p)
	if err != nil {
		return l, fmt.Errorf("listing %s's release tags: %w", p.Name, err)
	}
	if v == (Version{}) {
		return l, nil
	}
	tag := p.Name + "/v" + v.String()
	ref, err := r.Run(root, "git", "for-each-ref", "--format=%(objectname)%00%(*objectname)%00%(taggername)%00%(taggerdate:iso-strict)%00%(authorname)%00%(authordate:iso-strict)", "refs/tags/"+tag)
	if err != nil {
		return l, fmt.Errorf("reading the release tag %s: %w", tag, err)
	}
	f := strings.Split(strings.TrimSpace(ref), "\x00")
	if len(f) != 6 {
		return l, nil // the highest version is not a tag of that exact name, such as cli/1.2.0
	}
	l.Version, l.Tag = v.String(), tag
	if f[1] != "" { // annotated: the tag object peels to the commit and has a tagger
		l.Commit, l.By, l.At = f[1], f[2], utcStamp(f[3])
	} else {
		l.Commit, l.By, l.At = f[0], f[4], utcStamp(f[5])
	}
	return l, nil
}

// utcStamp writes git's strict ISO 8601 date as RFC 3339 in UTC, and gives
// back what it cannot parse as it is.
func utcStamp(s string) string {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(s))
	if err != nil {
		return strings.TrimSpace(s)
	}
	return t.UTC().Format(time.RFC3339)
}

// templateVersion reads the version: line of a template's template.yaml.
func templateVersion(root string, p manifest.Project) (Version, error) {
	data, err := os.ReadFile(filepath.Join(root, p.Path, "template.yaml"))
	if err != nil {
		return Version{}, err
	}
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, "version:") {
			if v, ok := ParseVersion(strings.TrimSpace(strings.TrimPrefix(l, "version:"))); ok {
				return v, nil
			}
		}
	}
	return Version{}, fmt.Errorf("%s/template.yaml has no semver version", p.Path)
}

// highestTag is the highest version among the tags named <name>/vX.Y.Z.
func highestTag(tags []string, name string) Version {
	var best Version
	for _, t := range tags {
		if !strings.HasPrefix(t, name+"/v") {
			continue
		}
		if v, ok := ParseVersion(strings.TrimPrefix(t, name+"/")); ok && less(best, v) {
			best = v
		}
	}
	return best
}

func less(a, b Version) bool {
	if a.Major != b.Major {
		return a.Major < b.Major
	}
	if a.Minor != b.Minor {
		return a.Minor < b.Minor
	}
	return a.Patch < b.Patch
}

// Compute builds the plan for an accepted item. deliver names the
// component the item delivers to when tags do not say.
func Compute(r execx.Runner, root string, m manifest.Manifest, it *workitem.Item, parent *workitem.Item, deliver string) (*Plan, error) {
	level, err := LevelFor(it)
	if err != nil {
		return nil, err
	}
	commits, err := Commits(r, root, it.ID)
	if err != nil {
		return nil, err
	}
	files, err := TouchedFiles(r, root, commits)
	if err != nil {
		return nil, err
	}
	return computePlan(m, it, parent, deliver, level, commits, files, func(p manifest.Project) (Version, error) { return CurrentVersion(r, root, p) })
}

// noReleaseReason says why a research story or an experiment plans no
// release.
func noReleaseReason(it *workitem.Item) string {
	if it.Type == workitem.Epic {
		return fmt.Sprintf("%s is an epic: its stories carry their own bumps, and an epic cuts no release of its own (ADR-0078)", it.ID)
	}
	if it.Nature == "experiment" {
		return fmt.Sprintf("%s is an experiment: its results land on main, and an experiment cuts no release whatever it touched (ADR-0066)", it.ID)
	}
	return fmt.Sprintf("%s is research: its findings land on main and are pushed, and research cuts no release whatever it touched (ADR-0025)", it.ID)
}

// computePlan is Compute once the item's commits, the files they touched, and a way
// to find a component's current version are known.
func computePlan(m manifest.Manifest, it, parent *workitem.Item, deliver, level string, commits, files []string, current func(manifest.Project) (Version, error)) (*Plan, error) {
	plan := &Plan{Item: it.ID, Title: it.Title, Level: level, Commits: commits}
	touched := map[string][]string{}
	for _, f := range files {
		matched := false
		for _, p := range m.Projects {
			if f == p.Path || strings.HasPrefix(f, p.Path+"/") {
				touched[p.Name] = append(touched[p.Name], f)
				matched = true
				break
			}
		}
		if !matched {
			plan.Untouched = append(plan.Untouched, f)
		}
	}
	if level == None {
		plan.Skipped = noReleaseReason(it)
		for _, p := range m.Projects {
			if files, was := touched[p.Name]; was {
				plan.Unreleased = append(plan.Unreleased, Unreleased{Component: p.Name, Files: files})
			}
		}
		return plan, nil
	}
	delivered := deliverTarget(m, it, parent, deliver, touched)
	if len(touched) == 0 && delivered == "" {
		plan.Skipped = "no component touched by the item's commits; design, docs, and wip changes release nothing"
		return plan, nil
	}
	if delivered == "" {
		names := make([]string, 0, len(touched))
		for n := range touched {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("%s touches %s but no tag says which it delivers to; add a tag matching a project or pass --deliver", it.ID, strings.Join(names, ", "))
	}
	for _, p := range m.Projects {
		files, was := touched[p.Name]
		isDelivered := p.Name == delivered
		if !was && !isDelivered {
			continue
		}
		cur, err := current(p)
		if err != nil {
			return nil, err
		}
		lvl := Patch
		if isDelivered {
			lvl = level
		}
		st := Step{Component: p, Delivered: isDelivered, Level: lvl, From: cur, To: cur.Bumped(lvl), Files: files}
		if p.Kind == "template" {
			st.Version = filepath.ToSlash(filepath.Join(p.Path, "template.yaml"))
		} else {
			st.Tag = p.Name + "/v" + st.To.String()
		}
		plan.Steps = append(plan.Steps, st)
	}
	sort.SliceStable(plan.Steps, func(i, j int) bool { return plan.Steps[i].Delivered && !plan.Steps[j].Delivered })
	return plan, nil
}

// deliverTarget picks the component the item delivers to. --deliver is the
// operator's explicit word and wins. Otherwise a tag decides, the item's own
// before its parent's, and only among components the item's commits touched:
// a tag naming a component no commit touched never delivers, so that
// component gets no release at all (I-0016: a story of pure CLI work tagged
// [dashboard, cli] gave the dashboard a minor release with no files in it).
// When the tags name several touched components, the one with the most
// touched files wins, the earlier tag breaking a tie. With no tag deciding,
// the only touched component delivers.
func deliverTarget(m manifest.Manifest, it, parent *workitem.Item, deliver string, touched map[string][]string) string {
	if deliver != "" {
		return deliver
	}
	match := func(tags []string) string {
		best, files := "", 0
		for _, t := range tags {
			for _, p := range m.Projects {
				named := t == p.Name
				for _, alias := range p.Tags {
					named = named || t == alias
				}
				if n := len(touched[p.Name]); named && n > files {
					best, files = p.Name, n
				}
			}
		}
		return best
	}
	if n := match(it.Tags); n != "" {
		return n
	}
	if parent != nil {
		if n := match(parent.Tags); n != "" {
			return n
		}
	}
	if len(touched) == 1 {
		for n := range touched {
			return n
		}
	}
	return ""
}

// Apply performs the plan: template version and changelog bumps (files
// only; the caller commits), then annotated tags on HEAD.
func Apply(r execx.Runner, root string, plan *Plan, now time.Time) error {
	for _, st := range plan.Steps {
		if st.Version != "" {
			if err := bumpTemplate(root, st, plan, now); err != nil {
				return err
			}
		}
	}
	return nil
}

// Tag creates the annotated tags for the plan on HEAD.
func Tag(r execx.Runner, root string, plan *Plan) ([]string, error) {
	var tags []string
	for _, st := range plan.Steps {
		if st.Tag == "" {
			continue
		}
		msg := fmt.Sprintf("%s v%s: %s %s (%s %s)", st.Component.Name, st.To, plan.Item, plan.Title, st.Level, map[bool]string{true: "delivered", false: "incidental"}[st.Delivered])
		if _, err := r.Run(root, "git", "tag", "-a", st.Tag, "-m", msg); err != nil {
			return tags, err
		}
		tags = append(tags, st.Tag)
	}
	return tags, nil
}

func bumpTemplate(root string, st Step, plan *Plan, now time.Time) error {
	bullet := fmt.Sprintf("- %s %s (%s).\n", plan.Item, plan.Title, st.Level)
	return bumpVersionAndChangelog(root, st.Version, st.Component.Path, st.To, now, bullet)
}

// unreleasedHeading heads the one changelog section stories write their lines
// under; a release names it (S-0550).
const unreleasedHeading = "## Unreleased"

// cutUnreleased takes a changelog's "## Unreleased" section out of s, its
// heading and its body up to the next "## " heading, and returns what is
// left and the body, without the blank lines around it. ok is false, and s
// is returned as it is, when s has no such section.
func cutUnreleased(s string) (rest, body string, ok bool) {
	lines := strings.SplitAfter(s, "\n")
	start, end := unreleasedSection(lines)
	if start < 0 {
		return s, "", false
	}
	body = strings.TrimLeft(strings.TrimRight(strings.Join(lines[start+1:end], ""), " \t\r\n"), "\n")
	if body != "" {
		body += "\n"
	}
	return strings.Join(lines[:start], "") + strings.Join(lines[end:], ""), body, true
}

// firstSection is the offset of the first "## " heading line in s, -1 when
// it has none.
func firstSection(s string) int {
	if strings.HasPrefix(s, "## ") {
		return 0
	}
	if i := strings.Index(s, "\n## "); i >= 0 {
		return i + 1
	}
	return -1
}

// bumpVersionAndChangelog writes the version file's version: line and adds
// one changelog entry above the previous one, its body the given bullets.
// A changelog with a "## Unreleased" section has that section named the
// version: the bullets go above the lines stories wrote under it, and a new
// empty "## Unreleased" goes above the version's heading (S-0550).
func bumpVersionAndChangelog(root, versionFile, componentPath string, to Version, now time.Time, bullets string) error {
	path := filepath.Join(root, versionFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "version:") {
			lines[i] = "version: " + to.String()
		}
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return err
	}
	cl := filepath.Join(root, componentPath, "CHANGELOG.md")
	entry := fmt.Sprintf("## %s - %s\n\n%s", to, now.UTC().Format("2006-01-02"), bullets)
	existing, err := os.ReadFile(cl)
	if err != nil {
		return os.WriteFile(cl, []byte("# Changelog\n\n"+entry), 0o644)
	}
	s, unreleased, hasUnreleased := cutUnreleased(string(existing))
	if hasUnreleased {
		bullets += unreleased
		entry += unreleased
	}
	if i := strings.Index(s, "\n## "+to.String()+" - "); i >= 0 {
		// A section for this version is already there, written by hand before the
		// release was cut: the bullets go under its heading, not under a second
		// one, which the markdown lint refuses (I-0107).
		body := i + 1 + strings.Index(s[i+1:], "\n") + 1
		s = s[:body] + "\n" + bullets + strings.TrimLeft(s[body:], "\n")
	} else if i := firstSection(s); i >= 0 {
		s = s[:i] + entry + "\n" + s[i:]
	} else {
		s = strings.TrimRight(s, "\n") + "\n\n" + entry
	}
	if hasUnreleased {
		i := firstSection(s)
		s = s[:i] + unreleasedHeading + "\n\n" + s[i:]
	}
	return os.WriteFile(cl, []byte(s), 0o644)
}

// ApplyPending performs a batch plan: the version file and one changelog
// entry naming every item it bundles (files only; the caller commits).
func ApplyPending(plan *PendingPlan, root string, now time.Time) error {
	if plan.Version == "" {
		return nil
	}
	var bullets strings.Builder
	for _, it := range plan.Items {
		fmt.Fprintf(&bullets, "- %s %s (%s).\n", it.ID, it.Title, it.Level)
	}
	return bumpVersionAndChangelog(root, plan.Version, plan.Component.Path, plan.To, now, bullets.String())
}

// TagPending creates the plan's tag on HEAD, unless it already exists: a
// prior run of flai release --pending may have created it and failed before
// pushing, and running it again must not fail on an existing tag (S-0087).
// "" is returned for a template plan (Tag() never tags one) or one already
// tagged.
func TagPending(r execx.Runner, root string, plan *PendingPlan) (string, error) {
	if plan.Tag == "" {
		return "", nil
	}
	if out, err := r.Run(root, "git", "tag", "--list", plan.Tag); err == nil && strings.TrimSpace(out) != "" {
		return "", nil
	}
	items := make([]string, len(plan.Items))
	for i, it := range plan.Items {
		items[i] = it.ID
	}
	msg := fmt.Sprintf("%s v%s: %s (%s)", plan.Component.Name, plan.To, strings.Join(items, ", "), plan.Level)
	if _, err := r.Run(root, "git", "tag", "-a", plan.Tag, "-m", msg); err != nil {
		return "", err
	}
	return plan.Tag, nil
}

// PendingItem is one accepted item counted toward a PendingPlan.
type PendingItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Level string `json:"level"`
}

// PendingPlan is one component's batch: everything accepted and unreleased
// for it since its last tag, at the highest delivery level among it
// (S-0087). Publishing merges several stories' releases into one, rather
// than each cutting its own: a feature and two remediations against the
// same component since its last tag produce one minor release, not three.
type PendingPlan struct {
	Component manifest.Project `json:"component"`
	Level     string           `json:"level"`
	From      Version          `json:"from"`
	To        Version          `json:"to"`
	Tag       string           `json:"tag,omitempty"`
	Version   string           `json:"version,omitempty"`
	Items     []PendingItem    `json:"items"`
	Files     []string         `json:"files"`
}

var rank = map[string]int{None: 0, Patch: 1, Minor: 2, Major: 3}

// higher is the more urgent of two bump levels; "" counts as None.
func higher(a, b string) string {
	if rank[b] > rank[a] {
		return b
	}
	return a
}

var acceptedSubject = regexp.MustCompile(`^chore: \[([EST]-\d+)\] accept and archive`)

// Unplanned is an item accepted since a component's last publish whose own
// plan could not be computed (I-0024): removed, with no release rule, or
// touching two components with no tag saying which it delivers to. It is in
// no PendingPlan, and its work misses its bump if published as it is.
type Unplanned struct {
	ID     string `json:"id"`
	Title  string `json:"title,omitempty"`
	Reason string `json:"reason"`
}

// Batch is everything Pending finds: the plans, and the accepted items it
// could not plan.
type Batch struct {
	Plans     []*PendingPlan `json:"plans"`
	Unplanned []Unplanned    `json:"unplanned,omitempty"`
}

// IDs is every story and epic ID in the batch, planned or not: an item that
// could not be planned is unpublished too, and stays in view until it is put
// right (I-0024).
func (b *Batch) IDs() map[string]bool {
	ids := map[string]bool{}
	for _, p := range b.Plans {
		for _, it := range p.Items {
			ids[it.ID] = true
		}
	}
	for _, u := range b.Unplanned {
		ids[u.ID] = true
	}
	return ids
}

// Pending computes the batch's plans: one PendingPlan per component with
// something accepted and unreleased for it, from every item a "chore: [ID]
// accept and archive" commit names since that component's last publish
// (S-0087). An item that cannot be planned is left out; PendingBatch names
// it.
func Pending(r execx.Runner, root string, m manifest.Manifest, repo *workitem.Repo) ([]*PendingPlan, error) {
	b, err := PendingBatch(r, root, m, repo)
	if err != nil {
		return nil, err
	}
	return b.Plans, nil
}

// PendingBatch is Pending with the items it could not plan, each once. An
// item is looked up once and its Compute()-equivalent reused for every
// component it touches or delivers to. What it needs of git comes from the
// repository's kept history (S-0157): one git process while HEAD and the
// tags are unchanged. It holds root's own lock, never another root's, so
// one project's git processes never hold another project's call (S-0604).
//
// It always asks git whether HEAD or a tag moved, whatever watches root: a
// publish tags and pushes from what it answers. PendingBatchWatched may take
// a watcher's word instead.
func PendingBatch(r execx.Runner, root string, m manifest.Manifest, repo *workitem.Repo) (*Batch, error) {
	return pendingBatch(r, root, m, repo, false)
}

// PendingBatchWatched is PendingBatch for a read that only shows what is
// pending, such as the board's or a publish preview's: while a watcher of
// root's refs (Watch) has seen no move since the history was read, it starts
// no git process at all (S-0604). A move is seen up to the watcher's
// debounce late, about two of its ticks, so a publish never takes this word.
func PendingBatchWatched(r execx.Runner, root string, m manifest.Manifest, repo *workitem.Repo) (*Batch, error) {
	return pendingBatch(r, root, m, repo, true)
}

// pendingBatch is PendingBatch, taking a watcher's word for root's refs when
// watched.
func pendingBatch(r execx.Runner, root string, m manifest.Manifest, repo *workitem.Repo, watched bool) (*Batch, error) {
	batch := &Batch{}
	if len(m.Projects) == 0 {
		return batch, nil // no component, nothing to release, and no git asked
	}
	e := keptFor(root)
	e.Lock()
	defer e.Unlock()
	h, err := readHistory(r, e, root, watched)
	if err != nil {
		return nil, err
	}
	type since struct {
		cur Version
		ids []string
	}
	ranges := make([]since, len(m.Projects))
	var commits []string
	for i, proj := range m.Projects {
		cur, err := h.currentVersion(root, proj)
		if err != nil {
			return nil, err
		}
		boundary, err := h.boundary(r, root, proj, cur)
		if err != nil {
			return nil, err
		}
		ids, err := h.accepted(r, root, boundary)
		if err != nil {
			return nil, err
		}
		ranges[i] = since{cur, ids}
		for _, id := range ids {
			commits = append(commits, h.itemCommits(id)...)
		}
	}
	if err := h.list(r, root, commits); err != nil {
		return nil, err
	}

	plans := map[string]*Plan{} // item ID -> its own plan, computed once
	unplanned := map[string]bool{}
	itemPlan := func(id string) (*Plan, error) {
		if p, ok := plans[id]; ok {
			return p, nil
		}
		title := ""
		fail := func(err error) (*Plan, error) {
			if !unplanned[id] {
				unplanned[id] = true
				batch.Unplanned = append(batch.Unplanned, Unplanned{ID: id, Title: title, Reason: err.Error()})
			}
			return nil, err
		}
		it, err := repo.Get(id)
		if err != nil {
			return fail(err)
		}
		title = it.Title
		var parent *workitem.Item
		if it.Parent != "" {
			parent, _ = repo.Get(it.Parent)
		}
		level, err := LevelFor(it)
		if err != nil {
			return fail(err)
		}
		commits := h.itemCommits(id)
		p, err := computePlan(m, it, parent, "", level, commits, h.files(commits), func(p manifest.Project) (Version, error) { return h.currentVersion(root, p) })
		if err != nil {
			return fail(err)
		}
		plans[id] = p
		return p, nil
	}

	for i, proj := range m.Projects {
		cur, ids := ranges[i].cur, ranges[i].ids
		pp := &PendingPlan{Component: proj, From: cur}
		seenFile := map[string]bool{}
		for _, id := range ids {
			ip, err := itemPlan(id)
			if err != nil {
				continue // not fatal to the batch: named in Unplanned
			}
			for _, st := range ip.Steps {
				if st.Component.Name != proj.Name {
					continue
				}
				pp.Level = higher(pp.Level, st.Level)
				pp.Items = append(pp.Items, PendingItem{ID: id, Title: ip.Title, Level: st.Level})
				for _, f := range st.Files {
					if !seenFile[f] {
						seenFile[f] = true
						pp.Files = append(pp.Files, f)
					}
				}
			}
		}
		if len(pp.Items) == 0 || pp.Level == "" || pp.Level == None {
			continue
		}
		sort.Strings(pp.Files)
		pp.To = cur.Bumped(pp.Level)
		if proj.Kind == "template" {
			pp.Version = filepath.ToSlash(filepath.Join(proj.Path, "template.yaml"))
		} else {
			pp.Tag = proj.Name + "/v" + pp.To.String()
		}
		batch.Plans = append(batch.Plans, pp)
	}
	return batch, nil
}

// PendingIDs is every story and epic ID Pending finds still unpublished, for
// a caller that only needs to know which items those are — the board,
// keeping a done, archived item visible until it is published (S-0087) —
// not the full per-component plan. A history that cannot be read (no git,
// for instance) is nothing pending rather than an error the caller must
// handle: whether to show it is a lesser concern than whether to show the
// board at all. It only shows, so it takes a watcher's word for root's refs,
// as PendingBatchWatched does.
func PendingIDs(r execx.Runner, root string, m manifest.Manifest, repo *workitem.Repo) map[string]bool {
	b, err := PendingBatchWatched(r, root, m, repo)
	if err != nil {
		return nil
	}
	return b.IDs()
}

// FieldsFile lists, under a component's path, the front-matter fields that
// component's flai reads. Only flai has one (S-0181).
const FieldsFile = "internal/workitem/front-matter-fields.txt"

// Raise is what RaiseMinimum did to flai.minimum, for the caller to report.
type Raise struct {
	// To is the minimum written, "" when the manifest's was left as it was.
	To string `json:"to,omitempty"`
	// Waits is the newest release whose front-matter fields changed that
	// this publish could not write as the minimum; a publish from a flai at
	// or above it does. "" when none waits.
	Waits string `json:"waits,omitempty"`
	// NotRelease says the running flai is not a release build, so it cannot
	// say which releases can be installed and raises nothing.
	NotRelease bool `json:"not_release,omitempty"`
}

// RaiseMinimum raises the manifest's flai.minimum to the newest flai release
// that changed the plan component's FieldsFile and that can already be
// installed: no newer than running, the flai doing the publish (I-0107). A
// release changed it when its fields file differs from the previous
// release's; the release being published counts, compared at HEAD, but only
// once running is at or above it, so its binaries exist before a manifest
// asks for them. A first release, and a fields file the previous release
// lacked, raise nothing: no older flai was released knowing a different
// list. A running flai that is not a release raises nothing, and the
// minimum never falls. The caller commits.
func RaiseMinimum(r execx.Runner, root string, plan *PendingPlan, running string) (Raise, error) {
	if plan.Tag == "" || plan.From == (Version{}) {
		return Raise{}, nil
	}
	fields := filepath.ToSlash(filepath.Join(plan.Component.Path, FieldsFile))
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(fields)))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Raise{}, nil
	case err != nil:
		return Raise{}, fmt.Errorf("read %s to decide whether flai.minimum rises: %w", fields, err)
	}
	path := filepath.Join(root, manifest.File)
	m, err := manifest.Load(path)
	if err != nil {
		return Raise{}, fmt.Errorf("read flai.minimum to decide whether it rises: %w", err)
	}
	floor, _ := ParseVersion(m.Flai.Minimum)
	changed, err := fieldsChanged(r, root, plan, fields)
	if err != nil {
		return Raise{}, err
	}
	release := buildinfo.Bare(running)
	run, _ := ParseVersion(running)
	var target, waits Version // changed is oldest first: each ends as the newest of its kind
	for _, v := range changed {
		if !less(floor, v) {
			continue
		}
		if release && !less(run, v) {
			target = v
		} else {
			waits = v
		}
	}
	out := Raise{NotRelease: !release}
	if waits != (Version{}) {
		out.Waits = waits.String()
	}
	if target == (Version{}) {
		return out, nil
	}
	out.To = target.String()
	if err := manifest.SetMinimum(path, out.To); err != nil {
		return Raise{}, fmt.Errorf("write flai.minimum %s into %s: %w", out.To, path, err)
	}
	return out, nil
}

// fieldsChanged lists, oldest first, the releases of the plan's component
// whose fields file differs from the previous release's, the previous one
// having had it, with the plan's own release when HEAD's differs from its
// last tag's. One git process reads every release's file.
func fieldsChanged(r execx.Runner, root string, plan *PendingPlan, fields string) ([]Version, error) {
	prefix := strings.TrimSuffix(plan.Tag, plan.To.String())
	out, err := r.Run(root, "git", "tag", "--list", prefix+"*")
	if err != nil {
		return nil, fmt.Errorf("list the %s tags to find the releases whose %s changed: %w", prefix+"*", fields, err)
	}
	var tags []Version
	for _, t := range strings.Split(strings.TrimSpace(out), "\n") {
		if v, ok := ParseVersion(strings.TrimPrefix(t, prefix)); ok && strings.HasPrefix(t, prefix) && !less(plan.From, v) {
			tags = append(tags, v)
		}
	}
	sort.Slice(tags, func(i, j int) bool { return less(tags[i], tags[j]) })
	if len(tags) == 0 || tags[len(tags)-1] != plan.From {
		return nil, actions.WithActions(fmt.Errorf("decide whether flai.minimum rises: the last release, tag %s%s, is not in this clone; fetch the tags with the button %s (git fetch --tags in a shell) and publish again", prefix, plan.From, actions.TakeRemoteLabel), actions.TakeRemote(), actions.Publish())
	}
	revs := make([]string, 0, len(tags)+1)
	for _, v := range tags {
		revs = append(revs, prefix+v.String()+":"+fields)
	}
	revs = append(revs, "HEAD:"+fields)
	out, err = r.RunInput(root, "git", strings.Join(revs, "\n")+"\n", "cat-file", "--batch-check")
	if err != nil {
		return nil, fmt.Errorf("read %s at each %s tag to find the releases that changed it: %w", fields, prefix+"*", err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != len(revs) {
		return nil, fmt.Errorf("read %s at each %s tag: git cat-file answered %d lines for %d objects:\n%s", fields, prefix+"*", len(lines), len(revs), out)
	}
	blobs := make([]string, len(lines))
	for i, l := range lines {
		f := strings.Fields(l)
		switch {
		case len(f) == 3 && f[1] == "blob":
			blobs[i] = f[0]
		case l == revs[i]+" missing": // the release had no fields file
		default:
			return nil, fmt.Errorf("read %s: git cat-file answered %q for %s", fields, l, revs[i])
		}
	}
	var changed []Version
	for i := 1; i < len(blobs); i++ {
		if blobs[i-1] == "" || blobs[i] == "" || blobs[i] == blobs[i-1] {
			continue
		}
		if i < len(tags) {
			changed = append(changed, tags[i])
		} else {
			changed = append(changed, plan.To)
		}
	}
	return changed, nil
}
