package serve

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The close-out of a story whose agent runs on the container harness
// (ADR-0274, I-0295). Its worktree is the container's to write, so the host
// runs nothing from it: the verify, which runs the worktree's scripts and the
// test tiers they select, runs in a container from the story's image with
// the story's mounts (harness.ContainerCommand), and the steps the host must
// take, the commit and the sync, are flai's own code and git. The host's git
// takes its git dir from the main checkout's record of the worktree, never
// from the files the container can write, and runs the main checkout's hooks
// alone, with no fsmonitor. It mirrors scripts/close-out.sh's steps and its
// last line, at most closeOutRounds rounds (ADR-0156): a round whose verify or
// whose sync check stops at sync, because the branch was behind main when the
// close-out was asked for or main moved while it ran, syncs on the host and
// verifies again (I-0383). A rebase and resolve job's sync check passes over a
// main the acceptance's verify_behind_main would let through, as the script's
// does under CLOSE_OUT_RESOLVE=1 (ADR-0330 §3).

// closeOutRounds is how many rounds a close-out runs in all, syncing and
// verifying again when the branch lacks main's commits (ADR-0156, I-0383).
const closeOutRounds = 3

// containerAgent is a story's agent that runs on the container harness and
// the host's say about agents, which the close-out's image is decided from.
type containerAgent struct {
	agent *manifest.Agent
	cfg   AgentConfig
}

// containerAgentOf is story's agent when it runs on a harness of type
// container, resolved as flai serve starts it (ADR-0251, ADR-0261, ADR-0372
// § 2), with that harness's settings under the type (onContainer); nil when
// it runs on any other or the story cannot be read.
func (p *verifyPass) containerAgentOf(repo *workitem.Repo, story string) *containerAgent {
	cfg := AgentConfig{}
	if p.o.Agent != nil {
		cfg = p.o.Agent(p.e.Root)
	}
	it, err := repo.Get(story)
	if err != nil {
		return nil
	}
	a, on, ok := cfg.onContainer(cfg.storyAgent(repo, it))
	if !ok {
		return nil
	}
	return &containerAgent{agent: a, cfg: on}
}

// storyContainer names a container of story that runs and can write its git
// pointers, or "" when none does: its agent's, when flai serve's record of
// the agent's run finds it running, else any container the story's container
// client lists running with worktree mounted, a close-out's, a state job's,
// or a check's among them, by its name. Those outlive their jobs when flai
// serve restarts, and a checks run is no job of the story's, so the client
// is asked rather than the jobs flai serve runs (S-1057 criterion 2). It
// errs when the client cannot answer, so that nothing is written then.
func (p *verifyPass) storyContainer(story, worktree string) (string, error) {
	if p.o.Dir != "" && p.o.Dir.AgentStates()[p.e.Root].Stories[story].running() {
		return "its agent's", nil
	}
	program := containerProgram(AgentConfig{})
	if repo, err := workitem.Open(p.e.Root); err == nil {
		if ca := p.containerAgentOf(repo, story); ca != nil {
			program = containerProgram(ca.cfg)
		}
	}
	out, err := dockerOf(p.o).Run(p.e.Root, program, "ps", "--filter", "volume="+worktree, "--format", "{{.Names}}")
	if err != nil {
		return "", fmt.Errorf("%s could not list the containers that run (%w)", program, err)
	}
	for line := range strings.Lines(out) {
		if name := strings.TrimSpace(line); name != "" {
			return name, nil
		}
	}
	return "", nil
}

// repairGitPointers puts story's git pointers in worktree right
// (putGitPointersRight) and answers what it wrote, refusing while a container
// of the story runs (storyContainer).
func (p *verifyPass) repairGitPointers(story, worktree string) ([]gitPointerFix, error) {
	return putGitPointersRight(p.e.Root, story, worktree, func() (string, error) { return p.storyContainer(story, worktree) })
}

