// Package upgrade brings a project to a newer template version without
// overwriting project edits (ADR-0015).
package upgrade

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/formulas"
	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/template"
	"github.com/bytepunx/system-flow/flai/internal/topics"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Classes of change for one path.
const (
	Add      = "add"      // template has it, project does not
	Merge    = "merge"    // both carry the baseline marker: template above, project below
	Replace  = "replace"  // project file unchanged since applied (hash matches the lock)
	Same     = "same"     // identical already, or the project's own workflow file while the template's baseline is unchanged
	Conflict = "conflict" // project changed it and it is not a marker file
	Keep     = "keep"     // the project's own workflow file, never written, when the template's baseline changed since the lock (ADR-0307 §4)
	Remove   = "remove"   // a retired file the project has not changed since the lock recorded it: deleted (ADR-0316 §5)
	Retain   = "retain"   // a retired file the project changed, or the lock has no hash for: left, and Why says why (ADR-0316 §5)
)

// Change is the plan for one path.
type Change struct {
	Path    string      `json:"path"`
	Class   string      `json:"class"`
	content []byte      // new content to write (merged for Merge)
	mode    fs.FileMode // from the template
	NewHash string      `json:"new_hash"`
	Why     string      `json:"why,omitempty"` // why a retired file is retained
	topics  []string    // the template's topics on a marker file, for the lock
	Note    string      `json:"note,omitempty"` // what upgrade says of the workflow file it adds with the tests' queue and when written in (ADR-0323 §4, ADR-0359 §5)

	// gained is, on a Keep, each state the template's board has that the
	// project's lacks (ADR-0394 choice 10).
	gained []workflow.State
}

// Plan is the whole upgrade.
type Plan struct {
	From    string   `json:"from_version"`
	To      string   `json:"to_version"`
	Changes []Change `json:"changes"`
	NoLock  bool     `json:"no_lock"` // project had no lock; every difference is a conflict
}

// Count returns how many changes have the class.
func (p *Plan) Count(class string) int {
	n := 0
	for _, c := range p.Changes {
		if c.Class == class {
			n++
		}
	}
	return n
}

// Conflicts lists the conflict paths.
func (p *Plan) Conflicts() []string { return p.Paths(Conflict) }

// Paths lists the paths of the changes that have the class.
func (p *Plan) Paths(class string) []string {
	var out []string
	for _, c := range p.Changes {
		if c.Class == class {
			out = append(out, c.Path)
		}
	}
	return out
}

// Compute renders the template in memory and classifies every path, and
// each retired path the project holds that the template no longer renders.
func Compute(root string, m template.Manifest, src template.Source, opt template.Options, lk *lock.Lock, fromVersion string) (*Plan, error) {
	plan := &Plan{From: fromVersion, To: m.Version, NoLock: lk == nil}
	var rendered []Change
	opt.Collect = func(rel string, content []byte, mode fs.FileMode) {
		if owned(rel) {
			return
		}
		rendered = append(rendered, Change{Path: rel, content: content, mode: mode, NewHash: lock.Hash(content), topics: Topics(content)})
	}
	if _, err := template.Render(m, src.Dir, root, opt); err != nil {
		return nil, err
	}
	keptPath := kept(m, opt)
	shipped := map[string]bool{}
	for _, c := range rendered {
		shipped[c.Path] = true
		existing, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(c.Path)))
		switch {
		case os.IsNotExist(err):
			c.Class = Add
			// NewHash stays the template's, so the next upgrade compares the
			// template's baseline with it, not the file written (ADR-0307 §4).
			if c.Path == keptPath {
				if c.content, c.Note, err = migrated(root, c.Path, c.content); err != nil {
					return nil, err
				}
			}
		case err != nil:
			return nil, err
		case c.Path == keptPath:
			c.Class = Same
			if was := recordedHash(lk, c.Path); was != "" && was != c.NewHash && !bytes.Equal(existing, c.content) {
				c.Class = Keep
				c.gained = gained(c.Path, c.content, existing)
			}
		case bytes.Equal(existing, c.content):
			c.Class = Same
		case hasMarker(existing) && hasMarker(c.content):
			c.Class = Merge
			c.content = merge(c.content, existing, recorded(lk, c.Path))
			if bytes.Equal(existing, c.content) {
				c.Class = Same
			}
		case lk != nil && lk.Files[c.Path] != "" && lk.Files[c.Path] == lock.Hash(existing):
			c.Class = Replace
		default:
			c.Class = Conflict
		}
		plan.Changes = append(plan.Changes, c)
	}
	for _, rel := range retired(m, opt) {
		if shipped[rel] {
			continue
		}
		c, held, err := retire(root, rel, lk)
		if err != nil {
			return nil, err
		}
		if held {
			plan.Changes = append(plan.Changes, c)
		}
	}
	sort.Slice(plan.Changes, func(i, j int) bool { return plan.Changes[i].Path < plan.Changes[j].Path })
	return plan, nil
}

