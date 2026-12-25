//go:build !windows

package serve

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/agentimage"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// checksLab is a project's checks runs, kept in a main checkout of the
// test's own, and a story's worktree in it.
func checksLab(t *testing.T) (dir Checks, worktree string) {
	t.Helper()
	root := t.TempDir()
	dir = ChecksOf(root)
	worktree = filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, worktree
}

func nowFixed() time.Time { return time.Date(2026, 9, 22, 12, 0, 0, 0, time.UTC) }

func TestRunChecksStopsAtTheFirstFailure(t *testing.T) {
	dir, worktree := checksLab(t)
	marker := filepath.Join(worktree, "second-ran")
	cfg := ChecksConfig{
		Commands: []manifest.NamedCommand{
			{Name: "one", Command: []string{"sh", "-c", "exit 1"}},
			{Name: "two", Command: []string{"sh", "-c", "touch " + marker}},
		},
		Timeout: time.Minute,
	}
	run, err := dir.Run("S-0001", worktree, cfg, nowFixed)
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != "failed" || len(run.Steps) != 1 || run.Steps[0].Name != "one" {
		t.Fatalf("run: %+v", run)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("the second check ran after the first failed")
	}
}

func TestRunChecksSubstitutesStoryAndRootAndRunsInTheWorktree(t *testing.T) {
	dir, worktree := checksLab(t)
	out := filepath.Join(worktree, "out.txt")
	cfg := ChecksConfig{
		Commands: []manifest.NamedCommand{
			{Name: "one", Command: []string{"sh", "-c", "pwd -P > " + out + "; echo {story} >> " + out + "; echo {root} >> " + out}},
		},
		Timeout: time.Minute,
	}
	run, err := dir.Run("S-0002", worktree, cfg, nowFixed)
	if err != nil || run.Outcome != "passed" {
		t.Fatalf("run: %+v %v", run, err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(worktree)
	if err != nil {
		t.Fatal(err)
	}
	want := resolved + "\nS-0002\n" + worktree + "\n"
	if string(data) != want {
		t.Errorf("substitution: got %q, want %q", data, want)
	}
}

func TestRunChecksRefusesWithoutAWorktree(t *testing.T) {
	dir, _ := checksLab(t)
	cfg := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "one", Command: []string{"true"}}}, Timeout: time.Minute}
	_, err := dir.Run("S-0003", filepath.Join(t.TempDir(), "nope"), cfg, nowFixed)
	if err == nil {
		t.Fatal("expected a refusal")
	}
	if !strings.Contains(err.Error(), "no worktree") || !strings.Contains(err.Error(), "flai stream open S-0003") {
		t.Errorf("wording: %v", err)
	}
}

// S-1043 criterion 3 (rows B64, B65): a checks run for a story with no
// worktree, and the reading of its checks there under the host's override,
// are refused carrying the operator's Open the narrative, their words
// keeping flai stream open for the story's agent.
func TestChecksRunAsAndManifestAtWithoutAWorktreeCarryOpenTheNarrative(t *testing.T) {
	dir, _ := checksLab(t)
	nope := filepath.Join(t.TempDir(), "nope")
	open := []actions.Action{actions.OpenNarrative("S-0003")}
	cfg := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "one", Command: []string{"true"}}}, Timeout: time.Minute}
	_, err := dir.RunAs(context.Background(), "alex", "S-0003", nope, cfg, nil, nil, nowFixed)
	if err == nil || !strings.Contains(err.Error(), "flai stream open S-0003") {
		t.Fatalf("a run with no worktree: %v, want a refusal naming flai stream open", err)
	}
	if got := carriedActions(err); !reflect.DeepEqual(got, open) {
		t.Errorf("the run's refusal carries %+v, want %+v", got, open)
	}

	_, err = ChecksConfig{Override: &config.ProjectChecks{}}.At(execx.System{}, ChecksAt{Story: "S-0003", Worktree: nope})
	if err == nil || !strings.Contains(err.Error(), "has no worktree") || !strings.Contains(err.Error(), "flai stream open S-0003") {
		t.Fatalf("checks read with no worktree: %v, want a refusal naming flai stream open", err)
	}
	if got := carriedActions(err); !reflect.DeepEqual(got, open) {
		t.Errorf("the read's refusal carries %+v, want %+v", got, open)
	}
}

// One run per story at a time (S-0082's third acceptance criterion): a
// second run for the same story is refused, not queued and not replaced,
// while the first is still active.
func TestRunChecksRefusesASecondRunWhileOneIsActive(t *testing.T) {
	dir, worktree := checksLab(t)
	releaseFile := filepath.Join(worktree, "release")
	cfg := ChecksConfig{
		Commands: []manifest.NamedCommand{
			{Name: "one", Command: []string{"sh", "-c", "while [ ! -f " + releaseFile + " ]; do sleep 0.05; done"}},
		},
		Timeout: time.Minute,
	}
	done := make(chan ChecksRun, 1)
	go func() {
		run, err := dir.Run("S-0007", worktree, cfg, time.Now)
		if err != nil {
			t.Error(err)
		}
		done <- run
	}()
	waitForRunning(t, dir, "S-0007")

	if _, err := dir.Run("S-0007", worktree, cfg, time.Now); err == nil {
		t.Error("a second run for the same story should be refused")
	} else if !strings.Contains(err.Error(), "already active") {
		t.Errorf("wording: %v", err)
	}

	if err := os.WriteFile(releaseFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if run := <-done; run.Outcome != "passed" {
		t.Errorf("the first run: %+v", run)
	}
}

// I-0458: a run is active between checks and while it waits for its image,
// when its state names no check's PID but its owner, the flai process that
// runs it, is alive; a second run of the story is refused then too. A state
// that says running for an owner that died does not refuse a new run.
func TestRunChecksRefusesASecondRunWhileTheFirstIsBetweenChecks(t *testing.T) {
	dir, worktree := checksLab(t)
	cfg := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "one", Command: []string{"true"}}}, Timeout: time.Minute}

	between := ChecksRun{Story: "S-0007", Running: true, Owner: os.Getpid(), Started: nowFixed().Format(time.RFC3339)}
	if err := dir.writeState(between); err != nil {
		t.Fatal(err)
	}
	_, err := dir.Run("S-0007", worktree, cfg, nowFixed)
	if err == nil {
		t.Fatal("a second run while the first is between checks should be refused")
	}
	if want := fmt.Sprintf("already active (pid %d)", os.Getpid()); !strings.Contains(err.Error(), want) {
		t.Errorf("wording: %v, want it to name %q", err, want)
	}
	if run, _ := dir.State("S-0007"); run.Outcome != "" || !run.Running {
		t.Errorf("the refusal changed the first run's state: %+v", run)
	}

	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Skip("cannot run true: ", err)
	}
	stale := ChecksRun{Story: "S-0007", Running: true, Owner: gone.ProcessState.Pid(), Started: nowFixed().Format(time.RFC3339)}
	if err := dir.writeState(stale); err != nil {
		t.Fatal(err)
	}
	run, err := dir.Run("S-0007", worktree, cfg, nowFixed)
	if err != nil {
		t.Fatalf("a run whose owner died should not refuse a new one: %v", err)
	}
	if run.Outcome != "passed" {
		t.Errorf("the new run: %+v", run)
	}
}