// containerCloseOut is one close-out job of a container story.
type containerCloseOut struct {
	p        *verifyPass
	agent    containerAgent
	story    string
	worktree string
	req      closeout.Request
	id       string // the job's start, which names its containers
}

// jobID is the id of the job the close-out runs in.
func (c *containerCloseOut) jobID() string { return c.story + "-" + c.id }

// String is the close-out's command as the job's start logs it.
func (c *containerCloseOut) String() string {
	return "flai verify " + c.story + " --record-issues in the story's container, then the commit and the sync on the host"
}

// verifyArgv is the image's flai verify of the story, with all and fresh as
// the request asks, and --as-acceptance for a rebase and resolve job, so that
// across the rebase only main's paths that overlap the story's change set
// send a tier back (S-0867).
func (c *containerCloseOut) verifyArgv() []string {
	argv := []string{harness.ImageFlai, "verify", c.story, "--record-issues"}
	if c.req.All {
		argv = append(argv, "--all")
	}
	if c.req.Fresh {
		argv = append(argv, "--fresh")
	}
	if c.req.Kind == closeout.KindResolve {
		argv = append(argv, "--as-acceptance")
	}
	return argv
}

// syncCheckArgv is the host's flai verify --sync-only of the story, flai at
// flai, with --as-acceptance for a rebase and resolve job, so that it passes
// over a main the acceptance's verify_behind_main would let through
// (ADR-0330 §3).
func (c *containerCloseOut) syncCheckArgv(flai string) []string {
	argv := []string{flai, "verify", c.story, "--sync-only"}
	if c.req.Kind == closeout.KindResolve {
		argv = append(argv, "--as-acceptance")
	}
	return argv
}

// movedWhy is the round line's why after a sync check whose last line is
// last stopped at sync: main moved during the run, and the tiers and paths
// main sends back when the check named them (ADR-0330 §5).
func movedWhy(story, last string) string {
	const why = "main moved during the run"
	inner, ok := strings.CutPrefix(last, "verify: "+story+" stopped at sync (sends back ")
	if !ok || !strings.HasSuffix(inner, ")") {
		return why
	}
	return why + " and sends back " + strings.TrimSuffix(inner, ")")
}