// kept is the one rendered path upgrade adds when the project lacks it and
// never writes once the project has it, whatever its content and the lock:
// the board's workflow file under the design folder the layout chooses
// (ADR-0307 §4). Once the project has it, it is Same while the template's
// baseline is the one the lock recorded, the lock has none, or the project
// already holds the template's; otherwise Keep, so upgrade says the
// template's baseline changed, and the new lock records the new hash, so it
// says so once per change.
func kept(m template.Manifest, opt template.Options) string {
	return workflow.Rel(designDir(m, opt))
}

// gained is each state of the template's workflow file, at rel, that the
// project's lacks, in the template's board order: one whose name and
// aliases the project's board names neither as a state nor as an alias.
// It is nil when either file does not parse, so the notice keeps to the
// baseline having changed (ADR-0394 choice 10).
func gained(rel string, tpl, own []byte) []workflow.State {
	tw, prob := workflow.Parse(rel, string(tpl))
	if prob != nil {
		return nil
	}
	pw, prob := workflow.Parse(rel, string(own))
	if prob != nil {
		return nil
	}
	has := func(name string) bool { _, ok := pw.State(name); return ok }
	var out []workflow.State
	for _, s := range tw.States {
		if !has(s.Name) && !slices.ContainsFunc(s.Aliases, has) {
			out = append(out, s)
		}
	}
	return out
}

// statesGained says which states the template's board gained that the
// project's lacks, each with its kind and whether it has a WIP limit, and
// that the operator carries them over in a story; empty for none.
func statesGained(states []workflow.State) string {
	if len(states) == 0 {
		return ""
	}
	named := make([]string, len(states))
	for i, s := range states {
		article := "a"
		if strings.ContainsRune("aeiou", rune(s.Kind[0])) {
			article = "an"
		}
		limit := ""
		if s.Limit {
			limit = " with a WIP limit"
		}
		named[i] = fmt.Sprintf("%s (%s %s state%s)", s.Name, article, s.Kind, limit)
	}
	list, noun, them := named[0], "state", "it"
	if n := len(named); n > 1 {
		list, noun, them = strings.Join(named[:n-1], ", ")+" and "+named[n-1], "states", "them"
	}
	return fmt.Sprintf("the template's board gained the %s %s, which the project's board lacks: carry %s over in a story", noun, list, them)
}

// designDir is the project's design folder: the layout the options give,
// else the template's, else design.
func designDir(m template.Manifest, opt template.Options) string {
	design := m.Layout["design"]
	if v := opt.Layout["design"]; v != "" {
		design = v
	}
	if design == "" {
		design = "design"
	}
	return design
}

// retiredDesign lists the files, relative to the design folder, that the
// template once shipped and ships no longer. A file goes here when the
// template stops shipping it, so that flai upgrade removes a project's copy
// the project has not changed and reports one it has (ADR-0316 §5).
var retiredDesign = []string{
	path.Join(formulas.Folder, "publish.md"), // ADR-0316 §5: publishing is a release_publish call, not a formula
}

