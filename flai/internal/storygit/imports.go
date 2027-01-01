package storygit

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// ErrImportLeft marks a file whose doubled import, or whose script, TakeOutImport cannot settle.
var ErrImportLeft = errors.New("the file is left as the rebase made it")

// settleImports runs SettleImports after the clean rebase in the story's
// worktree at wt onto onto, the main branch's commit the rebase took, and
// sets res.Imports (ADR-0437). What it could not read, or left doubled, is
// logged and the sync stands; files it wrote but did not commit are an error
// saying what to commit.
func settleImports(o SyncOptions, wt, onto, oldBase, oldHead string, res *SyncResult) error {
	id := o.Story.ID
	written, left, err := SettleImports(o.Runner, wt, onto, oldBase, oldHead, id)
	for _, l := range left {
		o.Log.Warn("imports both sides added not settled in a file; the sync stands", "component", "git", "story", id, "err", l)
	}
	if err != nil && len(written) == 0 {
		o.Log.Warn("imports both sides added not taken out; the sync stands", "component", "git", "story", id, "err", err)
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w; then run %s again", err, again(o))
	}
	res.Imports = append(res.Imports, written...)
	for _, p := range written {
		o.Log.Info("import main has too taken out", "component", "git", "story", id, "path", p)
	}
	return nil
}

// importsSubject is the subject of the commit that takes out story's copy of
// an import the main branch has too (ADR-0437).
func importsSubject(story string) string {
	return fmt.Sprintf("fix: [%s] take out the import main added too", story)
}

// SettleImports takes the branch's copy of each doubled import out after a
// clean rebase onto base in the worktree at dir, and commits that on the
// branch (ADR-0437). It reads each TypeScript, JavaScript, and Svelte file
// that both base and the branch changed since oldBase, their merge base
// before the rebase, the branch to oldHead, its head then, and changes it as
// TakeOutImport does. It returns the paths written, as git names them,
// sorted, and why each file it could not settle is left as the rebase made
// it; with err the paths are those written and not committed, none when
// nothing was written.
func SettleImports(r execx.Runner, dir, base, oldBase, oldHead, story string) (written []string, left []error, err error) {
	if oldBase == "" || oldHead == "" {
		return nil, nil, nil
	}
	branch, err := nameOnly(r, dir, nameOnlyArgs(oldBase, oldHead)...)
	if err != nil {
		return nil, nil, fmt.Errorf("list the paths the branch in %s changed since %s: %w", dir, oldBase, err)
	}
	if !slices.ContainsFunc(branch, hasScript) {
		return nil, nil, nil
	}
	main, err := nameOnly(r, dir, nameOnlyArgs(oldBase, base)...)
	if err != nil {
		return nil, nil, fmt.Errorf("list the paths %s changed since %s in %s: %w", base, oldBase, dir, err)
	}
	for _, p := range branch {
		if !hasScript(p) || !slices.Contains(main, p) {
			continue
		}
		file := filepath.Join(dir, filepath.FromSlash(p))
		data, err := os.ReadFile(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			left = append(left, fmt.Errorf("read %s in %s: %w", p, dir, err))
			continue
		}
		rebased := string(data)
		if twice, err := importsTwice(p, rebased); err != nil || !twice {
			if err != nil {
				left = append(left, err)
			}
			continue
		}
		v, err := importVersions(r, dir, p, oldBase, base, oldHead)
		if err != nil {
			left = append(left, err)
			continue
		}
		want, err := TakeOutImport(p, v[0], v[1], v[2], rebased)
		if err != nil {
			left = append(left, err)
		}
		if want == rebased {
			continue
		}
		if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
			left = append(left, fmt.Errorf("write %s without the import main added too in %s: %w", p, dir, err))
			continue
		}
		written = append(written, p)
	}
	if len(written) == 0 {
		return nil, left, nil
	}
	sort.Strings(written)
	undone := func(step string, err error) error {
		return fmt.Errorf("%s %s without the import main added too: %w; in %s, git add -- %s and commit it as %q",
			step, strings.Join(written, ", "), err, dir, strings.Join(written, " "), importsSubject(story))
	}
	if _, err := r.Run(dir, "git", append([]string{"add", "--"}, written...)...); err != nil {
		return written, left, undone("stage", err)
	}
	if _, err := r.Run(dir, "git", "commit", "-q", "-m", importsSubject(story)); err != nil {
		return written, left, undone("commit", err)
	}
	return written, left, nil
}

