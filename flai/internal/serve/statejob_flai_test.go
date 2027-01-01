package serve

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// treeFlai is the flai.command the worktrees of these tests name.
const treeFlai = "scripts/flai.sh"

// The findings the two stub flais print when their verify fails.
const (
	hostFinding = `item.unknown-field: field "evidence" is not one this flai knows`
	treeFinding = "the branch's own finding"
)

// flaiManifest is a worktree's manifest with the flai block block.
func flaiManifest(block string) string {
	return "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n" + block
}

// flaiLab is a state lab whose job runs its commands as processes: flai
// serve's own flai, a stub that syncs and whose verify fails on a field it
// does not know, and what the worktree holds. Each stub adds to calls who it
// is, its arguments, and the directory it ran in.
type flaiLab struct {
	*verifyLab
	calls string
}

func newFlaiLab(t *testing.T) *flaiLab {
	t.Helper()
	state, _, _ := newStateLab(t)
	dir := t.TempDir()
	lab := &flaiLab{verifyLab: state, calls: filepath.Join(dir, "calls")}
	own := filepath.Join(dir, "flai")
	lab.program(own, "host", `case "$1 $2" in
"stream sync") echo "rebased"; echo head-r > HEAD ;;
*) echo '`+hostFinding+`'; exit 1 ;;
esac
`, 0o755)
	lab.pass.run = runCloseOut
	lab.pass.exe = func() (string, error) { return own, nil }
	return lab
}

// program writes a stub flai at path that records its call as who and then
// runs body.
func (lab *flaiLab) program(path, who, body string, mode os.FileMode) {
	lab.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	text := "#!/bin/sh\necho \"" + who + " $* in $(pwd -P)\" >> '" + lab.calls + "'\n" + body
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		lab.t.Fatal(err)
	}
}

// enter moves the story into integration, runs its job, and answers the job
// and its log.
func (lab *flaiLab) enter() (closeout.Job, string) {
	lab.t.Helper()
	lab.moveStory(integration)
	lab.lookOnce()
	job, ok := lab.stateJob()
	if !ok {
		lab.t.Fatal("the story had no state job")
	}
	log, err := os.ReadFile(closeout.File(closeout.Dir(lab.repo.CacheDir()), lab.story, closeout.StateLogSuffix))
	if err != nil {
		lab.t.Fatal(err)
	}
	return job, string(log)
}

// ranVerify is what ran, after the sync, as who and suite.
func (lab *flaiLab) ranVerify() []string {
	lab.t.Helper()
	data, err := os.ReadFile(lab.calls)
	if err != nil {
		lab.t.Fatal(err)
	}
	dir, err := filepath.EvalSymlinks(lab.worktree)
	if err != nil {
		lab.t.Fatal(err)
	}
	var out []string
	for line := range strings.Lines(string(data)) {
		call, in, _ := strings.Cut(strings.TrimSpace(line), " in ")
		if in != dir {
			lab.t.Errorf("%q ran in %s, want the worktree %s", call, in, dir)
		}
		who, args, _ := strings.Cut(call, " ")
		if suite, ok := strings.CutPrefix(args, "verify "+lab.story+" --all --suite "); ok {
			out = append(out, who+" "+suite)
		} else if args != "stream sync "+lab.story {
			lab.t.Errorf("the job ran %q", call)
		}
	}
	return out
}

// sentBack checks that the job stopped at its suite behavior and sent the
// story back once, with a thread, and answers the step's reason and the
// thread's text.
func (lab *flaiLab) sentBack(job closeout.Job) (reason, text string) {
	lab.t.Helper()
	if want := []string{"rebase:passed", "suite behavior:failed", "suite smoke:skipped", "kluster deploy:skipped"}; job.Outcome != closeout.OutcomeSentBack || !slices.Equal(outcomes(job), want) {
		lab.t.Fatalf("the state job: %+v, steps %v; want it sent back with %v", job, outcomes(job), want)
	}
	if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
		lab.t.Errorf("the story is %s, last moved by %s; want it sent back", status, by)
	}
	lab.lookOnce()
	ths := lab.threadsOn()
	if len(ths) != 1 || ths[0].Title != sendback.StateJobTitle(lab.story, integration, "suite behavior failed") {
		lab.t.Fatalf("the send back's thread: %+v", ths)
	}
	return job.StateSteps[1].Reason, ths[0].Entries()[0].Text
}

// These tests write programs and run them, so they call no t.Parallel: a
// process another test starts while a program is being written would hold it
// open, and Linux then refuses to run it.