// S-0884 criteria 1 and 2: two projects one flai serve serves, each with a
// story S-0007, run their checks at once, each kept under its own main
// checkout's .flai-cache/checks; neither refuses the other's run as one
// already active, a cancel in one stops its run alone, and nothing is
// written under the home folder that holds flai serve's own. Before S-0884
// both runs shared ~/.flai/serve/checks/S-0007.json, so the second was
// refused and a cancel reached whichever ran.
func TestTwoProjectsRunCancelAndReadTheirOwnChecksOfTheSameStory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	const story = "S-0007"
	type project struct {
		name     string
		checks   Checks
		worktree string
		done     chan ChecksRun
	}
	var projects []*project
	for _, name := range []string{"alpha", "beta"} {
		checks, worktree := checksLab(t)
		projects = append(projects, &project{name: name, checks: checks, worktree: worktree, done: make(chan ChecksRun, 1)})
	}
	for _, p := range projects {
		release := filepath.Join(p.worktree, "release")
		cfg := ChecksConfig{
			Commands: []manifest.NamedCommand{{Name: "wait", Command: []string{"sh", "-c", "echo " + p.name + "; while [ ! -f " + release + " ]; do sleep 0.05; done"}}},
			Timeout:  time.Minute,
		}
		go func() {
			run, err := p.checks.Run(story, p.worktree, cfg, time.Now)
			if err != nil {
				t.Errorf("%s's run: %v", p.name, err)
			}
			p.done <- run
		}()
		waitForRunning(t, p.checks, story)
	}
	alpha, beta := projects[0], projects[1]

	for _, p := range projects {
		run, _ := p.checks.State(story)
		dir := filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(p.worktree))), ".flai-cache", "checks")
		if p.checks.Dir() != dir || filepath.Dir(run.Log) != dir {
			t.Errorf("%s's checks folder %s and log %s, want both in %s", p.name, p.checks.Dir(), run.Log, dir)
		}
		if _, err := os.Stat(filepath.Join(dir, story+".json")); err != nil {
			t.Errorf("%s's state is not in its own checks folder: %v", p.name, err)
		}
	}

	if err := alpha.checks.Cancel(story, 10*time.Second, func(d time.Duration) { time.Sleep(d) }); err != nil {
		t.Fatal(err)
	}
	if run := <-alpha.done; run.Outcome != "cancelled" {
		t.Errorf("alpha's run after its cancel: %+v", run)
	}
	if run, ok := beta.checks.State(story); !ok || !run.Running || !Alive(run.PID) {
		t.Fatalf("beta's run after alpha's cancel = %+v, want it still running", run)
	}
	if err := os.WriteFile(filepath.Join(beta.worktree, "release"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if run := <-beta.done; run.Outcome != "passed" {
		t.Errorf("beta's run: %+v", run)
	}

	for _, p := range projects {
		run, _ := p.checks.State(story)
		log, err := os.ReadFile(run.Log)
		if err != nil || !strings.Contains(string(log), p.name) {
			t.Errorf("%s's log %s does not hold its own check's output (%v):\n%s", p.name, run.Log, err, log)
		}
		if other := projects[1-slices.Index(projects, p)].name; strings.Contains(string(log), other) {
			t.Errorf("%s's log holds %s's output:\n%s", p.name, other, log)
		}
	}
	if left, err := os.ReadDir(home); err != nil || len(left) != 0 {
		t.Errorf("the home folder holds %v (%v), want nothing of a checks run there", left, err)
	}
}

func waitForRunning(t *testing.T, dir Checks, story string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if run, ok := dir.State(story); ok && run.Running && run.PID != 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s never started running", story)
}

func TestRunChecksTimesOutAndLeavesNothingRunning(t *testing.T) {
	dir, worktree := checksLab(t)
	cfg := ChecksConfig{
		Commands: []manifest.NamedCommand{{Name: "slow", Command: []string{"sleep", "30"}}},
		Timeout:  300 * time.Millisecond,
	}
	start := time.Now()
	run, err := dir.Run("S-0004", worktree, cfg, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != "timed-out" {
		t.Fatalf("outcome: %+v", run)
	}
	if elapsed := time.Since(start); elapsed > 6*time.Second {
		t.Errorf("took too long to actually stop: %s", elapsed)
	}
}

func TestCancelChecksStopsARunningProcessAndWhatItSpawned(t *testing.T) {
	dir, worktree := checksLab(t)
	pidFile := filepath.Join(worktree, "child.pid")
	cfg := ChecksConfig{
		Commands: []manifest.NamedCommand{
			{Name: "parent", Command: []string{"sh", "-c", "sleep 30 & echo $! > " + pidFile + "; wait"}},
		},
		Timeout: time.Minute,
	}
	done := make(chan ChecksRun, 1)
	go func() {
		run, err := dir.Run("S-0005", worktree, cfg, time.Now)
		if err != nil {
			t.Error(err)
		}
		done <- run
	}()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(pidFile); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	pidData, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("the child never started: %v", err)
	}
	childPID := parsePID(t, pidData)

	if err := dir.Cancel("S-0005", 5*time.Second, func(d time.Duration) { time.Sleep(d) }); err != nil {
		t.Fatal(err)
	}
	run := <-done
	if run.Outcome != "cancelled" {
		t.Errorf("outcome: %+v", run)
	}
	if Alive(childPID) {
		t.Error("the grandchild (sleep) it spawned is still running; group-kill did not reach it")
	}
}

func TestCancelChecksRefusesWhenNothingIsRunning(t *testing.T) {
	dir, _ := checksLab(t)
	if err := dir.Cancel("S-0006", time.Second, func(time.Duration) {}); err == nil {
		t.Fatal("expected a refusal")
	}
}

// A project's own list and the manifest's are each answered whole and in
// order, never merged, and as copies a run may not
// change the manifest or the configuration through.
func TestResolveProjectChecksAnswersOneWholeListAsACopy(t *testing.T) {
	t.Parallel()
	const root = "/srv/one"
	man := manifest.Manifest{Checks: []manifest.NamedCommand{
		{Name: "lint", Command: []string{"make", "lint"}},
		{Name: "test", Command: []string{"make", "test", "{story}"}},
	}}
	got := ResolveProjectChecks(config.ChecksConfig{}, root, man)
	if len(got.Commands) != 2 || got.Commands[0].Name != "lint" || got.Commands[1].Name != "test" || got.Commands[1].Command[2] != "{story}" {
		t.Fatalf("the manifest's list, whole and in order: %+v", got.Commands)
	}
	got.Commands[1].Command[0] = "changed"
	if man.Checks[1].Command[0] != "make" {
		t.Error("the resolved manifest commands are copies, not the manifest's own")
	}

	own := config.ChecksConfig{
		Commands: []config.NamedCommand{{Name: "host", Command: []string{"true"}}},
		Projects: map[string]config.ProjectChecks{root: {Commands: []config.NamedCommand{{Name: "own", Command: []string{"true"}}}}},
	}
	got = ResolveProjectChecks(own, root, man)
	if len(got.Commands) != 1 || got.Commands[0].Name != "own" {
		t.Errorf("the project's own list alone, merged with neither the host-wide nor the manifest's: %+v", got.Commands)
	}
	got.Commands[0].Command[0] = "changed"
	if own.Projects[root].Commands[0].Command[0] != "true" {
		t.Error("the resolved commands of the project's own are copies, not the configuration's own")
	}
}

// ADR-0341 §1, §2, §4: a project's commands are its own entry's, else its
// manifest's, never a merge; its timeout, field by field, its own, else its
// manifest's, else 15. The host-wide list and timeout are never read.
func TestResolveProjectChecksNamesEachSource(t *testing.T) {
	t.Parallel()
	named := func(name string) []config.NamedCommand {
		return []config.NamedCommand{{Name: name, Command: []string{"true"}}}
	}
	const one, two = "/srv/one", "/srv/two"
	man := manifest.Manifest{Checks: []manifest.NamedCommand{{Name: "manifest", Command: []string{"true"}}}, ChecksTimeoutMinutes: 40}
	cases := []struct {
		name             string
		cfg              config.ChecksConfig
		m                manifest.Manifest
		wantName, source string
		wantTimeout      int
		timeoutFrom      string
		wantNoCommands   bool
	}{
		{name: "nothing named anywhere", wantNoCommands: true, wantTimeout: 15, timeoutFrom: ChecksFromDefault},
		{name: "the manifest's alone", m: man, wantName: "manifest", source: ChecksFromManifest, wantTimeout: 40, timeoutFrom: ChecksFromManifest},
		{name: "the host-wide list and timeout are never read over the manifest's",
			cfg: config.ChecksConfig{Commands: named("host"), TimeoutMinutes: 25}, m: man,
			wantName: "manifest", source: ChecksFromManifest, wantTimeout: 40, timeoutFrom: ChecksFromManifest},
		{name: "the host-wide timeout is never read when the manifest sets none",
			cfg: config.ChecksConfig{TimeoutMinutes: 25}, m: manifest.Manifest{Checks: man.Checks},
			wantName: "manifest", source: ChecksFromManifest, wantTimeout: 15, timeoutFrom: ChecksFromDefault},
		{name: "the host-wide list is never read when nothing else is named",
			cfg: config.ChecksConfig{Commands: named("host"), TimeoutMinutes: 25}, m: manifest.Manifest{},
			wantNoCommands: true, wantTimeout: 15, timeoutFrom: ChecksFromDefault},
		{name: "the project's own over both",
			cfg: config.ChecksConfig{Commands: named("host"), TimeoutMinutes: 25, Projects: map[string]config.ProjectChecks{one: {Commands: named("own"), TimeoutMinutes: 60}}}, m: man,
			wantName: "own", source: ChecksFromProject, wantTimeout: 60, timeoutFrom: ChecksFromProject},
		{name: "the project's own timeout alone leaves the commands to the next place",
			cfg: config.ChecksConfig{Projects: map[string]config.ProjectChecks{one: {TimeoutMinutes: 60}}}, m: man,
			wantName: "manifest", source: ChecksFromManifest, wantTimeout: 60, timeoutFrom: ChecksFromProject},
		{name: "the project's own commands alone leave the timeout to the next place",
			cfg: config.ChecksConfig{Projects: map[string]config.ProjectChecks{one: {Commands: named("own")}}}, m: man,
			wantName: "own", source: ChecksFromProject, wantTimeout: 40, timeoutFrom: ChecksFromManifest},
		{name: "another project's entry is never read",
			cfg: config.ChecksConfig{Projects: map[string]config.ProjectChecks{two: {Commands: named("two"), TimeoutMinutes: 5}}}, m: man,
			wantName: "manifest", source: ChecksFromManifest, wantTimeout: 40, timeoutFrom: ChecksFromManifest},
	}
	for _, c := range cases {
		got := ResolveProjectChecks(c.cfg, one, c.m)
		if c.wantNoCommands {
			if got.Commands != nil || got.Source != "" {
				t.Errorf("%s: commands %+v from %q, want none", c.name, got.Commands, got.Source)
			}
		} else if len(got.Commands) != 1 || got.Commands[0].Name != c.wantName || got.Source != c.source {
			t.Errorf("%s: commands %+v from %q, want %s from %q", c.name, got.Commands, got.Source, c.wantName, c.source)
		}
		if got.TimeoutMinutes != c.wantTimeout || got.TimeoutFrom != c.timeoutFrom || got.Timeout() != time.Duration(c.wantTimeout)*time.Minute {
			t.Errorf("%s: timeout %d from %q, want %d from %q", c.name, got.TimeoutMinutes, got.TimeoutFrom, c.wantTimeout, c.timeoutFrom)
		}
	}

	// two projects, each with its own entry, resolve apart
	cfg := config.ChecksConfig{Projects: map[string]config.ProjectChecks{
		one: {Commands: named("one"), TimeoutMinutes: 10},
		two: {Commands: named("two"), TimeoutMinutes: 20},
	}}
	a, b := ResolveProjectChecks(cfg, one, man), ResolveProjectChecks(cfg, two, man)
	if a.Commands[0].Name != "one" || a.TimeoutMinutes != 10 || b.Commands[0].Name != "two" || b.TimeoutMinutes != 20 {
		t.Errorf("two projects: %+v and %+v", a, b)
	}
	a.Commands[0].Command[0] = "changed"
	if cfg.Projects[one].Commands[0].Command[0] != "true" {
		t.Error("the resolved commands are copies, not the configuration's own")
	}
}

// ADR-0341 §4: while the host holds a host-wide list, the refusal names the
// list, the timeout, and the two commands that settle it; with none held
// there is none.
func TestHostWideRefusalNamesTheListAndTheCommands(t *testing.T) {
	t.Parallel()
	if got := (config.ChecksConfig{}).HostWideRefusal(); got != "" {
		t.Errorf("nothing held: %q", got)
	}
	own := config.ChecksConfig{Projects: map[string]config.ProjectChecks{"/srv/one": {Commands: []config.NamedCommand{{Name: "own", Command: []string{"true"}}}, TimeoutMinutes: 5}}}
	if got := own.HostWideRefusal(); got != "" {
		t.Errorf("a project's own entry is no host-wide list: %q", got)
	}
	held := own
	held.Commands = []config.NamedCommand{{Name: "golden", Command: []string{"true"}}, {Name: "lint", Command: []string{"true"}}}
	held.TimeoutMinutes = 25
	got := held.HostWideRefusal()
	for _, want := range []string{"checks.commands: golden, lint", "checks.timeout_minutes: 25", "every checks run on this host is refused",
		"flai serve checks move --to <root> [--to <root> ...]", "flai serve checks clear --host-wide"} {
		if !strings.Contains(got, want) {
			t.Errorf("the refusal names %q: %s", want, got)
		}
	}
	if got := (config.ChecksConfig{TimeoutMinutes: 25}).HostWideRefusal(); !strings.Contains(got, "checks.timeout_minutes: 25") || strings.Contains(got, "checks.commands") {
		t.Errorf("a host-wide timeout alone is held and named alone: %q", got)
	}
}

// ADR-0341 §4: a run refused for a host-wide list never starts, though the
// project names its own commands.
func TestRunChecksRefusesWhileTheHostHoldsAHostWideList(t *testing.T) {
	t.Parallel()
	dir, worktree := checksLab(t)
	marker := filepath.Join(worktree, "ran")
	refusal := (config.ChecksConfig{Commands: []config.NamedCommand{{Name: "golden", Command: []string{"true"}}}}).HostWideRefusal()
	cfg := ChecksConfig{Enabled: true, Commands: []manifest.NamedCommand{{Name: "own", Command: []string{"touch", marker}}}, Timeout: time.Minute, Refused: refusal}
	_, err := dir.Run("S-0001", worktree, cfg, nowFixed)
	if err == nil || err.Error() != refusal {
		t.Fatalf("refused with the host-wide refusal: %v", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Error("the project's own command ran")
	}
	if _, ok := dir.State("S-0001"); ok {
		t.Error("a refused run keeps no state")
	}

	// the kluster pass and the review pass refuse with it too, before they
	// say no checks are named
	for _, c := range []ChecksConfig{cfg, {Enabled: true, Refused: refusal}} {
		o := Options{Checks: func(*workitem.Repo) (ChecksConfig, error) { return c, nil }}
		if got, why := checksConfigOf(o, nil, "S-0001", ""); why != refusal || got.Commands != nil {
			t.Errorf("checksConfigOf with %+v: %+v %q", c, got, why)
		}
	}
	o := Options{Checks: func(*workitem.Repo) (ChecksConfig, error) { return ChecksConfig{Refused: refusal}, nil }}
	if _, why := checksConfigOf(o, nil, "S-0001", ""); !strings.Contains(why, "checks host action is off") {
		t.Errorf("the action off is said first: %q", why)
	}
}

func parsePID(t *testing.T, data []byte) int {
	t.Helper()
	n, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatalf("not a pid: %q", data)
	}
	return n
}

func TestRunChecksWithGivesEachCheckTheEnvironment(t *testing.T) {
	t.Setenv("FLAI_KLUSTER_NAMESPACE", "")
	dir, worktree := checksLab(t)
	out := filepath.Join(worktree, "ns.txt")
	cfg := ChecksConfig{
		Commands: []manifest.NamedCommand{{Name: "ns", Command: []string{"sh", "-c", `printf %s "$FLAI_KLUSTER_NAMESPACE" > ` + out}}},
		Timeout:  time.Minute,
	}
	run, err := dir.RunWith(t.Context(), "S-0003", worktree, cfg, []string{"FLAI_KLUSTER_NAMESPACE=s-0003"}, nowFixed)
	if err != nil || run.Outcome != "passed" {
		t.Fatalf("run: %+v %v", run, err)
	}
	if data, _ := os.ReadFile(out); string(data) != "s-0003" {
		t.Errorf("the check saw FLAI_KLUSTER_NAMESPACE %q, want s-0003", data)
	}
	if log, _ := os.ReadFile(run.Log); !strings.Contains(string(log), "against the kluster namespace s-0003") {
		t.Errorf("the run's log does not name the namespace:\n%s", log)
	}

	run, err = dir.Run("S-0004", worktree, cfg, nowFixed)
	if err != nil || run.Outcome != "passed" {
		t.Fatalf("run: %+v %v", run, err)
	}
	if data, _ := os.ReadFile(out); string(data) != "" {
		t.Errorf("a run with no environment added saw FLAI_KLUSTER_NAMESPACE %q", data)
	}
}

// ADR-0292 §6: a run keeps who asked for it, and the namespace and commit
// its variables name, in the story's checks status, where the next story
// reads it; a run from a shell names no asker, and one with no namespace
// names none.
func TestRunChecksAsKeepsWhoAskedTheNamespaceAndTheCommit(t *testing.T) {
	dir, worktree := checksLab(t)
	cfg := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "ok", Command: []string{"true"}}}, Timeout: time.Minute}
	env := []string{"FLAI_KLUSTER_NAMESPACE=s-0005", "FLAI_KLUSTER_COMMIT=" + klHeadA}
	run, err := dir.RunAs(t.Context(), "agent-S-0005", "S-0005", worktree, cfg, env, nil, nowFixed)
	if err != nil || run.AskedBy != "agent-S-0005" || run.Namespace != "s-0005" || run.Commit != klHeadA {
		t.Fatalf("run: %+v %v", run, err)
	}
	kept, ok := dir.State("S-0005")
	if !ok || kept.AskedBy != "agent-S-0005" || kept.Namespace != "s-0005" || kept.Commit != klHeadA || kept.Outcome != "passed" {
		t.Errorf("the checks status = %+v, want who asked, the namespace, and the commit", kept)
	}
	run, err = dir.Run("S-0006", worktree, cfg, nowFixed)
	if err != nil || run.AskedBy != "" || run.Namespace != "" || run.Commit != "" {
		t.Errorf("a run from a shell with no namespace: %+v %v", run, err)
	}
}