// run is the job's body: the story's git pointers put right
// (repairGitPointers), the verify in the container, the commit, the sync
// check, and, when the verify or the sync check stops at sync, the commit,
// flai stream sync, and the next round, each
// written to out, which ends with one line naming the story, the outcome,
// the step it stopped at, and the round, as the script's last line does. It
// answers the exit code of the step it stopped at, 0 when every step passed,
// and an error when a step could not run; nothing from the worktree runs on
// the host, and a story whose container cannot run fails rather than run on
// the host (ADR-0274 §5).
func (c *containerCloseOut) run(ctx context.Context, out io.Writer) (int, error) {
	p, root, story := c.p, c.p.e.Root, c.story
	round, step := 1, "the container check"
	end := func(code int, err error) (int, error) {
		in := ""
		if round > 1 {
			in = fmt.Sprintf(" in round %d of %d", round, closeOutRounds)
		}
		switch {
		case err != nil:
			fmt.Fprintf(out, "close-out: %s stopped at %s%s (%v)\n", story, step, in, err)
			return -1, err
		case code == 0:
			fmt.Fprintf(out, "close-out: %s passed every step%s; ready to move to review\n", story, in)
		default:
			fmt.Fprintf(out, "close-out: %s stopped at %s%s (exit %d)\n", story, step, in, code)
		}
		return code, nil
	}
	// The container may have pointed the worktree's git elsewhere since the
	// last job: put it right before the first step, saying what it named.
	step = "the git pointers"
	fixes, err := p.repairGitPointers(story, c.worktree)
	for _, f := range fixes {
		fmt.Fprintf(out, "close-out: %s\n", f)
	}
	if err != nil {
		return end(-1, err)
	}
	step = "the container check"
	host, image, err := c.image(ctx, out)
	if err == nil && image == "" {
		err = fmt.Errorf("the container harness has no image for the inner harness %s of %s's agent: name one with flai serve agent harness container --image %s=<image>", innerOf(c.agent.agent), story, innerOf(c.agent.agent))
	}
	if err != nil {
		return end(-1, fmt.Errorf("%s's agent runs in a container, so its close-out runs there and nothing runs on the host: %w", story, err))
	}
	flai, err := p.exe()
	if err != nil {
		return end(-1, fmt.Errorf("this flai's executable is not known, so the host's sync check cannot run: %w", err))
	}
	base := closeOutEnv(withoutGitEnv(os.Environ()), c.req.By, c.jobID())
	hostEnv := containerHostEnv(root, c.req.By, c.jobID())
	gitEnv := append(slices.Clone(hostEnv), storyGitDir(root, story, c.worktree)...)
	// stoppedAtSync says whether a flai verify's output ends at the sync step:
	// the branch lacks commits of main's.
	stoppedAtSync := func(said string) bool {
		return strings.HasPrefix(lastLine(said), "verify: "+story+" stopped at sync (")
	}
	commit := func() (int, error) {
		step = "commit"
		if err := gitPointers(root, story, c.worktree); err != nil {
			return -1, err
		}
		return c.commit(ctx, out, gitEnv)
	}
	// sync starts the next round with the host's flai stream sync, saying why.
	sync := func(why string) (int, error) {
		round++
		step = "flai stream sync"
		fmt.Fprintf(out, "close-out: %s; flai stream sync %s (round %d of %d)\n", why, story, round, closeOutRounds)
		if err := gitPointers(root, story, c.worktree); err != nil {
			return -1, err
		}
		return p.run(ctx, c.worktree, hostEnv, out, []string{flai, "stream", "sync", story})
	}
	for {
		step = "flai verify"
		name := c.id
		if round > 1 {
			name = fmt.Sprintf("%s-r%d", c.id, round)
		}
		cmd, err := harness.ContainerCommand(harness.CommandRun{Root: root, Story: story, Purpose: "closeout", ID: name, Image: image,
			Env: []string{"FLAI_AGENT", closeout.JobEnv, closeout.ProgressEnv}, Argv: c.verifyArgv()}, host)
		if err != nil {
			return end(-1, err)
		}
		fmt.Fprintf(out, "close-out: flai verify %s --record-issues in the container %s\n", story, cmd.Name)
		var verified bytes.Buffer
		code, err := p.run(ctx, c.worktree, append(slices.Clone(base), cmd.Env...), io.MultiWriter(out, &verified), cmd.Argv)
		if err != nil {
			return end(code, err)
		}
		if code != 0 {
			// The branch was behind main when the close-out was asked for, or
			// main moved before this round's verify: it commits what is
			// outstanding, which the sync refuses, syncs, and verifies again
			// within the rounds (I-0383). At any other step it stops here.
			if !stoppedAtSync(verified.String()) || round >= closeOutRounds {
				return end(code, nil)
			}
			if code, err := commit(); err != nil || code != 0 {
				return end(code, err)
			}
			if code, err := sync("the branch is behind main"); err != nil || code != 0 {
				return end(code, err)
			}
			continue
		}

		if code, err := commit(); err != nil || code != 0 {
			return end(code, err)
		}

		step = "the sync check"
		check := c.syncCheckArgv(flai)
		fmt.Fprintf(out, "close-out: %s\n", strings.Join(append([]string{"flai"}, check[1:]...), " "))
		var said bytes.Buffer
		code, err = p.run(ctx, c.worktree, hostEnv, io.MultiWriter(out, &said), check)
		if err != nil {
			return end(code, err)
		}
		if code == 0 {
			break
		}
		// Main moved, such as by an acceptance, when it stopped at the sync
		// step, for a resolve job only when it sends back a tier; at any
		// other step, or after the last round, it stops here.
		if !stoppedAtSync(said.String()) || round >= closeOutRounds {
			return end(code, nil)
		}
		if code, err := sync(movedWhy(story, lastLine(said.String()))); err != nil || code != 0 {
			return end(code, err)
		}
	}

	step = "the clean worktree check"
	var status bytes.Buffer
	if code, err := p.run(ctx, c.worktree, gitEnv, &status, []string{"git", "status", "--porcelain"}); err != nil || code != 0 {
		return end(code, err)
	}
	if strings.TrimSpace(status.String()) != "" {
		fmt.Fprintf(out, "%sclose-out: the worktree is not clean after the commit\n", status.String())
		return end(1, nil)
	}
	return end(0, nil)
}