// importVersions are the file p, as git names it, at each of revs, read in
// the checkout at dir.
func importVersions(r execx.Runner, dir, p string, revs ...string) ([]string, error) {
	var vs []string
	for _, rev := range revs {
		v, ok := showFile(r, dir, rev, p)
		if !ok {
			return nil, fmt.Errorf("%w: %s holds an import twice, and git cannot show it at %s", ErrImportLeft, p, rev)
		}
		vs = append(vs, v)
	}
	return vs, nil
}

// hasScript reports whether the file p is one whose imports are read.
func hasScript(p string) bool {
	return slices.Contains([]string{".ts", ".js", ".svelte"}, path.Ext(p))
}

// importsTwice reports whether a script of the file p, holding src, holds one import twice.
func importsTwice(p, src string) (bool, error) {
	scripts, err := scriptsOf(p, src)
	if err != nil {
		return false, err
	}
	for _, s := range scripts {
		for _, im := range s.imports {
			if len(s.copies(im.text)) > 1 {
				return true, nil
			}
		}
	}
	return false, nil
}

// TakeOutImport is rebased, the file p as a clean rebase left it, without
// the branch's copy of each import that main and branch each added once to
// old, their version before either, with the same text, and that rebased
// holds twice in one script (ADR-0437). Main's copy stays where main has it.
// An import old holds, or one a side or rebased holds another number of
// times, is left alone. With an error wrapping ErrImportLeft, rebased is
// given back with what it could settle: a version's script could not be
// read, or the branch's copy shares its line with other code or stands under
// a comment the branch added for it.
func TakeOutImport(p, old, main, branch, rebased string) (string, error) {
	var sides [3][]script
	for i, src := range []string{old, main, branch} {
		s, err := scriptsOf(p, src)
		if err != nil {
			return rebased, err
		}
		sides[i] = s
	}
	out := rebased
	var left error
	tried := map[string]bool{}
	for {
		scripts, err := scriptsOf(p, out)
		if err != nil {
			return rebased, err
		}
		name, text := nextDoubled(sides, scripts, tried)
		if text == "" {
			return out, left
		}
		tried[name+"\x00"+text] = true
		next, err := dropCopy(p, main, out, copiesIn(scripts, name, text))
		if err != nil {
			left = errors.Join(left, err)
			continue
		}
		out = next
	}
}

// nextDoubled is the first import of scripts not tried yet that they hold
// twice and old, main, and branch, in sides' order, hold no, one, and one
// copy of, with the name of its script; "" when none is left.
func nextDoubled(sides [3][]script, scripts []script, tried map[string]bool) (name, text string) {
	for _, s := range scripts {
		for _, im := range s.imports {
			if tried[s.name+"\x00"+im.text] || len(s.copies(im.text)) != 2 {
				continue
			}
			if len(copiesIn(sides[0], s.name, im.text)) == 0 && len(copiesIn(sides[1], s.name, im.text)) == 1 && len(copiesIn(sides[2], s.name, im.text)) == 1 {
				return s.name, im.text
			}
		}
	}
	return "", ""
}