// withChecks has the lab's pass run cfg's checks, with flai serve's own
// folder one of the test's own, as flai serve's options name it.
func (lab *klusterLab) withChecks(cfg ChecksConfig) {
	lab.t.Helper()
	lab.withConfig()
	lab.opts.Dir = Dir(lab.t.TempDir())
	lab.opts.Checks = func(*workitem.Repo) (ChecksConfig, error) { return cfg, nil }
	lab.pass = newKlusterPass(lab.opts, Entry{Key: "t", Name: "t", Root: lab.root}, &sync.WaitGroup{})
}

// manifestGit is the lab's git with the two commands a story's checks read
// their manifest with, git show and git rev-parse of a worktree's head,
// answered by read: the system's git, or a test's own answers. git show of
// any other file, the kluster config the block names, the lab's git answers,
// from the main checkout.
type manifestGit struct {
	*klusterHeads
	read func(dir string, args []string) (string, error)
}

func (g manifestGit) Run(dir, name string, args ...string) (string, error) {
	if name == "git" && len(args) > 0 && (args[0] == "show" && strings.HasSuffix(args[len(args)-1], ":system-flow.yaml") || args[0] == "rev-parse" && args[len(args)-1] == "HEAD^{commit}") {
		return g.read(dir, args)
	}
	return g.klusterHeads.Run(dir, name, args...)
}

