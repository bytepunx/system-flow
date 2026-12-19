package upgrade

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/template"
)

// Why no base was rendered for the whole project (ADR-0398 §2).
const (
	NoLock        = "there is no " + lock.File + " to say which template version the project was rendered from"
	LocalTemplate = "the template is a local directory, which holds only its current version"
	RefGone       = "the template ref and version " + lock.File + " records are gone from the template's remote"
)

// Base is the template version the lock records, rendered in memory as the
// merge base of an assisted upgrade (ADR-0398 §2).
type Base struct {
	Repo    string // the template repository the lock records
	Ref     string // the ref the base was rendered at: the lock's, or the release tag of its version
	Version string // the template version the lock records
	Reason  string // why no base was rendered; empty when it was

	files    map[string][]byte // rendered path -> content whose hash is the lock's
	differs  map[string]bool   // rendered paths whose hash is not the lock's
	unlocked map[string]bool   // rendered paths the lock records no hash for
}

// Rendered reports whether a base was rendered for the project.
func (b *Base) Rendered() bool { return b.Reason == "" }

// File returns the base content of path, and false when the path has no base.
func (b *Base) File(path string) ([]byte, bool) {
	c, ok := b.files[path]
	return c, ok
}

// FileReason says why path has no base; empty when it has one.
func (b *Base) FileReason(path string) string {
	switch {
	case !b.Rendered():
		return "no base was rendered: " + b.Reason
	case b.has(path):
		return ""
	case b.differs[path]:
		return fmt.Sprintf("the template at %s renders it differently from the copy %s records, as a variable or a rule changed", b.Version, lock.File)
	case b.unlocked[path]:
		return lock.File + " records no hash for it"
	}
	return fmt.Sprintf("the template at %s does not render it", b.Version)
}

func (b *Base) has(path string) bool { _, ok := b.files[path]; return ok }

// RenderBase renders the template at the repository, ref, and version lk
// records, with the variables flai upgrade would render it with, cloning it
// under cacheDir. Every rendered file whose sha256 is the one lk records is
// a base file. No lock, a local template, and a ref gone from the remote are
// not errors: the Base returned says which in Reason.
func RenderBase(r execx.Runner, root, cacheDir string, mf manifest.Manifest, lk *lock.Lock) (*Base, error) {
	if lk == nil {
		return &Base{Repo: mf.Template.Repo, Reason: NoLock}, nil
	}
	b := &Base{Repo: lk.Template.Repo, Ref: lk.Template.Ref, Version: lk.Template.Version}
	if b.Repo == "" {
		b.Repo = mf.Template.Repo
	}
	if b.Repo == "" {
		return nil, fmt.Errorf("render the merge base: neither %s nor %s names the template repository; set template.repo in %s", lock.File, manifest.File, manifest.File)
	}
	if template.IsLocal(b.Repo) {
		b.Reason = LocalTemplate
		return b, nil
	}
	ref, ok, err := baseRef(r, b.Repo, lk.Template.Ref, lk.Template.Version)
	if err != nil {
		return nil, fmt.Errorf("find the ref %s records to render the merge base: %w", lock.File, err)
	}
	if !ok {
		b.Reason = RefGone
		return b, nil
	}
	b.Ref = ref
	src, err := template.Resolve(b.Repo, ref, cacheDir)
	if err != nil {
		return nil, fmt.Errorf("resolve the template %s at %q to render the merge base: %w", b.Repo, ref, err)
	}
	if err := src.Ensure(r, false); err != nil && !errors.Is(err, template.ErrStale) {
		if isCommit(ref) {
			// ls-remote cannot vouch for a commit; a clone that cannot check it out says it is gone.
			b.Reason = RefGone
			return b, nil
		}
		return nil, fmt.Errorf("fetch the template %s at %s to render the merge base: %w", b.Repo, ref, err)
	}
	m, err := template.LoadManifest(src.Dir)
	if err != nil {
		return nil, fmt.Errorf("read the template %s at %s to render the merge base: %w", b.Repo, ref, err)
	}
	if b.Version != "" && m.Version != b.Version {
		// a branch that moved on past the version, with no release tag for it
		b.Reason = RefGone
		return b, nil
	}
	vars, err := baseVars(m, mf, lk)
	if err != nil {
		return nil, fmt.Errorf("resolve the variables of the template %s at %s to render the merge base: %w", b.Repo, m.Version, err)
	}
	opt := template.Options{
		Vars:   vars,
		Layout: mf.Layout,
		// the source and time the lock's render recorded, so .template and .today render as they did
		Source: template.Source{Repo: lk.Template.Repo, Ref: lk.Template.Ref, Dir: src.Dir},
		Now:    applied(lk),
	}
	b.files, b.differs, b.unlocked = map[string][]byte{}, map[string]bool{}, map[string]bool{}
	opt.Collect = func(rel string, content []byte, _ fs.FileMode) {
		switch want := lk.Files[rel]; {
		case owned(rel):
		case want == "":
			b.unlocked[rel] = true
		case want != lock.Hash(content):
			b.differs[rel] = true
		default:
			b.files[rel] = content
		}
	}
	if _, err := template.Render(m, src.Dir, root, opt); err != nil {
		return nil, fmt.Errorf("render the template %s at %s as the merge base: %w", b.Repo, m.Version, err)
	}
	return b, nil
}