// image is the container harness's host and the image the story's close-out
// runs in. When its agent images are missing or stale and flai serve runs
// image jobs, it asks for the job that makes them, under the project's main
// checkout, so that it joins a start's, writes to out that it waits for it,
// and waits, then judges the image again (ADR-0295 §5): the close-out's
// verdict, and its verified event, come after the job. A failed job is its
// error, which names its cause, its step, and its log. With no image jobs a
// missing image refuses, naming Make the image.
func (c *containerCloseOut) image(ctx context.Context, out io.Writer) (harness.Host, string, error) {
	p, root, docker := c.p, c.p.e.Root, dockerOf(c.p.o)
	host, image, wait, err := containerImageAsked(docker, p.o.imageJobs, p.e.Key, root, c.agent.cfg, c.agent.agent)
	if err != nil || wait == nil {
		return host, image, err
	}
	j := wait.job
	fmt.Fprintf(out, "close-out: %s: waiting for flai serve's image job %s, which makes them, its log %s\n", wait.why, j.ID(), j.Log())
	p.o.Logger.Info("close-out waits for an image job", "component", "serve", "root", root, "story", c.story, "job_id", c.jobID(), "image_job", j.ID(), "image", wait.image)
	if _, err := j.wait(ctx); err != nil {
		return harness.Host{}, "", err
	}
	fmt.Fprintf(out, "close-out: the image job %s passed\n", j.ID())
	return containerImage(docker, root, c.agent.cfg, c.agent.agent)
}

// commit commits what is outstanding in the worktree on the host with git
// and the request's message, as the script's commit step does; with
// something outstanding and no message it says so and answers 1.
func (c *containerCloseOut) commit(ctx context.Context, out io.Writer, gitEnv []string) (int, error) {
	run := c.p.run
	var status bytes.Buffer
	if code, err := run(ctx, c.worktree, gitEnv, &status, []string{"git", "status", "--porcelain"}); err != nil || code != 0 {
		fmt.Fprint(out, status.String())
		return code, err
	}
	if strings.TrimSpace(status.String()) == "" {
		return 0, nil
	}
	if c.req.Message == "" {
		fmt.Fprintf(out, "%sclose-out: uncommitted changes and no message; ask for the close-out again with the commit message\n", status.String())
		return 1, nil
	}
	fmt.Fprintln(out, "close-out: commit")
	if code, err := run(ctx, c.worktree, gitEnv, out, []string{"git", "add", "-A"}); err != nil || code != 0 {
		return code, err
	}
	return run(ctx, c.worktree, gitEnv, out, []string{"git", "commit", "-m", c.req.Message})
}

// hostGitConfig is the configuration every git the host runs for a container
// story's close-out is given through the environment, which outranks every
// configuration file: the main checkout's hooks and no fsmonitor, so a
// core.hooksPath or core.fsmonitor the container wrote into a file git reads
// runs nothing on the host (ADR-0274 §3).
func hostGitConfig(root string) []string {
	return []string{"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=core.hooksPath", "GIT_CONFIG_VALUE_0=" + filepath.Join(root, ".git", "hooks"),
		"GIT_CONFIG_KEY_1=core.fsmonitor", "GIT_CONFIG_VALUE_1=false"}
}