// dropCopy is src without the lines of the branch's copy of the import that
// copies, its two places, hold. The branch's is the copy whose removal keeps
// the more of main's lines in their order; where both keep as many, no line
// of main's tells them apart, and it is the second.
func dropCopy(p, main, src string, copies []importStmt) (string, error) {
	mainLines, _ := splitLines(main)
	best, bestKept := "", -1
	var drop importStmt
	for _, c := range []importStmt{copies[1], copies[0]} {
		start, end := lineSpan(src, c)
		without := src[:start] + src[end:]
		lines, _ := splitLines(without)
		if kept := linesKept(mainLines, lines); kept > bestKept {
			best, bestKept, drop = without, kept, c
		}
	}
	start, end := lineSpan(src, drop)
	line := strings.Count(src[:drop.start], "\n") + 1
	if strings.TrimSpace(src[start:drop.start]+src[drop.end:end]) != "" {
		return "", fmt.Errorf("%w: %s holds %q twice, and the copy on line %d shares its line with other text; take one out by hand", ErrImportLeft, p, drop.text, line)
	}
	if above := lineAbove(src, start); isCommentLine(above) && countLine(src, above) > countLine(main, above) {
		return "", fmt.Errorf("%w: %s holds %q twice, and the copy on line %d stands under a comment of its own; take one out by hand", ErrImportLeft, p, drop.text, line)
	}
	return best, nil
}

// linesKept is how many of main's lines other holds in main's order.
func linesKept(main, other []string) int {
	kept := len(main)
	for _, h := range lineHunks(main, other) {
		kept -= h.end - h.start
	}
	return kept
}

// lineSpan is the whole lines of src that im is on, the last one's newline with them.
func lineSpan(src string, im importStmt) (start, end int) {
	start = strings.LastIndexByte(src[:im.start], '\n') + 1
	end = len(src)
	if i := strings.IndexByte(src[im.end:], '\n'); i >= 0 {
		end = im.end + i + 1
	}
	return start, end
}

// lineAbove is the line of src before the one that starts at start, trimmed.
func lineAbove(src string, start int) string {
	if start == 0 {
		return ""
	}
	above := src[:start-1]
	return strings.TrimSpace(above[strings.LastIndexByte(above, '\n')+1:])
}

// isCommentLine reports whether a trimmed line of a script is a comment or ends one.
func isCommentLine(line string) bool {
	return strings.HasPrefix(line, "//") || strings.HasSuffix(line, "*/")
}

// countLine is how many lines of src are line once trimmed.
func countLine(src, line string) int {
	n := 0
	for l := range strings.Lines(src) {
		if strings.TrimSpace(l) == line {
			n++
		}
	}
	return n
}

// script is one script of a file with its import statements in order: the
// whole file, or one of a component's two script blocks.
type script struct {
	name    string // "", or a component's "instance" or "module"
	imports []importStmt
}

// importStmt is an import statement, src[start:end] of the file it is in.
type importStmt struct {
	start, end int
	text       string
}

// copies are s's imports with the text given.
func (s script) copies(text string) []importStmt {
	var cs []importStmt
	for _, im := range s.imports {
		if im.text == text {
			cs = append(cs, im)
		}
	}
	return cs
}

// copiesIn are the imports with the text given of scripts' script of that name.
func copiesIn(scripts []script, name, text string) []importStmt {
	for _, s := range scripts {
		if s.name == name {
			return s.copies(text)
		}
	}
	return nil
}

// scriptsOf are the scripts of the file p, holding src; an error wrapping
// ErrImportLeft says what of it cannot be read.
func scriptsOf(p, src string) ([]script, error) {
	blocks := []scriptBlock{{start: 0, end: len(src)}}
	if path.Ext(p) == ".svelte" {
		var err error
		if blocks, err = scriptBlocks(src); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrImportLeft, p, err)
		}
	}
	var scripts []script
	for _, b := range blocks {
		l := lexer{src: src, pos: b.start, end: b.end}
		if err := l.run(); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrImportLeft, p, err)
		}
		scripts = append(scripts, script{name: b.name, imports: l.imports})
	}
	return scripts, nil
}