// retired is each retired path under the design folder the layout chooses.
func retired(m template.Manifest, opt template.Options) []string {
	design := designDir(m, opt)
	out := make([]string, len(retiredDesign))
	for i, rel := range retiredDesign {
		out[i] = path.Join(design, rel)
	}
	return out
}

// retire classifies a retired path: Remove when the project's file matches
// the hash the lock recorded for it, else Retain with why. held is false
// when the project does not have the file.
func retire(root, rel string, lk *lock.Lock) (c Change, held bool, err error) {
	existing, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if os.IsNotExist(err) {
		return Change{}, false, nil
	}
	if err != nil {
		return Change{}, false, err
	}
	was := recordedHash(lk, rel)
	c = Change{Path: rel, Class: Retain, NewHash: was}
	switch {
	case lk == nil:
		c.Why = "there is no " + lock.File + " to tell whether the project changed it"
	case was == "":
		c.Why = lock.File + " records no hash for it, so it may be the project's own"
	case was == lock.Hash(existing):
		c.Class = Remove
	default:
		c.Why = "it differs from the copy " + lock.File + " recorded, so the project changed it, for example below its baseline marker"
	}
	return c, true, nil
}

// recordedHash is the hash the lock recorded for path: empty with no lock
// or no entry.
func recordedHash(lk *lock.Lock, path string) string {
	if lk == nil {
		return ""
	}
	return lk.Files[path]
}

// migrated is the template's workflow file, at rel, as upgrade adds it to a
// project that has none, and what upgrade says of it (ADR-0323 §4,
// ADR-0359 §5). When a test tier gives queue and no when, the file's move
// from in-progress to review verifies the suites ADR-0323 §1 maps them to in
// place of the template's; when the tiers of a suite give queue and when,
// the file's move to review and its acceptance give the suite's when in
// verify.when (ADR-0359 §4); and the note says so, and that the tiers' keys
// are read no longer. When the mapping changes nothing but a tier gives
// queue and no when, the file is the template's and the note says the same.
// With neither, or a template file that names no suites, it is the
// template's file and no note.
func migrated(root, rel string, content []byte) ([]byte, string, error) {
	mf, err := manifest.Load(filepath.Join(root, manifest.File))
	if err != nil {
		return nil, "", fmt.Errorf("read the tests' queue and when to write into %s: %w", rel, err)
	}
	tiers := make([]workflow.QueueTier, len(mf.Tests))
	bare := false
	for i, t := range mf.Tests {
		tiers[i] = workflow.QueueTier{Name: t.Name, Suite: t.SuiteOrDefault(), Queue: t.Queue, Manual: t.Manual, When: t.When}
		bare = bare || (t.Queue && len(t.When) == 0)
	}
	mig := workflow.MigrateQueueKeys(tiers)
	if !bare && len(mig.When) == 0 {
		// a queue tier that gives when and is not carried over keeps both
		// while the file gives no verify.when (ADR-0359 §5)
		return content, "", nil
	}
	remove := fmt.Sprintf("flai reads %s in place of a queue without when (ADR-0323 §2): remove queue from the tests in %s that give no when", rel, manifest.File)
	if len(mig.When) > 0 {
		remove = fmt.Sprintf("flai reads %s in place of every tier's queue and when once a transition's verify gives when, as its now does (ADR-0359 §5): remove queue and when from the tests in %s", rel, manifest.File)
	}
	if mig.Review.All && len(mig.When) == 0 {
		if !namesSuites(rel, content) {
			return content, "", nil
		}
		return content, fmt.Sprintf("added %s as the template ships it: its move from in-progress to review verifies all suites, as ADR-0323 §1 maps the tests' queue; %s", rel, remove), nil
	}
	out, err := mig.Apply(rel, string(content))
	if err != nil {
		return nil, "", fmt.Errorf("the template's workflow file: %w", err)
	}
	var with []string
	if !mig.Review.All {
		with = append(with, fmt.Sprintf("its move from in-progress to review verifying the suites [%s] in place of the template's, leaving %s to the merge queue's batch as the tests' queue does (ADR-0323 §4)",
			strings.Join(mig.Review.Names, ", "), strings.Join(mig.Left, ", ")))
	}
	if len(mig.When) > 0 {
		with = append(with, fmt.Sprintf("its move from in-progress to review and its acceptance giving verify.when for the suites [%s], which while the merge queue can batch a move needs only for a story their patterns match, as the tests' queue and when say (ADR-0359 §4)",
			strings.Join(slices.Sorted(maps.Keys(mig.When)), ", ")))
	}
	return []byte(out), fmt.Sprintf("added %s with %s; %s", rel, strings.Join(with, ", and "), remove), nil
}