// containerHostEnv is the environment of the flai a container story's job,
// job, asked for by by, runs on the host, its flai verify --sync-only and its
// flai stream sync: the job's, with no git variables of the host's own and
// with hostGitConfig for the main checkout at root.
func containerHostEnv(root, by, job string) []string {
	return append(closeOutEnv(withoutGitEnv(os.Environ()), by, job), hostGitConfig(root)...)
}

// storyGitDir names story's git dir, its common dir, and its work tree from
// the main checkout at root, never from the worktree's .git file or the
// registration's commondir, which the container can write. It is given to
// the git commands the close-out runs itself; the flai it runs on the host
// reaches git in more than one checkout, so it gets hostGitConfig alone, and
// gitPointers checks the files before each of its steps.
func storyGitDir(root, story, worktree string) []string {
	return []string{"GIT_DIR=" + filepath.Join(root, ".git", "worktrees", story), "GIT_COMMON_DIR=" + filepath.Join(root, ".git"), "GIT_WORK_TREE=" + worktree}
}

// gitPointerFix is one git pointer of a container story that
// putGitPointersRight wrote: the file, what it was before, and what flai serve
// wrote there, without its newline.
type gitPointerFix struct {
	File  string
	Was   string // as a log line says it: named "…", a link to "…", missing
	Wrote string
}

// String is the fix as a log line says it: the file, what it was, and what
// flai serve wrote.
func (f gitPointerFix) String() string {
	return fmt.Sprintf("%s %s; flai serve wrote %q", f.File, f.Was, f.Wrote)
}

// putGitPointersRight writes story's git pointers, the worktree's .git file
// and the registration's gitdir and commondir in the main checkout at root,
// in git's own forms from the paths flai serve knows (storyGitDir), each only
// when it does not name what it should as gitPointers resolves it, and
// answers what it wrote, nothing when all were right (S-1057). It runs no
// git, and writes each through a file renamed over it, so a link the
// container left there is replaced, never followed. busy, asked only when a
// pointer needs writing, names the container of story that runs, "" when
// none does: while one runs, or when busy cannot tell, it writes nothing and
// refuses, as that container can write the pointers again. It writes nothing
// and refuses when the registration is not a folder of the main checkout's
// own, which it cannot make again.
func putGitPointersRight(root, story, worktree string, busy func() (string, error)) ([]gitPointerFix, error) {
	reg := filepath.Join(root, ".git", "worktrees", story)
	if info, err := os.Lstat(reg); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%s's registration %s in the main checkout is missing or is not a folder, so flai serve cannot put its git pointers right: it writes the pointers alone and cannot make the registration again", story, reg)
	}
	common := filepath.Join(root, ".git")
	dotGit := filepath.Join(worktree, ".git")
	pointers := []struct {
		file, wrote string
		right       func(data string) bool
	}{
		{dotGit, "gitdir: " + reg, func(data string) bool {
			line, _, _ := strings.Cut(data, "\n")
			gitdir, ok := strings.CutPrefix(strings.TrimSpace(line), "gitdir:")
			return ok && samePath(resolvedFrom(worktree, strings.TrimSpace(gitdir)), reg)
		}},
		{filepath.Join(reg, "gitdir"), dotGit, func(data string) bool {
			named := resolvedFrom(reg, strings.TrimSpace(data))
			return filepath.Base(named) == ".git" && samePath(filepath.Dir(named), worktree)
		}},
		{filepath.Join(reg, "commondir"), "../..", func(data string) bool {
			return samePath(resolvedFrom(reg, strings.TrimSpace(data)), common)
		}},
	}
	var fixes []gitPointerFix
	for _, ptr := range pointers {
		if was, ok := pointerWas(ptr.file, ptr.right); !ok {
			fixes = append(fixes, gitPointerFix{File: ptr.file, Was: was, Wrote: ptr.wrote})
		}
	}
	if len(fixes) == 0 {
		return nil, nil
	}
	running, err := busy()
	if err != nil {
		return nil, fmt.Errorf("%s %s, and flai serve cannot tell whether a container of %s is running that can write it again: %w, so it cannot put its git pointers right: ask again once the container client answers", fixes[0].File, fixes[0].Was, story, err)
	}
	if running != "" {
		return nil, fmt.Errorf("%s %s, and a container of %s is running, %s, so flai serve cannot put its git pointers right while that container can write them: ask again once it has stopped", fixes[0].File, fixes[0].Was, story, running)
	}
	for i, f := range fixes {
		if err := atomicfile.WriteFile(f.File, []byte(f.Wrote+"\n"), 0o644); err != nil {
			return fixes[:i], fmt.Errorf("flai serve could not write %s, one of %s's git pointers (%w), so the host runs no git there: ask again once the file can be written", f.File, story, err)
		}
	}
	return fixes, nil
}

