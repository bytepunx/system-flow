package serve

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/tierrun"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// unlintable is a tool's output that breaks the project's markdown lint in
// each way a refused thread was seen to: a trailing space, a tab, a spaced
// emphasis marker, a bare URL, a blank line, and a line of three backticks.
const unlintable = "FAIL\tserve\t1.2s  \n\n** ! the rule at https://example.com/rule\n```\nlast words"

// eslintMessage is a message as eslint writes one, with a blank line in it,
// which the rebase and resolve job once made a line of six spaces (I-0614).
const eslintMessage = "Error: Calling setState synchronously within an effect  \n\nEffects are intended to synchronize state.\n\n\tat https://example.com/rule"

// lintProject gives the project at root the markdown lint this repository
// has, which refuses a thread that breaks it.
func lintProject(t *testing.T, root string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, ".markdownlint.yaml"), []byte(projectLint), 0o644); err != nil {
		t.Fatal(err)
	}
}

// quotes fails the test unless body holds said as mdlint.Fenced quotes it, a
// block of its own between blank lines, in words the lint did not refuse
// first.
func quotes(t *testing.T, body, said string) {
	t.Helper()
	if want := "\n\n" + mdlint.Fenced(said) + "\n\n"; !strings.Contains(body, want) {
		t.Errorf("the thread does not quote:\n%s\nit says:\n%s", want, body)
	}
	if strings.Contains(body, "markdown lint refused") {
		t.Errorf("the lint refused the thread's words as first written:\n%s", body)
	}
}

// closeOutStopsWith answers the job's sync by rebasing clean and its
// close-out by stopping at the step with findings, omitted more left out.
func closeOutStopsWith(lab *verifyLab, step string, omitted int, findings ...verify.Finding) func([]string, io.Writer) int {
	return func(argv []string, _ io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			return 0
		}
		rep := verify.Report{Story: lab.story, Commit: "head-a", RanAt: time.Now().UTC(), StoppedAt: step,
			Steps: []verify.Step{{Name: step, Tier: true, State: verify.Failed, Findings: findings, Omitted: omitted}}}
		if err := verify.SaveReport(lab.repo, rep); err != nil {
			return 2
		}
		return 1
	}
}

// I-0614: a rebase and resolve whose close-out stops on a finding with a
// blank line in it sends the story back with its thread, in a project whose
// markdown lint refuses the line of spaces that finding once became, and the
// job's record names the thread flai serve starts the story's agent on.
// Before S-1130 the thread was refused (MD009), and no agent was started.
func TestARebaseAndResolveOpensItsThreadWhateverTheFindingsSay(t *testing.T) {
	t.Parallel()
	first := verify.Finding{Name: "react-hooks/set-state-in-effect", Path: "ui/list.tsx", Line: 12, Message: eslintMessage}
	many := []verify.Finding{first}
	for range resolveFindings {
		many = append(many, verify.Finding{Path: "ui/other.tsx", Line: 3, Message: unlintable})
	}
	for _, tc := range []struct {
		name     string
		findings []verify.Finding
		omitted  int
		more     string
	}{
		{name: "one finding", findings: []verify.Finding{first}},
		{name: "past ten", findings: many, omitted: 2, more: "\n\nAnd 3 more.\n\n"},
		{name: "none"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lab, fake, _ := newResolveLab(t)
			lintProject(t, lab.repo.Root)
			fake.answer = closeOutStopsWith(lab, "web-lint", tc.omitted, tc.findings...)
			lab.start()
			lab.askResolve()
			job := lab.endedJob()
			if job.Outcome != closeout.OutcomeSentBack || job.Thread == "" || strings.Contains(job.Reason, "could not be opened") {
				t.Fatalf("the ended job: %+v", job)
			}
			if status, _ := lab.status(); status != workitem.InProgress {
				t.Errorf("the story is %s, want it sent back", status)
			}
			if !slices.ContainsFunc(acceptSentBackThreads(lab.repo), func(th *threads.Thread) bool { return th.ID == job.Thread }) {
				t.Errorf("flai serve starts no agent on %s", job.Thread)
			}
			th, err := threads.Get(lab.repo, job.Thread)
			if err != nil {
				t.Fatal(err)
			}
			if len(tc.findings) == 0 {
				if strings.Contains(th.Body, "Its findings") || strings.Contains(th.Body, "```text") {
					t.Errorf("the thread quotes findings the close-out did not have:\n%s", th.Body)
				}
				return
			}
			said := ""
			for _, f := range tc.findings[:min(len(tc.findings), resolveFindings)] {
				said += f.Text()
			}
			quotes(t, th.Body, said)
			if got := strings.Contains(th.Body, "\n\nAnd "); got != (tc.more != "") || !strings.Contains(th.Body, tc.more) {
				t.Errorf("the thread's count of the findings it leaves out, want %q:\n%s", tc.more, th.Body)
			}
		})
	}
}