// namesSuites reports whether the workflow file content, at rel, parses and
// gives any of ADR-0312's keys, so that flai reads it in place of the tests'
// queue and when (ADR-0323 §2).
func namesSuites(rel string, content []byte) bool {
	w, prob := workflow.Parse(rel, string(content))
	return prob == nil && w.UsesSuiteKeys()
}

func hasMarker(b []byte) bool { return bytes.Contains(b, []byte(conventions.Marker)) }

// owned lists rendered paths the project owns after creation; upgrade never
// touches them (flai updates the manifest's template fields itself).
func owned(rel string) bool { return rel == "system-flow.yaml" }

// merge takes the template's text above the marker and the project's text
// from the marker on. The project's topics stay when the project set them:
// when they differ from the topics the template last gave the file (was),
// or, with nothing recorded, when the project has any.
func merge(tpl, project []byte, was []string) []byte {
	i := bytes.Index(tpl, []byte(conventions.Marker))
	j := bytes.Index(project, []byte(conventions.Marker))
	out := append(append([]byte{}, tpl[:i]...), project[j:]...)
	own := Topics(project)
	if own == nil || (was != nil && slices.Equal(own, was)) {
		return out
	}
	fm, _, err := workitem.SplitFrontMatter(string(out))
	if err != nil {
		return out
	}
	return []byte("---\n" + topics.SetInFrontMatter(fm, own) + strings.TrimPrefix(string(out), "---\n"+fm))
}

// ProjectVersion is the template version a project is at: its lock's, or
// the manifest's when there is no lock or the lock names none.
func ProjectVersion(mf manifest.Template, lk *lock.Lock) string {
	if lk != nil && lk.Template.Version != "" {
		return lk.Template.Version
	}
	return mf.Version
}

// Topics reads the topics on a marker file's front matter: nil for a file
// without the marker, without front matter, or without topics.
func Topics(content []byte) []string {
	if !hasMarker(content) {
		return nil
	}
	fm, _, err := workitem.SplitFrontMatter(string(content))
	if err != nil {
		return nil
	}
	t, err := topics.FromFrontMatter(fm)
	if err != nil || len(t) == 0 {
		return nil
	}
	return t
}

// TopicsOf reads the topics on each marker file among paths under root, for
// the lock of a project just rendered.
func TopicsOf(root string, paths []string) map[string][]string {
	out := map[string][]string{}
	for _, rel := range paths {
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			if t := Topics(b); t != nil {
				out[rel] = t
			}
		}
	}
	return out
}

// recorded is the topics the lock says the template last gave path.
func recorded(lk *lock.Lock, path string) []string {
	if lk == nil {
		return nil
	}
	return lk.Topics[path]
}

// Policy decides conflicts: a map from path to "keep" or "replace".
type Policy map[string]string