// baseRef chooses the ref to render the base at, and false when the lock's
// ref is gone from the remote: the lock's ref when it is a release tag; for
// a branch, or the default branch, the release tag of the lock's version,
// since a branch moves on, else the branch; a commit as given; any other ref
// as given when the remote still has it.
func baseRef(r execx.Runner, repo, ref, version string) (string, bool, error) {
	rm, err := template.ListRemote(r, repo)
	if err != nil {
		return "", false, err
	}
	if t, ok := rm.Match(ref); ok {
		return t.Name, true, nil
	}
	if ref == "" || slices.Contains(rm.Branches, ref) {
		if t, ok := rm.TagFor(version); ok {
			return t.Name, true, nil
		}
		return ref, ref != "" || rm.DefaultBranch != "", nil
	}
	if isCommit(ref) {
		return ref, true, nil
	}
	// ListRemote keeps only release tags: ask the remote for any other tag by name.
	out, err := r.Run("", "git", "ls-remote", "--tags", repo, "refs/tags/"+ref)
	if err != nil {
		return "", false, fmt.Errorf("look for the tag %s in template %s: %w; check the repository URL and your network", ref, repo, err)
	}
	return ref, strings.TrimSpace(out) != "", nil
}

var commitRef = regexp.MustCompile(`^[0-9a-f]{7,40}$`)

// isCommit reports whether ref spells a commit hash.
func isCommit(ref string) bool { return commitRef.MatchString(ref) }

// applied is the time the lock's render was applied, so that a file using
// .today renders the date it did; zero, meaning now, when unreadable.
func applied(lk *lock.Lock) time.Time {
	t, err := time.Parse(time.RFC3339, lk.Template.Applied)
	if err != nil {
		return time.Time{}
	}
	return t
}

// baseVars resolves each variable of m as flai upgrade does with no --var:
// the manifest's own field for the five it holds, else the value lk records,
// else the variable's default; a required variable recorded empty takes its
// default. Unlike flai upgrade it refuses nothing: a value that renders a
// file differently leaves that file without a base.
func baseVars(m template.Manifest, mf manifest.Manifest, lk *lock.Lock) (map[string]any, error) {
	held := map[string]string{
		"project_name": mf.Name, "project_key": mf.Key, "description": mf.Description,
		"owner": mf.Owner, "repo_url": mf.Repo,
	}
	vars := map[string]any{}
	for _, v := range m.Variables {
		val, ok := held[v.Name]
		if !ok {
			val, ok = lk.Vars[v.Name]
			ok = ok && (val != "" || !v.Required)
		}
		if !ok {
			def, err := template.EvalDefault(v, template.Data(m, template.Options{Vars: vars}))
			if err != nil {
				return nil, err
			}
			val = def
		}
		vars[v.Name] = val
	}
	return vars, nil
}