// I-0575: a story in a worktree whose manifest names flai.command is judged
// by that program's flai verify, run in the worktree for each suite, and not
// by flai serve's own flai, which fails on a field it does not know. The
// story stays in the state with no thread. Before S-1097 the job ran flai
// serve's own flai and sent the story back.
func TestAStateJobRunsTheFlaiItsWorktreesManifestNames(t *testing.T) {
	lab := newFlaiLab(t)
	lab.write(manifest.File, flaiManifest("flai:\n  command: "+treeFlai+"\n"))
	lab.program(filepath.Join(lab.worktree, treeFlai), "tree", "echo passed\n", 0o755)
	job, log := lab.enter()
	if want := []string{"rebase:passed", "suite behavior:passed", "suite smoke:passed", "kluster deploy:skipped"}; job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeStayedInState || !slices.Equal(outcomes(job), want) {
		t.Fatalf("the state job: %+v, steps %v; want it passed with %v", job, outcomes(job), want)
	}
	if status, _ := lab.status(); status != integration || len(lab.threadsOn()) != 0 {
		t.Errorf("the story is %s with threads %+v; want it in %s with none", status, lab.threadsOn(), integration)
	}
	if got, want := lab.ranVerify(), []string{"tree behavior", "tree smoke"}; !slices.Equal(got, want) {
		t.Errorf("the suites ran as %q, want %q", got, want)
	}
	words := treeFlai + " verify " + lab.story + " --all --suite behavior"
	if got := job.StateSteps[1].Reason; got != words+" passed" {
		t.Errorf("the suite's reason: %q; want it to name %s", got, words)
	}
	if !strings.Contains(log, "state: "+words+", the flai.command of the worktree's manifest\n") {
		t.Errorf("the job's log does not name %s:\n%s", words, log)
	}
}

// The flai.command is not handed the configuration flai serve runs by, which
// flai serve exports: scripts/env.sh keeps one that is set, and the branch's
// tests would then run against the operator's. flai serve's own flai keeps it.
func TestAStateJobKeepsFlaiServesConfigurationFromTheFlaiCommand(t *testing.T) {
	for _, tc := range []struct{ name, block, want string }{
		{"the flai.command", "flai:\n  command: " + treeFlai + "\n", "unset"},
		{"flai serve's own flai", "", "/operator/config.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lab := newFlaiLab(t)
			t.Setenv(config.EnvVar, "/operator/config.json")
			lab.write(manifest.File, flaiManifest(tc.block))
			says := "[ \"$1\" = verify ] && echo \"config ${" + config.EnvVar + "-unset} for $FLAI_AGENT\"\n[ \"$1\" = verify ] || echo head-r > HEAD\n"
			own, err := lab.pass.exe()
			if err != nil {
				t.Fatal(err)
			}
			lab.program(own, "host", says, 0o755)
			lab.program(filepath.Join(lab.worktree, treeFlai), "tree", says, 0o755)
			job, log := lab.enter()
			if want := "config " + tc.want + " for "; job.Verdict != closeout.VerdictPassed || !strings.Contains(log, want) {
				t.Errorf("the state job: %+v; want it passed, its suite run with %q:\n%s", job, want, log)
			}
		})
	}
}

// A flai.command that fails, is missing, or cannot be executed fails the
// suite and sends the story back once, the reason and the thread naming it,
// and flai serve's own flai is not run in its place.
func TestAStateJobWhoseFlaiCommandFailsSendsTheStoryBack(t *testing.T) {
	for _, tc := range []struct {
		name  string
		write func(lab *flaiLab)
		ran   []string
		said  string
	}{
		{"it exits non-zero", func(lab *flaiLab) {
			lab.program(filepath.Join(lab.worktree, treeFlai), "tree", "echo \""+treeFinding+"\"\nexit 3\n", 0o755)
		}, []string{"tree behavior"}, " exited 3: `" + treeFinding + "`"},
		{"it is missing", func(*flaiLab) {}, nil, " could not run: "},
		{"it is not executable", func(lab *flaiLab) {
			lab.program(filepath.Join(lab.worktree, treeFlai), "tree", "", 0o644)
		}, nil, " could not run: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lab := newFlaiLab(t)
			lab.write(manifest.File, flaiManifest("flai:\n  command: "+treeFlai+"\n"))
			tc.write(lab)
			job, _ := lab.enter()
			reason, text := lab.sentBack(job)
			for _, said := range []string{reason, text} {
				if want := treeFlai + " verify " + lab.story + " --all --suite behavior" + tc.said; !strings.Contains(said, want) {
					t.Errorf("%q does not say %q", said, want)
				}
			}
			if got := lab.ranVerify(); !slices.Equal(got, tc.ran) {
				t.Errorf("the suites ran as %q, want %q", got, tc.ran)
			}
		})
	}
}