// pointerWas is what the git pointer file is, as a log line says it, and
// whether right says its content names what it should; a link, a folder, or
// a file that is missing or cannot be read is never right.
func pointerWas(file string, right func(data string) bool) (string, bool) {
	info, err := os.Lstat(file)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "was missing", false
	case err != nil:
		return fmt.Sprintf("could not be read (%v)", err), false
	case info.Mode()&fs.ModeSymlink != 0:
		target, _ := os.Readlink(file)
		return fmt.Sprintf("was a link to %q", target), false
	case !info.Mode().IsRegular():
		return "was not a file", false
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Sprintf("could not be read (%v)", err), false
	}
	return fmt.Sprintf("named %q", strings.TrimSpace(string(data))), right(string(data))
}

// gitPointers refuses when the worktree's .git file no longer names story's
// registration in the main checkout at root, or the registration's commondir
// no longer names the main checkout's .git: a git on the host would then read
// a repository, its configuration and hooks among them, that the container
// chose. putGitPointersRight put them right before the job's first step, so
// only the story's container can have changed them since, during the job.
func gitPointers(root, story, worktree string) error {
	reg := filepath.Join(root, ".git", "worktrees", story)
	common := filepath.Join(root, ".git")
	refuse := func(what string) error {
		return fmt.Errorf("%s, and only %s's container could have changed it during the job, so the host runs no git there: the next close-out or rebase and resolve of %s puts it right", what, story, story)
	}
	dotGit := filepath.Join(worktree, ".git")
	data, err := os.ReadFile(dotGit)
	if err != nil {
		return refuse(fmt.Sprintf("%s cannot be read (%v)", dotGit, err))
	}
	line, _, _ := strings.Cut(string(data), "\n")
	gitdir, ok := strings.CutPrefix(strings.TrimSpace(line), "gitdir:")
	if !ok || !samePath(resolvedFrom(worktree, strings.TrimSpace(gitdir)), reg) {
		return refuse(fmt.Sprintf("%s names %q, not the registration %s", dotGit, strings.TrimSpace(line), reg))
	}
	file := filepath.Join(reg, "commondir")
	data, err = os.ReadFile(file)
	if err != nil {
		return refuse(fmt.Sprintf("%s cannot be read (%v)", file, err))
	}
	if named := strings.TrimSpace(string(data)); !samePath(resolvedFrom(reg, named), common) {
		return refuse(fmt.Sprintf("%s names %q, not the main checkout's %s", file, named, common))
	}
	return nil
}

// resolvedFrom is path, made absolute against dir when it is relative.
func resolvedFrom(dir, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(dir, path)
}

// samePath says whether a and b name the same folder, through links.
func samePath(a, b string) bool {
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

// withoutGitEnv is env without the variables that point git at a repository
// or give it configuration, so the close-out's own say is the only one.
func withoutGitEnv(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		switch name {
		case "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS":
			return true
		}
		return strings.HasPrefix(name, "GIT_CONFIG_KEY_") || strings.HasPrefix(name, "GIT_CONFIG_VALUE_")
	})
}

// lastLine is the last line of s that is not empty.
func lastLine(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