func (g manifestGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// realGit runs git itself.
func realGit(dir string, args []string) (string, error) {
	return execx.System{}.Run(dir, "git", args...)
}

// withHostChecks has the lab's pass take its checks as flai serve does
// (HostChecks, ADR-0353): the checks host action on for the project, the
// project's own entry own on the host, and each story's commands and timeout
// read from its manifest at the commit its run checks, with read.
func (lab *klusterLab) withHostChecks(own config.ProjectChecks, read func(dir string, args []string) (string, error)) {
	lab.t.Helper()
	lab.withConfig()
	lab.opts.Dir = Dir(lab.t.TempDir())
	cfg := config.Config{HostActions: map[string][]string{hostapi.ActionChecks: {lab.root}}, Checks: config.ChecksConfig{Projects: map[string]config.ProjectChecks{lab.root: own}}}
	lab.opts.Checks = func(repo *workitem.Repo) (ChecksConfig, error) { return HostChecks(cfg, mainCheckout(repo)), nil }
	lab.opts.Git = manifestGit{klusterHeads: lab.git, read: read}
	lab.pass = newKlusterPass(lab.opts, Entry{Key: "t", Name: "t", Root: lab.root}, &sync.WaitGroup{})
}

// withMainChecks adds extra, checks: and checks_timeout_minutes, to the
// manifest of the lab's main checkout.
func (lab *klusterLab) withMainChecks(extra string) {
	lab.t.Helper()
	path := filepath.Join(lab.root, "system-flow.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, extra...), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// commitBranch makes story's worktree a git repository on its branch whose
// one commit holds manifest as system-flow.yaml, makes that commit the
// branch's head, and answers it.
func (lab *klusterLab) commitBranch(story, manifest string) string {
	lab.t.Helper()
	wt := lab.repo.WorktreePath(story)
	runGit(lab.t, wt, "init", "-q", "-b", "story/"+story)
	if err := os.WriteFile(filepath.Join(wt, "system-flow.yaml"), []byte(manifest), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	runGit(lab.t, wt, "add", "system-flow.yaml")
	runGit(lab.t, wt, "commit", "-q", "-m", "the story's checks")
	head := runGit(lab.t, wt, "rev-parse", "HEAD")
	lab.git.set(story, head)
	return head
}

// labManifest is the manifest of a klusterLab's main checkout as
// newKlusterLab writes it, with extra after it.
func labManifest(extra string) string {
	return "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n" + klusterBlock + extra
}

// I-0451, ADR-0353 §1, §6: a story's checks run against its namespace runs
// the checks: its branch names, within the branch's checks_timeout_minutes,
// read with git show at the commit the namespace was deployed at, though
// main names checks of its own; the run's log says where both came from.
// Before ADR-0353 the run took main's checks: and timeout, from the main
// checkout's manifest, and ran the check main names.
func TestAStorysChecksRunTakesTheChecksAndTimeoutOfItsBranch(t *testing.T) {
	if testing.Short() {
		t.Skip("needs git")
	}
	lab := newKlusterLab(t, klusterBlock)
	mainRan, branchRan := filepath.Join(t.TempDir(), "main-ran"), filepath.Join(t.TempDir(), "branch-ran")
	lab.withMainChecks("checks:\n  - name: main\n    command: [touch, " + mainRan + "]\nchecks_timeout_minutes: 3\n")
	story := lab.inReview("Branch checks", klHeadA)
	head := lab.commitBranch(story, labManifest("checks:\n  - name: branch\n    command: [touch, "+branchRan+"]\nchecks_timeout_minutes: 7\n"))
	lab.withHostChecks(config.ProjectChecks{}, realGit)

	cfg, why := checksConfigOf(lab.opts, lab.repo, story, head)
	if why != "" || len(cfg.Commands) != 1 || cfg.Commands[0].Name != "branch" || cfg.Timeout != 7*time.Minute {
		t.Fatalf("the checks of %s at %s: %+v %q, want the branch's check within 7 minutes", story, short(head), cfg, why)
	}
	lab.round()
	run, ok := lab.checks().State(story)
	if !ok || run.Outcome != "passed" || len(run.Steps) != 1 || run.Steps[0].Name != "branch" || run.Commit != head {
		t.Fatalf("the run = %+v, %v; want the branch's check alone, passed, at %s", run, ok, head)
	}
	if _, err := os.Stat(branchRan); err != nil {
		t.Errorf("the branch's check did not run: %v", err)
	}
	if _, err := os.Stat(mainRan); err == nil {
		t.Error("main's check ran")
	}
	want := "the commands from system-flow.yaml at " + short(head) + "; the timeout of 7 minutes from system-flow.yaml at " + short(head)
	if log, _ := os.ReadFile(run.Log); !strings.Contains(string(log), want) {
		t.Errorf("the run's log does not say %q:\n%s", want, log)
	}
}

// manifestsAt answers git show <commit>:system-flow.yaml from data, by
// commit, and git rev-parse of a worktree's head with head, counting each
// call; a commit it does not hold fails as git does.
type manifestsAt struct {
	head  string
	data  map[string]string
	calls int
}

func (g *manifestsAt) read(_ string, args []string) (string, error) {
	g.calls++
	if args[0] == "rev-parse" {
		return g.head, nil
	}
	commit, _ := strings.CutSuffix(args[1], ":system-flow.yaml")
	data, ok := g.data[commit]
	if !ok {
		return "fatal: invalid object name '" + commit + "'.", errors.New("exit status 128")
	}
	return data, nil
}

// ADR-0353 §1 to §4: a story's checks resolve from the host's override for
// the project, else from its manifest at the commit its run checks, never
// from main's, which names a check of its own here; a manifest there that git
// cannot show or that does not parse refuses the run, naming the commit.
func TestAStorysChecksResolveFromTheOverrideElseItsCommitNeverMain(t *testing.T) {
	t.Parallel()
	named := func(name string) []config.NamedCommand {
		return []config.NamedCommand{{Name: name, Command: []string{"true"}}}
	}
	branchChecks := labManifest("checks:\n  - name: branch\n    command: [\"true\"]\nchecks_timeout_minutes: 7\n")
	for _, c := range []struct {
		name     string
		main     string // checks: of main's manifest
		own      config.ProjectChecks
		at       map[string]string
		commit   string
		commands string
		timeout  time.Duration
		from     string
		why      string
	}{
		{name: "the override over the branch", main: "main", own: config.ProjectChecks{Commands: named("host"), TimeoutMinutes: 3}, at: map[string]string{klHeadA: branchChecks}, commit: klHeadA,
			commands: "host", timeout: 3 * time.Minute, from: "the commands from the host's override for the project; the timeout of 3 minutes from the host's override for the project"},
		{name: "the override's commands, the branch's timeout", own: config.ProjectChecks{Commands: named("host")}, at: map[string]string{klHeadA: branchChecks}, commit: klHeadA,
			commands: "host", timeout: 7 * time.Minute, from: "the commands from the host's override for the project; the timeout of 7 minutes from system-flow.yaml at " + short(klHeadA)},
		{name: "a branch with no checks while main names some", main: "main", at: map[string]string{klHeadA: labManifest("")}, commit: klHeadA,
			why: "no checks are named for this project"},
		{name: "a branch that adds checks to a project with none", at: map[string]string{klHeadA: branchChecks}, commit: klHeadA,
			commands: "branch", timeout: 7 * time.Minute, from: "the commands from system-flow.yaml at " + short(klHeadA) + "; the timeout of 7 minutes from system-flow.yaml at " + short(klHeadA)},
		{name: "the worktree's head with no commit yet", main: "main", at: map[string]string{klHeadB: branchChecks},
			commands: "branch", timeout: 7 * time.Minute, from: "the commands from system-flow.yaml at " + short(klHeadB)},
		{name: "the default timeout", own: config.ProjectChecks{Commands: named("host")}, at: map[string]string{klHeadA: labManifest("")}, commit: klHeadA,
			commands: "host", timeout: DefaultChecksTimeout, from: "the timeout of 15 minutes from the default"},
		{name: "a manifest that does not parse", main: "main", at: map[string]string{klHeadA: "checks: [\n"}, commit: klHeadA,
			why: "system-flow.yaml at " + short(klHeadA) + ", on "},
		{name: "a timeout below zero", main: "main", at: map[string]string{klHeadA: labManifest("checks_timeout_minutes: -1\n")}, commit: klHeadA,
			why: "checks_timeout_minutes is -1"},
		{name: "a commit git cannot show", main: "main", commit: klHeadC,
			why: "read system-flow.yaml at " + short(klHeadC) + " with git show " + klHeadC + ":system-flow.yaml"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab := newKlusterLab(t, klusterBlock)
			if c.main != "" {
				lab.withMainChecks("checks:\n  - name: " + c.main + "\n    command: [\"true\"]\n")
			}
			story := lab.inReview("Resolved", klHeadA)
			git := &manifestsAt{head: klHeadB, data: c.at}
			lab.withHostChecks(c.own, git.read)
			repo, err := workitem.Open(lab.root)
			if err != nil {
				t.Fatal(err)
			}
			cfg, why := checksConfigOf(lab.opts, repo, story, c.commit)
			if c.why != "" {
				if !strings.Contains(why, c.why) || cfg.Commands != nil {
					t.Fatalf("refused with %q, %+v; want %q", why, cfg, c.why)
				}
				if c.commit != "" && !strings.Contains(why, short(c.commit)) {
					t.Errorf("the refusal %q does not name the commit %s", why, short(c.commit))
				}
				return
			}
			if why != "" || len(cfg.Commands) != 1 || cfg.Commands[0].Name != c.commands || cfg.Timeout != c.timeout || !strings.Contains(cfg.From, c.from) {
				t.Fatalf("got %+v %q; want %s within %s from %q", cfg, why, c.commands, c.timeout, c.from)
			}
			if len(c.own.Commands) > 0 && c.own.TimeoutMinutes > 0 && git.calls != 0 {
				t.Errorf("an override that names both read the manifest %d times", git.calls)
			}
		})
	}
}

// ADR-0341 §4, ADR-0353 §7: while the host holds a host-wide list, a story's
// checks are refused with it before any manifest is read.
func TestAStorysChecksAreRefusedForAHostWideListBeforeItsManifestIsRead(t *testing.T) {
	t.Parallel()
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Held", klHeadA)
	git := &manifestsAt{head: klHeadA}
	lab.withHostChecks(config.ProjectChecks{}, git.read)
	held := config.Config{HostActions: map[string][]string{hostapi.ActionChecks: {lab.root}}, Checks: config.ChecksConfig{Commands: []config.NamedCommand{{Name: "golden", Command: []string{"true"}}}}}
	lab.opts.Checks = func(repo *workitem.Repo) (ChecksConfig, error) { return HostChecks(held, mainCheckout(repo)), nil }
	if _, why := checksConfigOf(lab.opts, lab.repo, story, klHeadA); why != held.Checks.HostWideRefusal() || git.calls != 0 {
		t.Errorf("refused with %q after %d reads of git; want the host-wide refusal and none", why, git.calls)
	}
}

// ADR-0353 §3: a story in review whose manifest at the commit its namespace
// was deployed at does not parse has its checks refused, naming the commit:
// the job fails at the checks step, and the story is sent back with a thread
// that names it, rather than its checks passed over or main's run.
func TestAReviewsChecksAreRefusedNamingTheCommitWhenItsManifestDoesNotParse(t *testing.T) {
	t.Parallel()
	lab := newKlusterLab(t, klusterBlock)
	mainRan := filepath.Join(t.TempDir(), "main-ran")
	lab.withMainChecks("checks:\n  - name: main\n    command: [touch, " + mainRan + "]\n")
	story := lab.inReview("Unparsed", klHeadA)
	git := &manifestsAt{head: klHeadA, data: map[string]string{klHeadA: "checks: [\n"}}
	lab.withHostChecks(config.ProjectChecks{}, git.read)
	lab.round()
	if got := lab.kluster.deploys(); len(got) != 1 {
		t.Fatalf("deploys = %v, want one", got)
	}
	if _, err := os.Stat(mainRan); err == nil {
		t.Error("main's check ran")
	}
	if run, ok := lab.checks().State(story); ok {
		t.Errorf("a checks run started: %+v", run)
	}
	ths := lab.threadsOn(story)
	if len(ths) != 1 {
		t.Fatalf("threads on %s = %d, want one", story, len(ths))
	}
	if body := ths[0].Body; !strings.Contains(body, "at the checks step") || !strings.Contains(body, "system-flow.yaml at "+short(klHeadA)) {
		t.Errorf("the thread does not name the checks step and the commit:\n%s", body)
	}
}

// checks is the checks runs of the lab's project, kept in its main checkout.
func (lab *klusterLab) checks() Checks { return ChecksOf(lab.root) }

// nsCheck is a check that writes the namespace it sees to a file, and exits
// with exit.
func nsCheck(t *testing.T, exit int) (ChecksConfig, string) {
	out := filepath.Join(t.TempDir(), "ns.txt")
	return ChecksConfig{
		Enabled:  true,
		Commands: []manifest.NamedCommand{{Name: "golden", Command: []string{"sh", "-c", `printf %s "$FLAI_KLUSTER_NAMESPACE" > ` + out + "; exit " + strconv.Itoa(exit)}}},
		Timeout:  time.Minute,
	}, out
}

func TestThePassRunsAStorysChecksAgainstItsNamespaceOnceItsDeployPassed(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, out := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.inReview("Checked", klHeadA)

	lab.round()
	if data, _ := os.ReadFile(out); string(data) != strings.ToLower(story) {
		t.Fatalf("the checks saw the namespace %q, want %q", data, strings.ToLower(story))
	}
	var details []string
	for _, e := range lab.entries() {
		details = append(details, e.Outcome+": "+e.Detail)
	}
	if got := strings.Join(details, "\n"); !strings.Contains(got, "started: checks of "+story) || !strings.Contains(got, "done: checks of "+story) {
		t.Errorf("the journal does not hold the checks run's start and end:\n%s", got)
	}
	run, ok := lab.checks().State(story)
	if !ok || run.Outcome != "passed" {
		t.Fatalf("checks state = %+v, %v; want a passed run", run, ok)
	}
	// S-0884 criterion 4: the run, and the namespace record's checks_log,
	// are the project's, under its main checkout, not flai serve's folder.
	if dir := filepath.Join(lab.root, ".flai-cache", "checks"); filepath.Dir(run.Log) != dir || run.Root != lab.root {
		t.Errorf("the run's log %s and root %s, want the log in %s and the root %s", run.Log, run.Root, dir, lab.root)
	}
	ns, _ := kluster.StoryNamespace(story)
	if r, _, _ := kluster.ReadRecord(lab.root, ns); r.ChecksLog != run.Log {
		t.Errorf("the namespace record's checks log = %q, want the run's %q", r.ChecksLog, run.Log)
	}
	if _, err := os.Stat(filepath.Join(string(lab.opts.Dir), "checks")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("flai serve's folder has a checks folder (%v), want nothing of the run there", err)
	}
}

func TestThePassRunsNoChecksWithChecksOffOrAfterAFailedDeploy(t *testing.T) {
	t.Run("checks off", func(t *testing.T) {
		lab := newKlusterLab(t, klusterBlock)
		cfg, out := nsCheck(t, 0)
		cfg.Enabled = false
		lab.withChecks(cfg)
		lab.inReview("Unchecked", klHeadA)
		lab.round()
		if len(lab.kluster.deploys()) != 1 {
			t.Fatalf("deploys = %v, want one", lab.kluster.deploys())
		}
		if _, err := os.Stat(out); err == nil {
			t.Error("checks ran with the checks host action off")
		}
	})
	t.Run("failed deploy", func(t *testing.T) {
		lab := newKlusterLab(t, klusterBlock)
		cfg, out := nsCheck(t, 0)
		lab.withChecks(cfg)
		lab.kluster.fail = func(string, string) error {
			return &kluster.StepError{Step: "deploy", ExitCode: 1, Err: errors.New("exit status 1")}
		}
		lab.inReview("Broken", klHeadA)
		lab.round()
		if _, err := os.Stat(out); err == nil {
			t.Error("checks ran after a failed deploy")
		}
	})
}

// fakeDockerClient writes a docker client into a folder of its own that
// records its arguments, one a line, in argv beside it, and the value of
// FLAI_KLUSTER_NAMESPACE it was given in env, then runs body.
func fakeDockerClient(t *testing.T, body string) (program, argv, env string) {
	t.Helper()
	bin := t.TempDir()
	program, argv, env = filepath.Join(bin, "docker"), filepath.Join(bin, "argv"), filepath.Join(bin, "env")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argv + "\nprintf '%s\\n' \"$FLAI_KLUSTER_NAMESPACE\" > " + env + "\n" + body + "\n"
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return program, argv, env
}

// reopened is lab's project read again, with the container harness its
// manifest now names.
func reopened(t *testing.T, lab *verifyLab) *workitem.Repo {
	t.Helper()
	repo, err := workitem.Open(lab.repo.Root)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

// stopRecorder is the docker a check's container is stopped through: it
// records each call and runs nothing.
type stopRecorder struct {
	mu    sync.Mutex
	calls [][]string
}

func (r *stopRecorder) Run(_, name string, args ...string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, append([]string{name}, args...))
	return "", nil
}

func (r *stopRecorder) RunInput(dir, name, _ string, args ...string) (string, error) {
	return r.Run(dir, name, args...)
}

func (*stopRecorder) LookPath(name string) (string, error) { return name, nil }

func (r *stopRecorder) said() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.calls)
}

// I-0295, ADR-0274: a check of a story whose agent runs in a container runs
// as docker run in a container from the story's image with the story's
// mounts, its program the entrypoint and the run's environment passed by
// name; nothing of the check runs on the host. Before ADR-0274 the check's
// program ran on the host in the worktree.
func TestAContainerStorysCheckRunsInItsContainerAndNothingOnTheHost(t *testing.T) {
	lab, _ := newContainerLab(t, true)
	in := ChecksContainer(reopened(t, lab), lab.story, AgentConfig{}, imageDocker{has: true})
	if in == nil || in.Err != nil {
		t.Fatalf("the container story's checks have no container: %+v", in)
	}
	program, argvFile, envFile := fakeDockerClient(t, "exit 0")
	in.Host.Program = program
	marker := filepath.Join(lab.worktree, "ran-on-the-host")
	cfg := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "unit", Command: []string{"sh", "-c", "touch " + marker}}}, Timeout: time.Minute}
	dir := ChecksOf(lab.repo.Root)
	run, err := dir.RunIn(context.Background(), lab.story, lab.worktree, cfg, []string{"FLAI_KLUSTER_NAMESPACE=s-0001"}, in, nowFixed)
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != "passed" {
		t.Errorf("the run: %+v", run)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("the check's program ran on the host")
	}
	data, err := os.ReadFile(argvFile)
	if err != nil {
		t.Fatalf("docker was not run: %v", err)
	}
	root := lab.repo.Root
	reg := filepath.Join(root, ".git", "worktrees", lab.story)
	whole := " " + strings.ReplaceAll(strings.TrimSpace(string(data)), "\n", " ") + " "
	for _, want := range []string{
		" run --rm --name flai-check-" + lab.story + "-20260922T120000Z-1 ",
		" -v " + lab.worktree + ":" + lab.worktree + " -w " + lab.worktree + " ",
		" -v " + filepath.Join(root, ".git") + ":" + filepath.Join(root, ".git") + ":ro ",
		" -v " + reg + ":" + reg + " ",
		" -v " + filepath.Join(root, "wip") + ":" + filepath.Join(root, "wip") + ":ro ",
		" -v " + filepath.Join(root, "system-flow.yaml") + ":" + filepath.Join(root, "system-flow.yaml") + ":ro ",
		" -e FLAI_KLUSTER_NAMESPACE ",
		" --entrypoint sh " + harness.DefaultImages[harness.ClaudeCode] + " -c touch " + marker + " ",
	} {
		if !strings.Contains(whole, want) {
			t.Errorf("the check's docker run lacks %q:\n%s", want, whole)
		}
	}
	if strings.Contains(whole, "s-0001") {
		t.Error("a variable's value is in the docker run's arguments")
	}
	if ns, _ := os.ReadFile(envFile); strings.TrimSpace(string(ns)) != "s-0001" {
		t.Errorf("the docker client's FLAI_KLUSTER_NAMESPACE: %q", ns)
	}
}

