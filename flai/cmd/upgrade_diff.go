package cmd

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/template"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// lineClasses is the order flai upgrade diff names the line classes in.
var lineClasses = []string{upgrade.ClassTemplate, upgrade.ClassProject, upgrade.ClassConflict, upgrade.ClassProjectDropped, upgrade.ClassTemplateDropped, upgrade.ClassSettled}

func newUpgradeDiffCmd(a *app) *cobra.Command {
	var tplRepo, ref string
	var vars []string
	c := &cobra.Command{
		Use:   "diff [<path>]",
		Short: "Show what a template upgrade would do to each file, line by line",
		Long: `Show what flai upgrade would do, classing each line of the result as
ADR-0398 says. It reads and prints only: it changes no file, writes no lock or
manifest, and needs no clean tree.

The three versions of a file are the base, the template the lock records
rendered again in memory; the project's file on disk; and the new template.
No base is rendered when there is no lock, when the template is a local
directory, or when the ref the lock records is gone from the template's
remote; a file has none when the base does not render it or renders it
otherwise than the lock records. The output says which. The version applied
is chosen as flai upgrade chooses it, from --ref, --template, and
system-flow.yaml; where flai upgrade would ask which version to apply, this
says so and stops.

With a path, relative to the project's root: the file's class in the
upgrade's plan, then every line of the result with its class (template,
project, conflict, and the dropped lines project-dropped and template-dropped,
numbered "-" as they are not in the file), "~" on a line held at another
place, and #n on a line in block n; then each block with its base, template,
and project text. A file the upgrade merges, replaces, or reports as a
conflict is the project's changes layered over the new template against the
base, and a file it replaces, which the project has not changed since the
lock recorded it, has the project's file as its base; an added file is the
template's; the board's workflow file, which the
upgrade never writes (ADR-0307 §4), and a file the upgrade leaves as it is
are the project's file, classed. A retired file the upgrade removes or
retains has no lines: its class and why are said.

With no path: every file the upgrade would change, with its class in the
plan and its count of lines per class. --json prints the same as an object.`,
		Example: `  flai upgrade diff                        # every file the upgrade would change, with its line counts
  flai upgrade diff CLAUDE.md              # one file's lines, classed, and its blocks
  flai upgrade diff --ref 1.0.60 CLAUDE.md # against a chosen release
  flai --json upgrade diff design/conventions/git.md`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			given, err := givenVars(vars)
			if err != nil {
				return err
			}
			// A dry run: where flai upgrade would ask which version to apply,
			// pickTarget says so and nothing is diffed.
			u, ok, err := a.resolveUpgrade(tplRepo, ref, false, true)
			if err != nil || !ok {
				return err
			}
			if u.lkErr != nil {
				return u.lkErr
			}
			d, err := a.computeDiff(u, given)
			if err != nil {
				return err
			}
			if len(args) == 0 {
				return a.printDiffList(d)
			}
			return a.printDiffPath(d, args[0])
		},
	}
	f := c.Flags()
	f.StringVar(&tplRepo, "template", "", "template git URL or local directory (default: the manifest's template.repo)")
	f.StringVar(&ref, "ref", "", "template branch, tag, or commit to compare with; 1.0.60 matches v1.0.60 (default: the version flai upgrade would apply)")
	f.StringArrayVar(&vars, "var", nil, "set a template variable the manifest does not hold, name=value (repeatable), as flai upgrade takes it")
	return c
}

// upgradeDiff is what flai upgrade diff compares: the plan, the new
// template's rendered files, and the merge base.
type upgradeDiff struct {
	u     upgradeSource
	plan  *upgrade.Plan
	texts map[string][]byte // the new template's files, by project-relative path
	base  *upgrade.Base
}

// computeDiff renders the new template and the base in memory and plans the
// upgrade, writing nothing.
func (a *app) computeDiff(u upgradeSource, given map[string]string) (*upgradeDiff, error) {
	opt, _, err := u.options(given)
	if err != nil {
		return nil, err
	}
	root := u.repo.Root
	plan, err := upgrade.Compute(root, u.m, u.src, opt, u.lk, u.at)
	if err != nil {
		return nil, err
	}
	texts := map[string][]byte{}
	opt.Collect = func(rel string, content []byte, _ fs.FileMode) {
		if rel != manifest.File {
			texts[rel] = content
		}
	}
	if _, err := template.Render(u.m, u.src.Dir, root, opt); err != nil {
		return nil, fmt.Errorf("render the template at %s to compare with the project: %w", u.m.Version, err)
	}
	base, err := upgrade.RenderBase(a.runner, root, a.templateCacheDir(), u.repo.Manifest, u.lk)
	if err != nil {
		return nil, err
	}
	return &upgradeDiff{u: u, plan: plan, texts: texts, base: base}, nil
}