// I-0614: a state job's send back quotes the failed suite's last lines in a
// block, and its last line in the job's reason, so that both pass the
// project's markdown lint, and quotes nothing for a suite that printed
// nothing.
func TestAStateJobQuotesWhatItsSuitePrinted(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, said, reason string }{
		{"output the lint refuses", unlintable + "\n** ! see\thttps://example.com/y  \n", "exited 1: `** ! see https://example.com/y`"},
		{"backticks", "```\n", "exited 1: ```` ``` ````"},
		{"no output", "", "exited 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lab, fake, _ := newStateLab(t)
			lintProject(t, lab.repo.Root)
			pass := passing(lab)
			fake.answer = func(argv []string, out io.Writer) int {
				if strings.Join(argv, " ") == suiteArgv(lab.story, "behavior") {
					_, _ = io.WriteString(out, tc.said)
					return 1
				}
				return pass(argv, out)
			}
			lab.moveStory(integration)
			lab.lookOnce()
			job, _ := lab.stateJob()
			if job.Outcome != closeout.OutcomeSentBack || job.Thread == "" || !strings.HasSuffix(job.StateSteps[1].Reason, tc.reason) {
				t.Fatalf("the state job: %+v", job)
			}
			th, err := threads.Get(lab.repo, job.Thread)
			if err != nil {
				t.Fatal(err)
			}
			if tc.said == "" {
				if strings.Contains(th.Body, "The last lines it printed") {
					t.Errorf("the thread quotes a suite that printed nothing:\n%s", th.Body)
				}
				return
			}
			quotes(t, th.Body, tc.said)
			st, err := lab.repo.Get(lab.story)
			if err != nil {
				t.Fatal(err)
			}
			if err := mdlint.Guard(lab.repo.Root, st.Path, "", st.Marshal()); err != nil {
				t.Errorf("the story with the send back's note: %v", err)
			}
		})
	}
}

// I-0614: the kluster pass's threads on a failed deploy, teardown, and
// promotion quote the error, whatever it says, in words the project's
// markdown lint passes.
func TestTheKlusterPassQuotesAnErrorTheLintRefuses(t *testing.T) {
	refused := errors.New(unlintable)
	for _, tc := range []struct {
		name string
		fail func(lab *klusterLab) (on, title, said string)
	}{
		{"deploy", func(lab *klusterLab) (string, string, string) {
			story := lab.inReview("Broken", klHeadA)
			ns, _ := kluster.StoryNamespace(story)
			err := &kluster.StepError{Namespace: ns, Step: kluster.StepDeploy, ExitCode: 3, Err: refused}
			lab.kluster.fail = func(string, string) error { return err }
			lab.round()
			return story, klusterFailureTitle(story), err.Error()
		}},
		{"teardown", func(lab *klusterLab) (string, string, string) {
			story := lab.inReview("Stuck", klHeadA)
			lab.round()
			ns, _ := kluster.StoryNamespace(story)
			err := &kluster.StepError{Namespace: ns, Step: kluster.StepTeardown, ExitCode: 2, Err: refused}
			lab.kluster.teardownErr = err
			lab.move(story, workitem.InProgress)
			lab.move(story, workitem.Ready)
			lab.round()
			return story, teardownFailureTitle(story), err.Error()
		}},
		{"promotion", func(lab *klusterLab) (string, string, string) {
			story := lab.inReview("First", klHeadA)
			lab.round()
			err := &kluster.StepError{Namespace: "t", Step: kluster.StepDeploy, ExitCode: 4, Err: refused}
			lab.kluster.promoteErr = err
			lab.accept(story)
			lab.round()
			return manifest.File, promoteFailureTitle(), err.Error()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			lintProject(t, lab.root)
			on, title, said := tc.fail(lab)
			ths := lab.titled(on, title)
			if len(ths) != 1 {
				t.Fatalf("threads on %s after the failure: %d, want 1", on, len(ths))
			}
			quotes(t, ths[0].Body, said)
		})
	}
}

// I-0614: the forge pass's thread on a failed push quotes git's words,
// whatever they are, in words the project's markdown lint passes.
func TestAFailedPushQuotesWordsTheLintRefuses(t *testing.T) {
	git := &fakeGit{local: "b", pushErr: errors.New(unlintable)}
	lab := newForgeLab(t, "pull-request", git)
	lintProject(t, lab.root)
	st := lab.look()
	ths := lab.threadsOn()
	if st.Outcome != ForgeFailed || !strings.Contains(st.Reason, "** ! the rule") || len(ths) != 1 || st.Thread != ths[0].ID {
		t.Fatalf("the failed push: %+v, threads %d", st, len(ths))
	}
	quotes(t, ths[0].Body, st.Reason)
}