// ADR-0058, ADR-0274: a cancelled check of a container story stops its
// container by name, beside ending the docker client's process group.
func TestACancelledContainerCheckStopsItsContainerByName(t *testing.T) {
	lab, _ := newContainerLab(t, true)
	in := ChecksContainer(reopened(t, lab), lab.story, AgentConfig{}, imageDocker{has: true})
	if in == nil || in.Err != nil {
		t.Fatalf("the container story's checks have no container: %+v", in)
	}
	program, _, _ := fakeDockerClient(t, "exec sleep 30")
	in.Host.Program = program
	stops := &stopRecorder{}
	in.Docker = stops
	cfg := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "slow", Command: []string{"sleep", "60"}}}, Timeout: time.Minute}
	dir := ChecksOf(lab.repo.Root)
	done := make(chan ChecksRun, 1)
	go func() {
		run, err := dir.RunIn(context.Background(), lab.story, lab.worktree, cfg, nil, in, nowFixed)
		if err != nil {
			t.Error(err)
		}
		done <- run
	}()
	waitForRunning(t, dir, lab.story)
	if err := dir.Cancel(lab.story, 10*time.Second, func(d time.Duration) { time.Sleep(d) }); err != nil {
		t.Fatal(err)
	}
	if run := <-done; run.Outcome != "cancelled" {
		t.Errorf("the run: %+v", run)
	}
	want := []string{program, "stop", "flai-check-" + lab.story + "-20260922T120000Z-1"}
	if calls := stops.said(); len(calls) != 1 || !slices.Equal(calls[0], want) {
		t.Errorf("the stops: %q, want %q", calls, want)
	}
}

