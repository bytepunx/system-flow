package serve

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/bytepunx/system-flow/flai/internal/conflictmark"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A close-out that continues a rebase (ADR-0428 §4, I-0520). A story's agent
// in a container can write the worktree's files and not the main checkout's
// .git, so it can neither stage a rebase's stop it resolved nor sync. Its
// request for the close-out is its word that it settled the stop: flai serve
// takes the request as a rebase and resolve that names the stop
// (agentsStop), and the job stages what the agent resolved on the host
// (stageStop) before its sync, which then continues the rebase. A rebase and
// resolve that flai or the operator asks for names no stop, and stages
// nothing. A container's agent wrote the files, so they are read without
// leaving the worktree and never run, and the host's git runs only once the
// story's git pointers are checked (ADR-0274).

// binaryProbe is how much of a file git reads to tell a binary one, which it
// never writes a conflict marker into.
const binaryProbe = 8000

// waitingStop names the stop of the rebase waiting in worktree: the head it
// stopped at and the commit it stopped on. "" says that none waits, or that
// git cannot say.
func waitingStop(git execx.Runner, worktree string) string {
	if !storygit.RebaseInProgress(git, worktree) {
		return ""
	}
	head, err := git.Run(worktree, "git", "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	on, err := git.Run(worktree, "git", "rev-parse", "--verify", "--quiet", "REBASE_HEAD")
	if err != nil {
		on = "" // the head alone names it
	}
	return strings.TrimSpace(strings.TrimSpace(head) + " " + strings.TrimSpace(on))
}

// agentsStop is the stop (waitingStop) that a request for story's close-out
// says its agent settled: the story waits before the validating lane, its
// thread for a rebase's stop is open, and a rebase waits in worktree. "" says
// the request is a close-out like any other (ADR-0428 §4). A container
// story's git pointers are right by the time it is asked.
func (p *verifyPass) agentsStop(repo *workitem.Repo, story, worktree string) string {
	if !storyWaits(repo, story) || openRebaseStoppedOn(repo, story) == nil {
		return ""
	}
	return waitingStop(gitOf(p.o), worktree)
}

// uncontinued is why a job asked for by the story's agent did not continue
// the rebase it found waiting, which the agent settles further (ADR-0428 §4).
type uncontinued struct {
	// brief is the reason in one line, for the job's record and log.
	brief string
	// detail is the reason as the thread gives it, with each path it names on
	// a line of its own.
	detail string
}

// stageStop stages, on the host and with env, what the story's agent
// resolved of the rebase's stop it asked its close-out for on, and answers
// whether the job's sync may go on (ADR-0428 §4): each path in conflict, and
// each other tracked file changed since the stop, which the sync refuses
// unstaged as well, a deleted one included. It stages all of them or none:
// when one still holds a conflict marker, cannot be read, or cannot be
// staged, the rebase is left waiting with the agent (leaveToAgent). It stages
// nothing either, and lets the sync go on, when the rebase now waits on
// another stop, as after a restart of flai serve, or the merger has it: the
// agent's word was not about that. For a container's story it runs no git
// before gitPointers has checked the worktree, and a pointer changed since
// the job put them right refuses as it does before an abort.
func (r *branchRebase) stageStop(ctx context.Context, out io.Writer, env []string) bool {
	p, git := r.p, gitOf(r.p.o)
	if r.container {
		if err := gitPointers(p.e.Root, r.story, r.worktree); err != nil {
			r.waits = err.Error()
			fmt.Fprintf(out, "%s: nothing was staged: %v\n", r.source, err)
			return false
		}
		env = append(slices.Clone(env), storyGitDir(p.e.Root, r.story, r.worktree)...)
	}
	if waitingStop(git, r.worktree) != r.agentStop || r.mergeOpen() {
		fmt.Fprintf(out, "%s: the rebase no longer waits for %s's agent on the stop it asked for its close-out on, so flai staged nothing\n", r.source, r.story)
		return true
	}
	paths, err := r.unstagedPaths(ctx, env)
	if err != nil {
		r.leaveToAgent(out, uncontinued{
			brief:  "flai staged nothing, as git could not list what changed: " + firstLine(err.Error(), err.Error()),
			detail: "It staged nothing, as git could not list the files that changed:\n\n" + quotedOutput(err.Error()),
		})
		return false
	}
	marked, err := unsettledPaths(r.worktree, paths)
	if err != nil {
		r.leaveToAgent(out, uncontinued{
			brief:  "flai staged nothing, as it could not open the worktree: " + firstLine(err.Error(), err.Error()),
			detail: "It staged nothing, as it could not open the worktree:\n\n" + quotedOutput(err.Error()),
		})
		return false
	}
	if len(marked) > 0 {
		var names []string
		var list strings.Builder
		for _, m := range marked {
			names = append(names, m.path)
			fmt.Fprintf(&list, "- %s: %s\n", codeSpan(m.path), m.why)
		}
		r.leaveToAgent(out, uncontinued{
			brief:  "flai staged nothing, as not every path is settled: " + workitem.Shorten(names, 10),
			detail: "It staged nothing, as not every path is settled:\n\n" + list.String(),
		})
		return false
	}
	if len(paths) > 0 {
		// literal, as a file's name may hold what git reads as a pattern
		argv := append([]string{"git", "--literal-pathspecs", "add", "-A", "--"}, paths...)
		var said bytes.Buffer
		code, err := p.run(ctx, r.worktree, env, io.MultiWriter(out, &said), argv)
		if err == nil && code != 0 {
			err = fmt.Errorf("exit %d", code)
		}
		if err != nil {
			words := strings.TrimSpace(said.String())
			if words == "" {
				words = err.Error()
			}
			r.leaveToAgent(out, uncontinued{
				brief:  "git could not stage the paths: " + firstLine(words, words),
				detail: "Git could not stage the paths, so nothing is staged. It said:\n\n" + quotedOutput(words),
			})
			return false
		}
	}
	r.staged = true
	fmt.Fprintf(out, "%s: flai staged what %s's agent settled: %d paths\n", r.source, r.story, len(paths))
	p.o.Logger.Info("rebase stop staged for the story's agent", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", r.id, "paths", paths)
	return true
}

// unstagedPaths are the tracked paths of the story's worktree that are in
// conflict, or changed or deleted and not staged, as git lists them with env,
// sorted. Submodules are compared by their commit alone, so that git runs
// nothing inside one.
func (r *branchRebase) unstagedPaths(ctx context.Context, env []string) ([]string, error) {
	var listed bytes.Buffer
	// safecrlf off, as its warnings would be read as part of the list
	code, err := r.p.run(ctx, r.worktree, env, &listed, []string{"git", "-c", "core.safecrlf=false", "diff", "--name-only", "-z", "--no-renames", "--no-ext-diff", "--ignore-submodules=dirty"})
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("exit %d: %s", code, strings.TrimSpace(listed.String()))
	}
	paths := strings.FieldsFunc(listed.String(), func(c rune) bool { return c == 0 })
	slices.Sort(paths)
	return slices.Compact(paths), nil
}

// leaveToAgent leaves the rebase that waits in the story's worktree with its
// agent, for why, which the job's record and the thread give.
func (r *branchRebase) leaveToAgent(out io.Writer, why uncontinued) {
	p := r.p
	r.toAgent, r.uncontinued = true, &why
	r.conflicts = storygit.Conflicts(gitOf(p.o), r.worktree)
	fmt.Fprintf(out, "%s: %s's agent still has the rebase, on %s's thread %s: %s\n", r.source, r.story, r.story, rebaseStoppedTitle(r.story), why.brief)
	p.o.Logger.Info("rebase left with the story's agent", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", r.id, "reason", why.brief)
}

// leaveUnread leaves the rebase with the story's agent after the sync did not
// continue it, though the job staged what the agent settled and nothing
// conflicts: it names the paths git still reads as unresolved, such as one
// with a line of seven equals signs, which git's own check takes for a
// marker, and otherwise sends the agent to the job's output.
func (r *branchRebase) leaveUnread(out io.Writer) {
	unresolved, err := storygit.ResolvedStop(gitOf(r.p.o), r.worktree, storygit.Branch(r.story))
	if err != nil || len(unresolved) == 0 {
		r.leaveToAgent(out, uncontinued{
			brief:  "git did not continue the rebase, though nothing conflicts",
			detail: "It staged what you settled, and git did not continue the rebase, though nothing conflicts: the job's output says why.\n",
		})
		return
	}
	var list strings.Builder
	for _, path := range unresolved {
		fmt.Fprintf(&list, "- %s\n", codeSpan(printable(path)))
	}
	r.leaveToAgent(out, uncontinued{
		brief:  "git still reads paths as unresolved: " + workitem.Shorten(unresolved, 10),
		detail: "It staged what you settled, and git still reads these paths as unresolved. Each holds a line that begins as a conflict marker does, one of seven equals signs among them, or changed since:\n\n" + list.String(),
	})
}

// uncontinuedSays is what uncontinuedText says that no other text of a stop
// does, for isUncontinued to know it by.
const uncontinuedSays = " did not continue the rebase of `"

// isUncontinued reports whether text is an entry uncontinuedText worded.
func isUncontinued(text string) bool {
	first, _, _ := strings.Cut(text, "\n")
	return strings.HasPrefix(first, "flai serve's ") && strings.Contains(first, uncontinuedSays)
}

// uncontinuedText is what the story's thread for its rebase's stop tells its
// agent when the job that who names did not continue the rebase: why, how the
// agent settles it with file edits and the close-out alone, as one in a
// container must, and, in log, where the job's output is. The story stays in
// state (ADR-0428 §4).
func (r *branchRebase) uncontinuedText(who, state, log string) string {
	return fmt.Sprintf("flai serve's %s"+uncontinuedSays+"%s`, which still waits in `%s`. %s\n"+
		"This thread is for %s's agent, which settles it; the operator does not. "+
		"Resolve each path in the worktree, delete a file the resolution drops, and leave no line that git reads as a conflict marker. "+
		"Then ask for the close-out with the MCP tool `verify` again, which stages the paths and continues the rebase on the host. "+
		"%s stays in %s. If you cannot settle it, send %s back to in-progress with the MCP tool `item_move`, saying why. "+
		"The job's whole output is in `%s`.",
		who, storygit.Branch(r.story), r.worktree, r.uncontinued.detail, r.story, r.story, state, r.story, log)
}

// unsettledPath is a path whose content flai does not stage, and why.
type unsettledPath struct{ path, why string }

// unsettledPaths are those of paths, tracked in worktree, that hold a
// conflict marker or that flai cannot read as a file of the worktree's own. A
// path that is gone is settled, as its deletion is, and so is a link, whose
// content git keeps as the path it names. The worktree's files are its
// container's to write, so none is read through a link that leaves it.
func unsettledPaths(worktree string, paths []string) ([]unsettledPath, error) {
	root, err := os.OpenRoot(worktree)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	var out []unsettledPath
	for _, path := range paths {
		line, err := markerIn(root, filepath.FromSlash(path))
		switch {
		case err != nil:
			out = append(out, unsettledPath{printable(path), "flai cannot read it (" + printable(err.Error()) + ")"})
		case line > 0:
			out = append(out, unsettledPath{printable(path), fmt.Sprintf("a conflict marker at line %d", line)})
		}
	}
	return out, nil
}

// markerIn is the number of the first line of the file name under root that
// is a conflict marker, as conflictmark.IsMarker judges it, 0 when none is or
// the file is binary, gone, or a link. A folder, a pipe, or a device is an
// error, and is not opened to wait on.
func markerIn(root *os.Root, name string) (int, error) {
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return 0, nil
	}
	notFile := errors.New("it is not a regular file")
	if !info.Mode().IsRegular() {
		return 0, notFile
	}
	// it may have been replaced since: a pipe opened so does not block
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return 0, errors.Join(notFile, err)
	}
	return firstMarker(f)
}