// Apply writes the plan and deletes the files it removes. Conflicts are
// written only when the policy says replace; kept conflicts are left
// untouched. It returns the paths written.
func Apply(root string, plan *Plan, policy Policy) ([]string, error) {
	var written []string
	for _, c := range plan.Changes {
		switch c.Class {
		case Same, Keep, Retain:
			continue
		case Remove:
			if err := os.Remove(filepath.Join(root, filepath.FromSlash(c.Path))); err != nil && !os.IsNotExist(err) {
				return written, fmt.Errorf("remove %s, which the template no longer ships: %w", c.Path, err)
			}
			continue
		case Conflict:
			if policy[c.Path] != "replace" {
				continue
			}
		}
		target := filepath.Join(root, filepath.FromSlash(c.Path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return written, err
		}
		mode := c.mode
		if mode == 0 {
			mode = 0o644
		}
		if err := os.WriteFile(target, c.content, mode); err != nil {
			return written, err
		}
		written = append(written, c.Path)
	}
	return written, nil
}

// NewLock builds the lock after an upgrade: every rendered path with the
// template's hash, so a kept conflict stays a divergence next time. A
// removed file is dropped; a retained retired file keeps the hash the lock
// recorded, so it is removed once the project undoes its change.
func NewLock(plan *Plan, src template.Source, version string, now time.Time) *lock.Lock {
	l := &lock.Lock{Template: lock.Template{Repo: src.Repo, Ref: src.Ref, Version: version, Applied: now.UTC().Format("2006-01-02T15:04:05Z")}, Files: map[string]string{}, Topics: map[string][]string{}}
	for _, c := range plan.Changes {
		if c.Class == Remove || c.NewHash == "" {
			continue
		}
		l.Files[c.Path] = c.NewHash
		if c.topics != nil {
			l.Topics[c.Path] = c.topics
		}
	}
	return l
}

// Relock hashes the current project files for every template path without
// changing them, so a hand-assembled project can start upgrading. The
// topics recorded are the template's, so a project's own stay its own. For
// the workflow file upgrade keeps it records the template's hash when the
// project has the file, since upgrade compares the template's baseline with
// it, not the project's file (ADR-0307 §4).
func Relock(root string, m template.Manifest, src template.Source, opt template.Options, now time.Time) (*lock.Lock, error) {
	l := &lock.Lock{Template: lock.Template{Repo: src.Repo, Ref: src.Ref, Version: m.Version, Applied: now.UTC().Format("2006-01-02T15:04:05Z")}, Files: map[string]string{}, Topics: map[string][]string{}}
	keptPath := kept(m, opt)
	opt.Collect = func(rel string, content []byte, mode fs.FileMode) {
		if owned(rel) {
			return
		}
		if h, err := lock.HashFile(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			if rel == keptPath {
				h = lock.Hash(content)
			}
			l.Files[rel] = h
		}
		if t := Topics(content); t != nil {
			l.Topics[rel] = t
		}
	}
	if _, err := template.Render(m, src.Dir, root, opt); err != nil {
		return nil, err
	}
	return l, nil
}

// Describe renders a one-line summary. When the template's baseline
// workflow changed, it says the project's file is kept and that the
// operator carries the change over in a story (ADR-0307 §4), and names each
// state the template's board gained that the project's lacks (ADR-0394
// choice 10). It names each file the template no longer ships: removed, or
// retained and why (ADR-0316 §5).
func Describe(plan *Plan) string {
	s := fmt.Sprintf("%s -> %s: %d add, %d merge, %d replace, %d conflict, %d unchanged", plan.From, plan.To,
		plan.Count(Add), plan.Count(Merge), plan.Count(Replace), plan.Count(Conflict), plan.Count(Same))
	for _, c := range plan.Changes {
		// The workflow file added with the tests' queue and when written in
		// says so (ADR-0323 §4).
		if c.Note != "" {
			s += "; " + c.Note
		}
		if c.Class == Keep {
			s += fmt.Sprintf("; the template's baseline %s changed: the project's file is kept, carry the change over to it in a story", c.Path)
			if g := statesGained(c.gained); g != "" {
				s += "; " + g
			}
		}
		switch c.Class {
		case Remove:
			s += fmt.Sprintf("; the template no longer ships %s: removed, as the project had not changed it", c.Path)
		case Retain:
			s += fmt.Sprintf("; the template no longer ships %s: retained, as %s; delete it if the project does not need it", c.Path, c.Why)
		}
	}
	return s
}