// ADR-0274 §5: a container story whose image is not on the host fails its
// check with the fix, and runs nothing on the host.
func TestAContainerStorysCheckWithNoImageFailsAndRunsNothingOnTheHost(t *testing.T) {
	lab, _ := newContainerLab(t, false)
	in := ChecksContainer(reopened(t, lab), lab.story, AgentConfig{}, imageDocker{has: false})
	if in == nil || in.Err == nil {
		t.Fatalf("a story with no image has a container: %+v", in)
	}
	marker := filepath.Join(lab.worktree, "ran-on-the-host")
	cfg := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "unit", Command: []string{"sh", "-c", "touch " + marker}}}, Timeout: time.Minute}
	dir := ChecksOf(lab.repo.Root)
	run, err := dir.RunIn(context.Background(), lab.story, lab.worktree, cfg, nil, in, nowFixed)
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != "failed" {
		t.Errorf("the run: %+v", run)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("the check's program ran on the host")
	}
	if log, _ := os.ReadFile(run.Log); !strings.Contains(string(log), "**Make the image**") {
		t.Errorf("the log does not name the fix:\n%s", log)
	}
}

// A story whose agent runs on a host harness has no container, so its checks
// run on the host, in the worktree, as before.
func TestAHostHarnessStorysChecksHaveNoContainer(t *testing.T) {
	lab := newVerifyLab(t, false)
	if in := ChecksContainer(lab.repo, lab.story, AgentConfig{}, imageDocker{has: true}); in != nil {
		t.Errorf("a host-harness story's checks run in a container: %+v", in)
	}
}