// firstMarker is the number of the first line in r that is a conflict
// marker, 0 when none is, or when r is binary, as git tells it: by a NUL in
// its first bytes. It holds no more than binaryProbe bytes of a line.
func firstMarker(r io.Reader) (int, error) {
	in := bufio.NewReaderSize(r, binaryProbe)
	head, err := in.Peek(binaryProbe)
	if err != nil && !errors.Is(err, io.EOF) {
		return 0, err
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return 0, nil
	}
	for line, starts := 1, true; ; {
		part, err := in.ReadSlice('\n')
		if starts && conflictmark.IsMarker(strings.TrimRight(string(part), "\r\n")) {
			return line, nil
		}
		switch {
		case err == nil:
			line, starts = line+1, true
		case errors.Is(err, bufio.ErrBufferFull):
			starts = false
		case errors.Is(err, io.EOF):
			return 0, nil
		default:
			return 0, err
		}
	}
}

// printable is s as one line of a thread may hold it: quoted when a character
// in it, such as a newline, is not printable.
func printable(s string) string {
	if strings.ContainsFunc(s, func(c rune) bool { return !strconv.IsPrint(c) }) {
		return strconv.Quote(s)
	}
	return s
}

// quotedOutput is a program's output as a block of a thread's text: indented,
// so that nothing in it is read as the thread's own markdown, and cut to its
// first ten lines.
func quotedOutput(s string) string {
	const most = 10
	lines := strings.Split(strings.TrimSpace(s), "\n")
	cut := len(lines) > most
	if cut {
		lines = lines[:most]
	}
	var b strings.Builder
	for _, l := range lines {
		b.WriteString("    " + strings.TrimRight(l, "\r") + "\n")
	}
	if cut {
		b.WriteString("    ...\n")
	}
	return b.String()
}