// templateCacheDir is where template clones are kept: the config's
// cache_dir, as resolveTemplate takes it, else flai's default.
func (a *app) templateCacheDir() string {
	if cfg, _, err := a.loadConfig(); err == nil {
		return cfg.CacheDir
	}
	return config.Default().CacheDir
}

// provenance is the result of the upgrade for one change, its lines classed;
// nil for a retired file, which has no new render.
func (d *upgradeDiff) provenance(ch upgrade.Change) (*upgrade.Provenance, error) {
	switch ch.Class {
	case upgrade.Remove, upgrade.Retain:
		return nil, nil
	case upgrade.Add:
		// the upgrade writes the template's file: no base, nothing of the project's
		return upgrade.MergeFile(nil, false, d.texts[ch.Path], nil), nil
	}
	tpl := d.texts[ch.Path]
	base, hasBase := d.base.File(ch.Path)
	project, err := os.ReadFile(filepath.Join(d.u.repo.Root, filepath.FromSlash(ch.Path)))
	if err != nil {
		return nil, fmt.Errorf("read the project's %s to compare with the template: %w", ch.Path, err)
	}
	switch ch.Class {
	case upgrade.Keep, upgrade.Same:
		// the upgrade leaves the project's file as it is: classed, not merged
		return upgrade.Classify(base, hasBase, tpl, project, project), nil
	case upgrade.Replace:
		if !hasBase {
			// the project's file has the hash the lock records, so it is the
			// base the template's render would have been
			base, hasBase = project, true
		}
	}
	return upgrade.MergeFile(base, hasBase, tpl, project), nil
}

// diffBase is the merge base as flai upgrade diff --json gives it.
type diffBase struct {
	Rendered bool   `json:"rendered"`
	Reason   string `json:"reason"`
	Ref      string `json:"ref"`
	Version  string `json:"version"`
}

func (d *upgradeDiff) jsonBase() diffBase {
	b := d.base
	return diffBase{Rendered: b.Rendered(), Reason: b.Reason, Ref: b.Ref, Version: b.Version}
}

// baseLabel names the merge base of the project: the ref and version it was
// rendered at, or why there is none.
func baseLabel(b *upgrade.Base) string {
	if !b.Rendered() {
		return "none: " + b.Reason
	}
	ref := b.Ref
	if ref == "" {
		ref = b.Repo + " (its default branch)"
	}
	return fmt.Sprintf("template %s at %s", ref, b.Version)
}

// header writes the target line flai upgrade writes and the versions.
func (d *upgradeDiff) header(w io.Writer) {
	fmt.Fprintf(w, "template %s at %s: %s\n", targetLabel(d.u.src), d.u.m.Version, d.u.target.Reason)
}

// countsLabel names the count of lines per class, in lineClasses order.
func countsLabel(counts map[string]int) string {
	var parts []string
	for _, class := range lineClasses {
		if n := counts[class]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, class))
		}
	}
	if len(parts) == 0 {
		return "no lines"
	}
	return strings.Join(parts, ", ")
}

// diffFile is one file of flai upgrade diff's listing.
type diffFile struct {
	Path   string         `json:"path"`
	Class  string         `json:"class"`
	Why    string         `json:"why,omitempty"`
	Counts map[string]int `json:"counts,omitempty"`
}

// printDiffList prints every file the upgrade would change, with its class
// and its count of lines per class.
func (a *app) printDiffList(d *upgradeDiff) error {
	files := []diffFile{}
	for _, ch := range d.plan.Changes {
		if ch.Class == upgrade.Same {
			continue
		}
		p, err := d.provenance(ch)
		if err != nil {
			return err
		}
		f := diffFile{Path: ch.Path, Class: ch.Class, Why: ch.Why}
		if p != nil {
			f.Counts = p.Counts()
		}
		files = append(files, f)
	}
	if a.jsonOut {
		return a.printJSON(map[string]any{"from_version": d.plan.From, "to_version": d.plan.To, "base": d.jsonBase(), "files": files})
	}
	d.header(a.out)
	fmt.Fprintf(a.out, "%s -> %s, base %s\n", d.plan.From, d.plan.To, baseLabel(d.base))
	if len(files) == 0 {
		fmt.Fprintln(a.out, "the upgrade would change no file")
		return nil
	}
	width := 0
	for _, f := range files {
		width = max(width, len(f.Path))
	}
	for _, f := range files {
		switch f.Class {
		case upgrade.Remove:
			fmt.Fprintf(a.out, "  %-9s %s  the template no longer ships it: removed\n", f.Class, f.Path)
		case upgrade.Retain:
			fmt.Fprintf(a.out, "  %-9s %s  the template no longer ships it: retained, as %s\n", f.Class, f.Path, f.Why)
		default:
			fmt.Fprintf(a.out, "  %-9s %-*s  %s\n", f.Class, width, f.Path, countsLabel(f.Counts))
		}
	}
	return nil
}

