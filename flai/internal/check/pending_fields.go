package check

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ruleUnknownField is a work item's front-matter key the running flai does
// not know.
const ruleUnknownField = "item.unknown-field"

// PendingFields makes each item.unknown-field of res advisory where the field
// is one the project's own flai knows or is about to know, so that a story
// that adds a field can use it on its own item before a flai that knows it is
// released (ADR-0424, I-0561):
//
//   - main's head names the field in its release.FieldsFile;
//   - the branch of the item's own story, a story's or a task's parent's,
//     names it in its own;
//   - there is no such branch, as in CI's clone, and the story is in a state
//     of kind active or waiting;
//   - the story is cancelled, whose branch may be gone and whose item nothing
//     changes again.
//
// Every other finding stays the error it is, a misspelling among them, and so
// does every one when git cannot read main's head or the branch, and in a
// project whose manifest names no flai sub-project or whose main holds no such
// file. An epic has main's head alone. git runs only when res has a finding of
// the rule. Run it before a scope is applied: a check scoped to a story leaves
// out what it makes advisory on any other.
func PendingFields(res *Result, repo *workitem.Repo, r execx.Runner) {
	if !slices.ContainsFunc(res.Findings, func(f Finding) bool { return f.Rule == ruleUnknownField }) {
		return
	}
	file, ok := fieldsPath(repo)
	if !ok {
		return
	}
	p := &pendingFields{r: r, root: mainRoot(repo), file: file, read: map[string]map[string]bool{}}
	main := p.fields("HEAD")
	if main == nil {
		return
	}
	items, err := repo.List(true)
	if err != nil {
		return // Run lists the same items first, and fails with this error
	}
	at, byID := make(map[string]*workitem.Item, len(items)), make(map[string]*workitem.Item, len(items))
	for _, it := range items {
		at[filepath.Clean(it.Path)], byID[it.ID] = it, it
	}
	for i := range res.Findings {
		f := &res.Findings[i]
		if f.Rule != ruleUnknownField || f.Level != Error {
			continue
		}
		abs := f.Path
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(repo.Root, abs)
		}
		it := at[filepath.Clean(abs)]
		if it == nil {
			continue
		}
		why := "main's flai knows it: upgrade flai to act on it"
		if !main[f.field] {
			why = p.pending(repo.Flow(), storyOf(it, byID), f.field)
		}
		if why == "" {
			continue
		}
		f.Level, f.advisory = Warning, true
		f.Message = fmt.Sprintf("field %q is not one this flai knows, and %s", f.field, why)
		res.Errors--
		res.Warnings++
		res.Advisory++
	}
}

// fieldsPath is release.FieldsFile below the manifest's flai sub-project, as
// git names it; ok is false for a project with no such sub-project.
func fieldsPath(repo *workitem.Repo) (string, bool) {
	for _, p := range repo.Manifest.Projects {
		if p.Name == "flai" {
			return path.Join(filepath.ToSlash(p.Path), release.FieldsFile), true
		}
	}
	return "", false
}

// storyOf is the story it belongs to, itself or a task's parent, nil for an
// epic or a task whose parent is not there.
func storyOf(it *workitem.Item, byID map[string]*workitem.Item) *workitem.Item {
	switch it.Type {
	case workitem.Story:
		return it
	case workitem.Task:
		return byID[it.Parent]
	}
	return nil
}

// pendingFields reads the item fields that commits of the main checkout at
// root name in file, each commit once.
type pendingFields struct {
	r    execx.Runner
	root string
	file string
	read map[string]map[string]bool
}

// pending is why field, which main does not name, is no misspelling on an item
// of story st, "" when nothing says so.
func (p *pendingFields) pending(flow workflow.Workflow, st *workitem.Item, field string) string {
	if st == nil {
		return ""
	}
	kind := flow.Kind(st.Status)
	if kind == workflow.KindCancelled {
		return fmt.Sprintf("%s, which used it, is cancelled: nothing acts on it", st.ID)
	}
	branch := storygit.Branch(st.ID)
	ref := "refs/heads/" + branch
	// for-each-ref answers nothing for a branch that is not there and fails
	// when git cannot say, which rev-parse --verify answers alike
	out, err := p.r.Run(p.root, "git", "for-each-ref", "--format=%(refname)", ref)
	if err != nil {
		return ""
	}
	if strings.TrimSpace(out) != "" {
		if p.fields(ref)[field] {
			return fmt.Sprintf("the flai of %s knows it: a flai released once the story is on main acts on it", branch)
		}
		return ""
	}
	if kind == workflow.KindActive || kind == workflow.KindWaiting {
		return fmt.Sprintf("this clone has no branch %s to tell whether the story adds it or it is misspelled: the check of a clone that has the branch does", branch)
	}
	return ""
}

// fields are the item fields commit's file names, nil when git cannot read it
// there or it has no item line.
func (p *pendingFields) fields(commit string) map[string]bool {
	if known, ok := p.read[commit]; ok {
		return known
	}
	var known map[string]bool
	if out, err := p.r.Run(p.root, "git", "show", commit+":"+p.file); err == nil {
		for line := range strings.Lines(out) {
			names, ok := strings.CutPrefix(line, "item:")
			if !ok {
				continue
			}
			known = map[string]bool{}
			for _, name := range strings.Fields(names) {
				known[name] = true
			}
			break
		}
	}
	p.read[commit] = known
	return known
}