// I-0614, ADR-0428 §4: a close-out that git kept from staging tells the
// story's agent git's words, whatever they are, on the thread of the rebase's
// stop, in words the project's markdown lint passes.
func TestCloseOutContinuesQuotesGitsWordsTheLintRefuses(t *testing.T) {
	t.Parallel()
	lab := closeOutContinuesLab(t, true)
	run := lab.pass.run
	lab.pass.run = func(ctx context.Context, dir string, env []string, out io.Writer, argv []string) (int, error) {
		if argv[0] == "git" && slices.Contains(argv, "--literal-pathspecs") {
			_, _ = io.WriteString(out, unlintable)
			return 128, nil
		}
		return run(ctx, dir, env, out, argv)
	}
	lab.stop(staysInReviewNotes)
	lintProject(t, lab.repo.Root)
	writeIn(t, lab.worktree, staysInReviewNotes, "settled\n")
	job, _ := lab.closesOut()
	quotes(t, lab.waits(job), unlintable)
}

// quotedOutput keeps a program's first ten lines, says that it cut the rest,
// and ends its block with a line end; a program that said nothing gives an
// empty block.
func TestQuotedOutputKeepsTenLines(t *testing.T) {
	t.Parallel()
	ten := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10"
	for said, want := range map[string]string{
		"":                 "```text\n```\n",
		"one\r\n":          "```text\none\n```\n",
		ten:                "```text\n" + ten + "\n```\n",
		ten + "\n11\n12\n": "```text\n" + ten + "\n...\n```\n",
	} {
		if got := quotedOutput(said); got != want {
			t.Errorf("quotedOutput(%q) = %q, want %q", said, got, want)
		}
	}
}

// The other threads flai serve writes with a program's words in them, a
// manual tier's failed run, Claude Code's failed check, and the curator's
// usage limit, quote them in one block too, and the lint takes each.
func TestTheOtherNoticesQuoteAProgramsWords(t *testing.T) {
	t.Parallel()
	failed := tierrun.Record{Result: verify.Result{Tiers: []verify.TierResult{{Name: "gateway", State: verify.Failed, Findings: []verify.Finding{
		{Name: "TestOne", Message: "** !\tsee https://example.com/rule  "}, {Name: "TestTwo", Message: "second"},
	}, Omitted: 4}}}}
	limited := &AgentRun{Started: "2027-01-01T00:00:00Z", Why: "ended on a usage limit", Log: "`curate.log`"}
	for name, tc := range map[string]struct{ text, said string }{
		"a manual tier's run": {tierThreadText("gateway", "daily", failed), "TestOne: ** !\tsee https://example.com/rule  \nTestTwo: second"},
		"the curator's limit": {curateLimitText(limited, unlintable), unlintable},
	} {
		repo := newVerifyLab(t, true).repo
		lintProject(t, repo.Root)
		if _, err := threads.New(repo, threads.NewOptions{Title: name, On: manifest.File, Author: forgeAuthor, Text: tc.text, Now: time.Now()}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		quotes(t, tc.text, tc.said)
	}
	if text := tierThreadText("gateway", "daily", failed); !strings.Contains(text, "\n\nAnd 4 more.\n\n") {
		t.Errorf("the tier's thread does not count the rest:\n%s", text)
	}
}

func TestAFailedClaudeCodeCheckQuotesWordsTheLintRefuses(t *testing.T) {
	lab := newClaudeLab(t, true)
	repo := lab.serve("harbour", harness.ClaudeCode)
	lintProject(t, repo.Root)
	lab.checker.tell(claudeLabVersion, "claude", "", "", repo.Root, unlintable)
	ths := threadsOf(t, repo)
	if len(ths) != 1 {
		t.Fatalf("%d threads, want one:\n%s", len(ths), lab.logs.String())
	}
	quotes(t, ths[0].Body, unlintable)
}

// A send back is said to be from the state its job ran for, on a thread or
// without one.
func TestASendBackNamesTheStateItLeft(t *testing.T) {
	t.Parallel()
	for state, want := range map[string]string{"": "from review", "review": "from review", "validate": "from validate"} {
		if got := sentBackSaid(&harness.SentBack{State: state, Thread: "TH-0001"}); got != "flai having sent it back "+want {
			t.Errorf("state %q: %q, want it %s", state, got, want)
		}
	}
	for by, want := range map[string]string{"": "for a reply", "alex": "for alex's reply", threads.Delegate: "for the delegate's decision"} {
		if got := sentBackSaid(&harness.SentBack{Replied: true, Reply: by, Thread: "TH-0001"}); got != want {
			t.Errorf("a reply by %q: %q, want %q", by, got, want)
		}
	}
}