// printDiffPath prints one file's lines with their classes, and its blocks.
func (a *app) printDiffPath(d *upgradeDiff, arg string) error {
	root := d.u.repo.Root
	path := filepath.Clean(arg)
	if filepath.IsAbs(path) {
		if rel, err := filepath.Rel(root, path); err == nil {
			path = rel
		}
	}
	path = filepath.ToSlash(path)
	var ch *upgrade.Change
	for i := range d.plan.Changes {
		if d.plan.Changes[i].Path == path {
			ch = &d.plan.Changes[i]
		}
	}
	if ch == nil {
		return fmt.Errorf("diff %s: the template at %s does not render it; give a path relative to the project's root (flai upgrade diff with no path lists the files the upgrade would change)", path, d.u.m.Version)
	}
	p, err := d.provenance(*ch)
	if err != nil {
		return err
	}
	retired := p == nil
	if retired {
		p = &upgrade.Provenance{}
	}
	if p.Lines == nil {
		p.Lines = []upgrade.Line{}
	}
	if p.Blocks == nil {
		p.Blocks = []upgrade.Block{}
	}
	fileReason := ""
	if !retired && ch.Class != upgrade.Add {
		fileReason = d.base.FileReason(path)
	}
	if a.jsonOut {
		out := map[string]any{
			"path": path, "class": ch.Class, "from_version": d.plan.From, "to_version": d.plan.To,
			"base": d.jsonBase(), "file_base_reason": fileReason,
			"lines": p.Lines, "blocks": p.Blocks, "counts": p.Counts(),
		}
		if ch.Why != "" {
			out["why"] = ch.Why
		}
		return a.printJSON(out)
	}
	w := a.out
	d.header(w)
	fmt.Fprintf(w, "%s: %s, %s -> %s\n", path, ch.Class, d.plan.From, d.plan.To)
	switch {
	case ch.Class == upgrade.Remove:
		fmt.Fprintln(w, "the template no longer ships it, and the project has not changed it since the lock recorded it: the upgrade removes it")
		return nil
	case ch.Class == upgrade.Retain:
		fmt.Fprintf(w, "the template no longer ships it: the upgrade leaves it, as %s\n", ch.Why)
		return nil
	case ch.Class == upgrade.Add:
		fmt.Fprintln(w, "base: none: the project does not have the file, so the upgrade adds the template's")
	case fileReason == "":
		fmt.Fprintf(w, "base: %s\n", baseLabel(d.base))
	case ch.Class == upgrade.Replace:
		fmt.Fprintln(w, "base: the project's file, which has the hash the lock records")
	case !d.base.Rendered():
		fmt.Fprintf(w, "base: none: %s\n", d.base.Reason)
	default:
		fmt.Fprintf(w, "base: none for this file: %s\n", fileReason)
	}
	switch ch.Class {
	case upgrade.Same:
		fmt.Fprintln(w, "the upgrade leaves it as it is")
	case upgrade.Keep:
		fmt.Fprintln(w, "the upgrade never writes the board's workflow file (ADR-0307 §4): the result is the project's file")
	}
	fmt.Fprintf(w, "lines: %s\n", countsLabel(p.Counts()))
	if len(p.Lines) > 0 {
		fmt.Fprintln(w)
	}
	for _, l := range p.Lines {
		fmt.Fprintln(w, lineRow(l))
	}
	for _, b := range p.Blocks {
		fmt.Fprintf(w, "\nblock %d: %s, after line %d\n", b.ID, b.Kind, b.After)
		for _, side := range []struct {
			name  string
			lines []string
		}{{"base", b.Base}, {"template", b.Template}, {"project", b.Project}} {
			if len(side.lines) == 0 {
				fmt.Fprintf(w, "  %s: (none)\n", side.name)
				continue
			}
			fmt.Fprintf(w, "  %s:\n", side.name)
			for _, s := range side.lines {
				fmt.Fprintln(w, strings.TrimRight("    "+s, " \t"))
			}
		}
	}
	return nil
}

// lineRow is one line of flai upgrade diff: its number, or "-" for a line
// the result dropped, its class, "~" when moved, its block, and its text.
func lineRow(l upgrade.Line) string {
	num := "-"
	if l.Number > 0 {
		num = fmt.Sprint(l.Number)
	}
	moved := ""
	if l.Moved {
		moved = "~"
	}
	block := ""
	if l.Block > 0 {
		block = fmt.Sprintf("#%d", l.Block)
	}
	return strings.TrimRight(fmt.Sprintf("%4s %-16s %1s %-3s | %s", num, l.Class, moved, block, l.Text), " \t")
}