// I-0470, ADR-0372 § 2: the checks of a story whose agent names a harness of
// the project's list resolve it as the story's start does: Sandbox, of type
// container, gives them a container from Sandbox's image, and Claude Code
// (fast), of type claude-code, none. Before S-0995 the checks compared the
// name with container, so a story on Sandbox had its checks run on the host.
func TestAStoryOnANamedHarnessHasAChecksContainerByTheHarnesssType(t *testing.T) {
	lab, _ := newContainerLab(t, true)
	namesHarness(t, lab, "Sandbox")
	in := ChecksContainer(reopened(t, lab), lab.story, sandboxConfig(), imageDocker{has: true})
	if in == nil || in.Err != nil {
		t.Fatalf("the checks of a story on Sandbox have no container: %+v", in)
	}
	if in.Image != sandboxImage || in.Host.Images[harness.ClaudeCode] != sandboxImage {
		t.Errorf("the checks' container runs %q, its host's images %v; want Sandbox's %s", in.Image, in.Host.Images, sandboxImage)
	}
	namesHarness(t, lab, "Claude Code (fast)")
	if in := ChecksContainer(reopened(t, lab), lab.story, sandboxConfig(), imageDocker{has: true}); in != nil {
		t.Errorf("the checks of a story on a harness of type claude-code have a container: %+v", in)
	}
}

// S-0751 criterion 1, ADR-0295 §5: flai serve's checks of a container story
// whose image is missing ask for the image job that makes it rather than
// refuse, wait for it before their first check, and then run in the image it
// made. Before S-0751 the checks failed, naming make agent-images.
func TestAContainerStorysCheckWaitsForTheImageJob(t *testing.T) {
	lab, _ := newContainerLab(t, false)
	made := &atomic.Bool{}
	jobs := verifyImageJobs(t, made, nil)
	program, argvFile, _ := fakeDockerClient(t, "exit 0")
	cfg := AgentConfig{Harnesses: map[string]harness.Host{harness.Container: {Program: program}}}
	in := checksContainerOf(reopened(t, lab), lab.story, cfg, madeDocker{made: made}, jobs, "t")
	if in == nil || in.Err != nil || in.wait == nil {
		t.Fatalf("the checks of a story with no image do not wait for an image job: %+v", in)
	}
	job := in.wait.job
	checks := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "unit", Command: []string{"true"}}}, Timeout: time.Minute}
	dir := ChecksOf(lab.repo.Root)
	run, err := dir.RunIn(context.Background(), lab.story, lab.worktree, checks, nil, in, nowFixed)
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != "passed" || !made.Load() {
		t.Errorf("the run: %+v, image made %v", run, made.Load())
	}
	if _, err := os.Stat(argvFile); err != nil {
		t.Errorf("the check did not run in its container: %v", err)
	}
	log, _ := os.ReadFile(run.Log)
	for _, want := range []string{"waiting for flai serve's image job " + job.ID(), job.Log(), "the image job " + job.ID() + " passed"} {
		if !strings.Contains(string(log), want) {
			t.Errorf("the log lacks %q:\n%s", want, log)
		}
	}
}

// S-0751 criterion 4: checks whose image job fails fail with the job's cause,
// its failing step, and its log, run nothing on the host, and never name make
// agent-images.
func TestAContainerStorysCheckFailsWithTheImageJobsCause(t *testing.T) {
	lab, _ := newContainerLab(t, false)
	step := "build flai-agent-claude-code:dev"
	jobs := verifyImageJobs(t, &atomic.Bool{}, &agentimage.StepError{Step: step, Tries: 1, Said: "no space left on device", Err: errors.New("exit status 1")})
	in := checksContainerOf(reopened(t, lab), lab.story, AgentConfig{}, imageDocker{has: false}, jobs, "t")
	if in == nil || in.wait == nil {
		t.Fatalf("the checks of a story with no image do not wait for an image job: %+v", in)
	}
	job := in.wait.job
	marker := filepath.Join(lab.worktree, "ran-on-the-host")
	checks := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "unit", Command: []string{"sh", "-c", "touch " + marker}}}, Timeout: time.Minute}
	dir := ChecksOf(lab.repo.Root)
	run, err := dir.RunIn(context.Background(), lab.story, lab.worktree, checks, nil, in, nowFixed)
	if err != nil {
		t.Fatal(err)
	}
	if run.Outcome != "failed" {
		t.Errorf("the run: %+v", run)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("the check's program ran on the host")
	}
	log, _ := os.ReadFile(run.Log)
	for _, want := range []string{job.ID(), step, "no space left on device", job.Log(), "**Make the image**", "nothing runs on the host"} {
		if !strings.Contains(string(log), want) {
			t.Errorf("the log lacks %q:\n%s", want, log)
		}
	}
	if strings.Contains(string(log), "make agent-images") {
		t.Errorf("the log names make agent-images:\n%s", log)
	}
}