// Where the worktree's manifest gives no flai.command to run, flai serve's
// own flai runs the suite, as before S-1097, and the job's log says why when
// the manifest is missing, does not parse, or names a path flai refuses,
// whose program is never run.
func TestAStateJobRunsFlaiServesOwnFlaiWithoutACommand(t *testing.T) {
	outside := func(lab *flaiLab) string { return filepath.Join(filepath.Dir(lab.worktree), "outside.sh") }
	for _, tc := range []struct {
		name     string
		manifest func(lab *flaiLab) string
		log      string
	}{
		{"no key", func(*flaiLab) string { return flaiManifest("") }, ""},
		{"no manifest", nil, "no such file"},
		{"a manifest that does not parse", func(*flaiLab) string { return "flai: [\n" }, "parse "},
		{"an absolute path", func(lab *flaiLab) string { return flaiManifest("flai:\n  command: " + outside(lab) + "\n") }, "is an absolute path"},
		{"a path that leaves the repository", func(*flaiLab) string { return flaiManifest("flai:\n  command: ../outside.sh\n") }, "leaves the repository"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lab := newFlaiLab(t)
			lab.program(outside(lab), "outside", "", 0o755)
			if tc.manifest != nil {
				lab.write(manifest.File, tc.manifest(lab))
			}
			job, log := lab.enter()
			reason, text := lab.sentBack(job)
			if want := "flai verify " + lab.story + " --all --suite behavior exited 1: `" + hostFinding + "`"; reason != want || !strings.Contains(text, want) {
				t.Errorf("the reason %q and the thread's text do not both say %q:\n%s", reason, want, text)
			}
			if got, want := lab.ranVerify(), []string{"host behavior"}; !slices.Equal(got, want) {
				t.Errorf("the suites ran as %q, want %q", got, want)
			}
			why := "state: flai serve's own flai runs the suite, since the worktree's manifest gives no flai.command to run: "
			if tc.log == "" && strings.Contains(log, why) || tc.log != "" && (!strings.Contains(log, why) || !strings.Contains(log, tc.log)) {
				t.Errorf("the job's log, which should say %q of the manifest:\n%s", tc.log, log)
			}
		})
	}
}

// A worktree whose manifest needs a flai newer than flai serve's, which
// flai serve's own flai refuses to read, is still judged by its flai.command.
func TestAStateJobRunsTheFlaiCommandOfAManifestThatNeedsANewerFlai(t *testing.T) {
	lab := newFlaiLab(t)
	running := buildinfo.Version
	t.Cleanup(func() { buildinfo.Version = running })
	buildinfo.Version = "1.136.1"
	lab.write(manifest.File, flaiManifest("flai:\n  minimum: 1.136.17\n  command: "+treeFlai+"\n"))
	lab.program(filepath.Join(lab.worktree, treeFlai), "tree", "", 0o755)
	job, _ := lab.enter()
	if got, want := lab.ranVerify(), []string{"tree behavior", "tree smoke"}; job.Verdict != closeout.VerdictPassed || !slices.Equal(got, want) {
		t.Errorf("the state job: %+v, its suites run as %q; want it passed with %q", job, got, want)
	}
}

// A story whose agent runs in a container keeps its suites there, run by the
// image's flai, whatever flai.command its worktree's manifest names.
func TestAContainerStateJobRunsTheImagesFlaiWhateverTheManifestNames(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerStateLab(t)
	fake.answer = passing(lab)
	lab.write(manifest.File, flaiManifest("flai:\n  command: "+treeFlai+"\n"))
	lab.write(treeFlai, "")
	lab.moveStory(integration)
	lab.lookOnce()
	job, _ := lab.stateJob()
	if job.Verdict != closeout.VerdictPassed {
		t.Fatalf("the state job: %+v, steps %v; want it passed", job, outcomes(job))
	}
	var suites []string
	for _, argv := range argvs(fake.ran()) {
		line := strings.Join(argv, " ")
		if strings.Contains(line, treeFlai) {
			t.Errorf("the job ran the worktree's program: %q", line)
		}
		if strings.Contains(line, " --entrypoint "+harness.ImageFlai+" ") && strings.Contains(line, " verify "+lab.story+" --all --suite ") {
			suites = append(suites, argv[len(argv)-1])
		}
	}
	if want := []string{"behavior", "smoke"}; !slices.Equal(suites, want) {
		t.Errorf("the image's flai ran the suites %q, want %q; the job ran %q", suites, want, argvs(fake.ran()))
	}
}