// I-0362, ADR-0292 §3: a story in review whose agent's deploy passed at a
// commit followed only by wip and design commits, and whose agent's checks
// failed there, gets the checks alone against the namespace as deployed, not
// a deploy, once at that head. Passing, they stand at the deployed commit and
// the gate passes; failing, they send the story back with the checks
// failure thread, as a failed checks run after a review deploy does.
func TestAStoryInReviewWhoseDeployPassedAtTheHeadGetsTheChecksAlone(t *testing.T) {
	const deployed, closeOut = klHeadA, klHeadB
	files := map[string][]string{closeOut: {"wip/agents/S-0001-x.md", "design/issues/I-0001-x.md"}}
	for _, exit := range []int{0, 2} {
		t.Run(fmt.Sprintf("checks exit %d", exit), func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			cfg, out := nsCheck(t, exit)
			lab.withChecks(cfg)
			lab.git.history(files, deployed, closeOut)
			story := lab.inReview("Checked alone", closeOut)
			writeFakeRecord(lab.root, kluster.Record{Story: story, Commit: deployed, Outcome: kluster.OutcomePassed, AskedBy: klAgent,
				ChecksCommit: deployed, ChecksOutcome: kluster.OutcomeFailed, ChecksAskedBy: klAgent})

			lab.round()
			if got := lab.kluster.deploys(); len(got) != 0 {
				t.Fatalf("a story whose deploy passed at its head was deployed again: %v", got)
			}
			if data, _ := os.ReadFile(out); string(data) != strings.ToLower(story) {
				t.Fatalf("the checks saw the namespace %q, want %q: they did not run alone", data, strings.ToLower(story))
			}
			ns, _ := kluster.StoryNamespace(story)
			r, _, _ := kluster.ReadRecord(lab.root, ns)
			want := kluster.OutcomePassed
			if exit != 0 {
				want = kluster.OutcomeFailed
			}
			if r.Commit != deployed || r.ChecksCommit != deployed || r.ChecksOutcome != want || r.ChecksAskedBy != forgeAuthor {
				t.Fatalf("the record = %+v, want the review's checks %s at the deployed commit %s", r, want, short(deployed))
			}
			ok, reason, err := kluster.AcceptGate(lab.git, lab.root, lab.repo.Manifest, story, closeOut, true)
			if err != nil || ok != (exit == 0) {
				t.Fatalf("the gate after the checks run alone: %v %q %v", ok, reason, err)
			}
			ths := lab.titled(story, checksFailureTitle(story))
			if exit == 0 {
				if len(ths) != 0 || lab.status(story) != workitem.Review {
					t.Fatalf("passing checks alone: %d threads, the story %s; want none, in review", len(ths), lab.status(story))
				}
				return
			}
			if len(ths) != 1 || lab.status(story) != workitem.InProgress {
				t.Fatalf("failing checks alone: %d threads, the story %s; want one, sent back to in-progress", len(ths), lab.status(story))
			}
			_ = os.Remove(out)
			lab.round()
			if data, err := os.ReadFile(out); err == nil || len(lab.kluster.deploys()) != 0 {
				t.Fatalf("a look after the send back ran the checks again (%q) or deployed %v", data, lab.kluster.deploys())
			}
		})
	}
}

// ADR-0353 §3: the checks the review runs alone, on a story whose deploy
// passed at its head, are refused when system-flow.yaml at the commit the
// namespace was deployed at does not parse: no check runs, main's neither,
// and the story is sent back with one thread naming the checks step and the
// commit, as after a deploy, rather than left in review with nothing to
// show.
func TestTheReviewsChecksAloneFailNamingTheCommitWhenItsManifestDoesNotParse(t *testing.T) {
	t.Parallel()
	lab := newKlusterLab(t, klusterBlock)
	mainRan := filepath.Join(t.TempDir(), "main-ran")
	lab.withMainChecks("checks:\n  - name: main\n    command: [touch, " + mainRan + "]\n")
	story := lab.inReview("Unparsed alone", klHeadA)
	writeFakeRecord(lab.root, kluster.Record{Story: story, Commit: klHeadA, Outcome: kluster.OutcomePassed, AskedBy: klAgent})
	git := &manifestsAt{head: klHeadA, data: map[string]string{klHeadA: "checks: [\n"}}
	lab.withHostChecks(config.ProjectChecks{}, git.read)
	lab.round()
	if got := lab.kluster.deploys(); len(got) != 0 {
		t.Fatalf("a story whose deploy passed at its head was deployed again: %v", got)
	}
	if _, err := os.Stat(mainRan); err == nil {
		t.Error("main's check ran")
	}
	if run, ok := lab.checks().State(story); ok {
		t.Errorf("a checks run started: %+v", run)
	}
	ths := lab.titled(story, klusterFailureTitle(story))
	if len(ths) != 1 || lab.status(story) != workitem.InProgress {
		t.Fatalf("%d threads titled %q, the story %s; want one, sent back to in-progress", len(ths), klusterFailureTitle(story), lab.status(story))
	}
	if body := ths[0].Body; !strings.Contains(body, "at the checks step") || !strings.Contains(body, short(klHeadA)) {
		t.Errorf("the thread does not name the checks step and the commit:\n%s", body)
	}
}

// I-0362: a checks run alone that the review pass tried at a head is not
// queued again at that head in that state, whatever it ended, and a new head
// is tried again.
func TestTheReviewTriesEachHeadsChecksAloneOnce(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, out := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.inReview("Tried once", klHeadA)
	writeFakeRecord(lab.root, kluster.Record{Story: story, Commit: klHeadA, Outcome: kluster.OutcomePassed, AskedBy: klAgent})
	ns, _ := kluster.StoryNamespace(story)
	if err := writeKlusterTried(lab.root, ns, klusterTried{Story: story, Head: klHeadA, State: workitem.Review, Outcome: kluster.OutcomePassed, At: lab.opts.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	lab.round()
	if _, err := os.ReadFile(out); err == nil || len(lab.kluster.deploys()) != 0 {
		t.Fatalf("a head whose checks alone were tried in review ran again: checks ran %v, deploys %v", err == nil, lab.kluster.deploys())
	}
	lab.git.set(story, klHeadB)
	lab.round()
	if got := strings.Join(lab.kluster.deploys(), ";"); got != "deploy "+story+" "+klHeadB {
		t.Fatalf("a new head with code in it: deploys %q, want one at %s", got, short(klHeadB))
	}
}

// ADR-0335 §1, §5: a checks run under a context like the kluster pass's ends
// interrupted when flai serve's stop, kluster.ErrServeStopped, ends it;
// cancelled when an operator's cancel file ends it; timed-out when its own
// time runs out; and cancelled when any other cancel ends it.
func TestAChecksRunTellsServesStopFromACancelAndATimeout(t *testing.T) {
	for _, c := range []struct {
		name    string
		timeout time.Duration
		end     func(dir Checks, story string, stop context.CancelCauseFunc) error
		want    string
	}{
		{name: "flai serve's stop", timeout: time.Minute, want: kluster.OutcomeInterrupted,
			end: func(_ Checks, _ string, stop context.CancelCauseFunc) error {
				stop(kluster.ErrServeStopped)
				return nil
			}},
		{name: "the cancel file", timeout: time.Minute, want: "cancelled",
			end: func(dir Checks, story string, _ context.CancelCauseFunc) error {
				return dir.Cancel(story, 10*time.Second, func(d time.Duration) { time.Sleep(d) })
			}},
		{name: "another cancel", timeout: time.Minute, want: "cancelled",
			end: func(_ Checks, _ string, stop context.CancelCauseFunc) error { stop(nil); return nil }},
		{name: "its timeout", timeout: 300 * time.Millisecond, want: "timed-out"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, worktree := checksLab(t)
			cfg := ChecksConfig{Commands: []manifest.NamedCommand{{Name: "slow", Command: []string{"sleep", "30"}}}, Timeout: c.timeout}
			ctx, stop := context.WithCancelCause(context.Background())
			defer stop(nil)
			done := make(chan ChecksRun, 1)
			go func() {
				run, err := dir.RunWith(ctx, "S-0009", worktree, cfg, nil, time.Now)
				if err != nil {
					t.Error(err)
				}
				done <- run
			}()
			if c.end != nil {
				waitForRunning(t, dir, "S-0009")
				if err := c.end(dir, "S-0009", stop); err != nil {
					t.Fatal(err)
				}
			}
			if run := <-done; run.Outcome != c.want {
				t.Errorf("the run ended %q, want %q: %+v", run.Outcome, c.want, run)
			}
		})
	}
}
