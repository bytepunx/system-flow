package components

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// TestHelperVite is the fake vite the dev server tests start: the test binary
// run again by the script newFakeVite writes, with FLAI_FAKE_VITE naming
// what it does. Run as a test, it does nothing.
func TestHelperVite(t *testing.T) {
	mode := os.Getenv("FLAI_FAKE_VITE")
	if mode == "" {
		return
	}
	runFakeVite(mode)
}

// runFakeVite behaves as mode says and never returns. Before anything else
// it writes its pid, its arguments after --, and its folder into
// FLAI_FAKE_VITE_DIR, when that is set. It sets HarnessHeader on its answers
// to the token of the config its --config names, as the harness does.
func runFakeVite(mode string) {
	args := os.Args
	if i := slices.Index(args, "--"); i >= 0 {
		args = args[i+1:]
	}
	if dir := os.Getenv("FLAI_FAKE_VITE_DIR"); dir != "" {
		wd, _ := os.Getwd()
		_ = os.WriteFile(filepath.Join(dir, "args"), []byte(strings.Join(args, "\n")), 0o600)
		_ = os.WriteFile(filepath.Join(dir, "cwd"), []byte(wd), 0o600)
		_ = os.WriteFile(filepath.Join(dir, "pid"), []byte(strconv.Itoa(os.Getpid())), 0o600)
	}
	port := ""
	if i := slices.Index(args, "--port"); i >= 0 && i+1 < len(args) {
		port = args[i+1]
	}
	status := http.StatusOK
	switch mode {
	case "sleep", "never-answer":
		fmt.Println("waiting")
		time.Sleep(time.Hour)
		os.Exit(0)
	case "exit-early":
		for i := 1; i <= 25; i++ {
			fmt.Println("line", i)
		}
		fmt.Println()
		fmt.Fprintln(os.Stderr, "boom")
		os.Exit(1)
	case "spawn-child":
		exe, _ := os.Executable()
		child := exec.Command(exe, "-test.run=^TestHelperVite$")
		child.Env = append(os.Environ(), "FLAI_FAKE_VITE=sleep", "FLAI_FAKE_VITE_DIR=")
		if err := child.Start(); err != nil {
			fmt.Fprintln(os.Stderr, "cannot start the child:", err)
			os.Exit(3)
		}
		_ = os.WriteFile(filepath.Join(os.Getenv("FLAI_FAKE_VITE_DIR"), "child"), []byte(strconv.Itoa(child.Process.Pid)), 0o600)
	case "ignore-term":
		signal.Ignore(syscall.SIGTERM)
	case "not-found":
		status = http.StatusNotFound
	}
	token := ""
	if i := slices.Index(args, "--config"); i >= 0 && i+1 < len(args) {
		token = fakeToken(args[i+1])
	}
	// crash-later crashes 300ms after it first answers, so that flai's probe
	// has seen it answer however slowly a loaded host starts it (I-0331).
	var crash sync.Once
	mux := http.NewServeMux()
	mux.HandleFunc("/__flai/components/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set(HarnessHeader, token)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, "harness")
		fmt.Println("answered", status)
		if mode == "crash-later" {
			crash.Do(func() {
				go func() {
					time.Sleep(300 * time.Millisecond)
					fmt.Fprintln(os.Stderr, "crashed")
					os.Exit(2)
				}()
			})
		}
	})
	fmt.Println("VITE ready")
	err := http.ListenAndServe("127.0.0.1:"+port, mux)
	fmt.Fprintln(os.Stderr, "cannot serve:", err)
	os.Exit(1)
}

// fakeToken is the token of the harness config at config, as the fake vite
// reads it; it says on standard error why when it cannot, and answers empty.
func fakeToken(config string) string {
	data, err := os.ReadFile(config)
	if err == nil {
		var opts harnessOptions
		if opts, err = configOptions(string(data)); err == nil {
			return opts.Token
		}
	}
	fmt.Fprintln(os.Stderr, "cannot read the harness token:", err)
	return ""
}

// newFakeVite is the options for a sub-project whose node_modules/.bin/vite
// runs the test binary as TestHelperVite in mode, and the folder the fake
// writes what it was given into. The options' Config is a harness config
// carrying their Token, which the fake answers with. With FLAI_FAKE_VITE_DELAY set, the script
// sleeps that many seconds before it runs the test binary, as a loaded host
// is slow to start it.
func newFakeVite(t *testing.T, mode string) (DevServerOptions, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake vite is a POSIX shell script")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sub := t.TempDir()
	bin := filepath.Join(sub, "node_modules", ".bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	script := fmt.Sprintf("#!/bin/sh\n[ -z \"$FLAI_FAKE_VITE_DELAY\" ] || sleep \"$FLAI_FAKE_VITE_DELAY\"\nexec '%s' '-test.run=^TestHelperVite$' -- \"$@\"\n", exe)
	if err := os.WriteFile(filepath.Join(bin, "vite"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	t.Setenv("FLAI_FAKE_VITE", mode)
	t.Setenv("FLAI_FAKE_VITE_DIR", state)
	token := rand.Text()
	opts, err := json.Marshal(harnessOptions{Token: token})
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(state, HarnessConfig)
	if err := os.WriteFile(config, []byte(harnessConfig(opts)), 0o600); err != nil {
		t.Fatal(err)
	}
	return DevServerOptions{
		Dir:     sub,
		Config:  config,
		Path:    "/__flai/components/",
		Timeout: 10 * time.Second,
		Token:   token,
	}, state
}

// readPID is the pid the fake wrote to name in state.
func readPID(t *testing.T, state, name string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(state, name))
	if err != nil {
		t.Fatalf("the fake vite wrote no %s: %v", name, err)
	}
	pid, err := strconv.Atoi(string(b))
	if err != nil {
		t.Fatal(err)
	}
	return pid
}

// launchedPIDs records, for the test, the pid of each vite StartDevServer
// starts, and returns the pids recorded so far when called. It is the pid
// flai started, which the script's exec keeps for the fake, so it is known
// even when StartDevServer stops the fake before it ran far enough to write
// its own (I-0311).
func launchedPIDs(t *testing.T) func() []int {
	t.Helper()
	var mu sync.Mutex
	var pids []int
	saved := launched
	t.Cleanup(func() { launched = saved })
	launched = func(pid int) {
		mu.Lock()
		defer mu.Unlock()
		pids = append(pids, pid)
	}
	return func() []int {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(pids)
	}
}

// waitAllGone fails the test unless StartDevServer started want vites, and
// waits for each to be gone as waitGone does.
func waitAllGone(t *testing.T, pids []int, want int) {
	t.Helper()
	if len(pids) != want {
		t.Fatalf("StartDevServer started %d vites (%v), want %d", len(pids), pids, want)
	}
	for _, pid := range pids {
		waitGone(t, pid)
	}
}

// waitGone fails the test when pid is still running after a few seconds,
// and then kills it, by its PID.
func waitGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !gone(pid) {
		if time.Now().After(deadline) {
			if p, err := os.FindProcess(pid); err == nil {
				_ = p.Kill()
			}
			t.Fatalf("process %d is still running", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// gone reports whether pid has ended: no process answers a signal 0, or it
// is a zombie, ended and waiting only for its parent to read its status.
func gone(pid int) bool {
	if stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
		if i := bytes.LastIndexByte(stat, ')'); i >= 0 && bytes.HasPrefix(stat[i+1:], []byte(" Z")) {
			return true
		}
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return true
	}
	defer func() { _ = p.Release() }()
	return p.Signal(syscall.Signal(0)) != nil
}

// syncBuffer is a bytes.Buffer safe to write from vite's output while the
// test reads it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// holdPorts makes pickPort, for the test, answer a port the test holds open
// for its first n picks and a free port after, and returns the held port and
// the count of picks. With h, the test's server answers on the held port
// with it; without, it never answers.
func holdPorts(t *testing.T, n int, h http.Handler) (int, *int) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	if h != nil {
		srv := &http.Server{Handler: h, ReadHeaderTimeout: time.Second}
		go func() { _ = srv.Serve(l) }()
		t.Cleanup(func() { _ = srv.Close() })
	}
	held := l.Addr().(*net.TCPAddr).Port
	picks := new(int)
	saved := pickPort
	t.Cleanup(func() { pickPort = saved })
	pickPort = func() (int, error) {
		*picks++
		if *picks <= n {
			return held, nil
		}
		return freePort()
	}
	return held, picks
}

// shortProbes makes each of StartDevServer's asks give up, for the test, after
// 100ms, under pollEvery: a port whose holder never answers keeps it no
// longer than that from seeing that vite has exited.
func shortProbes(t *testing.T) {
	t.Helper()
	saved := probeTimeout
	t.Cleanup(func() { probeTimeout = saved })
	probeTimeout = 100 * time.Millisecond
}

// endDeadline makes the deadline StartDevServer gives a vite pass, for the
// test, once the func it returns is called, or after the options' Timeout
// when it is not. An answer being read then is still counted: StartDevServer
// looks at its deadline between two asks.
func endDeadline(t *testing.T) func() {
	t.Helper()
	end := make(chan struct{})
	saved := startDeadline
	t.Cleanup(func() { startDeadline = saved })
	startDeadline = func(d time.Duration) *time.Timer {
		timer := time.NewTimer(d)
		go func() {
			select {
			case <-end:
				timer.Reset(0)
			case <-t.Context().Done():
			}
		}()
		return timer
	}
	return sync.OnceFunc(func() { close(end) })
}

// writerFunc is an io.Writer that is called with each write.
type writerFunc func(p []byte)

func (f writerFunc) Write(p []byte) (int, error) {
	f(p)
	return len(p), nil
}

func TestStartDevServerRunsTheSubProjectsViteAndWaitsForItToAnswer(t *testing.T) {
	opts, state := newFakeVite(t, "serve")
	var out syncBuffer
	opts.Output = &out
	s, err := StartDevServer(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Stop() })
	if s.Port() <= 0 || s.URL() != fmt.Sprintf("http://127.0.0.1:%d/__flai/components/", s.Port()) {
		t.Errorf("port %d, URL %s", s.Port(), s.URL())
	}
	if s.Token() != opts.Token {
		t.Errorf("token %q, want the options' %q", s.Token(), opts.Token)
	}
	if pid := readPID(t, state, "pid"); s.PID() != pid {
		t.Errorf("PID %d, the fake is %d", s.PID(), pid)
	}
	if s.Started().IsZero() || time.Since(s.Started()) > time.Minute {
		t.Errorf("started %v", s.Started())
	}
	args, _ := os.ReadFile(filepath.Join(state, "args"))
	want := strings.Join([]string{"--config", opts.Config, "--host", "127.0.0.1", "--port", strconv.Itoa(s.Port()), "--strictPort"}, "\n")
	if string(args) != want {
		t.Errorf("vite ran with\n%s\nwant\n%s", args, want)
	}
	cwd, _ := os.ReadFile(filepath.Join(state, "cwd"))
	if got, _ := filepath.EvalSymlinks(string(cwd)); got != mustEval(t, opts.Dir) {
		t.Errorf("vite ran in %s, want %s", cwd, opts.Dir)
	}
	resp, err := http.Get(s.URL())
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body) != "harness" || resp.Header.Get(HarnessHeader) != opts.Token {
		t.Errorf("GET %s: %d %q, %s %q", s.URL(), resp.StatusCode, body, HarnessHeader, resp.Header.Get(HarnessHeader))
	}
	if !strings.Contains(out.String(), "VITE ready") {
		t.Errorf("Output got %q, want vite's output", out.String())
	}
	if closed(s.Done()) || s.Err() != nil {
		t.Errorf("a running server is done (%v) or has an error: %v", closed(s.Done()), s.Err())
	}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	if !closed(s.Done()) || s.Err() != nil {
		t.Errorf("after Stop, done %v and error %v; want done and no error", closed(s.Done()), s.Err())
	}
	waitGone(t, s.PID())
	if err := s.Stop(); err != nil {
		t.Errorf("a second Stop: %v", err)
	}
}

func mustEval(t *testing.T, p string) string {
	t.Helper()
	got, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestStopEndsWhatTheServerStarted(t *testing.T) {
	opts, state := newFakeVite(t, "spawn-child")
	s, err := StartDevServer(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	child := readPID(t, state, "child")
	if gone(child) {
		t.Fatalf("the fake's child %d is not running before Stop", child)
	}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	waitGone(t, s.PID())
	waitGone(t, child)
}

func TestStopKillsAServerThatIgnoresTerm(t *testing.T) {
	opts, _ := newFakeVite(t, "ignore-term")
	defer func(g time.Duration) { stopGrace = g }(stopGrace)
	stopGrace = 300 * time.Millisecond
	s, err := StartDevServer(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(began); took < stopGrace {
		t.Errorf("Stop took %s, under the grace of %s: the fake did not ignore TERM", took, stopGrace)
	}
	waitGone(t, s.PID())
}

func TestStopFromManyGoroutinesStopsOnce(t *testing.T) {
	opts, _ := newFakeVite(t, "serve")
	s, err := StartDevServer(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if err := s.Stop(); err != nil {
				t.Error(err)
			}
			if !closed(s.Done()) {
				t.Error("Stop returned before the server was done")
			}
		})
	}
	wg.Wait()
	waitGone(t, s.PID())
}

// I-0162: the port freePort picked was taken before vite bound it.
func TestStartDevServerStartsViteAgainOnAnotherPortWhenItsPortWasTaken(t *testing.T) {
	opts, _ := newFakeVite(t, "serve")
	held, picks := holdPorts(t, 1, nil)
	shortProbes(t)
	s, err := StartDevServer(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Stop() })
	if *picks != 2 || s.Port() == held {
		t.Errorf("picked %d ports and serves on %d, the held one %d; want two picks and another port", *picks, s.Port(), held)
	}
	if resp, err := http.Get(s.URL()); err != nil || resp.StatusCode != http.StatusOK {
		t.Errorf("GET %s: %v %v", s.URL(), resp, err)
	} else {
		_ = resp.Body.Close()
	}
}

func TestStartDevServerGivesUpAfterThreePortsAllTaken(t *testing.T) {
	opts, _ := newFakeVite(t, "serve")
	_, picks := holdPorts(t, portTries, nil)
	shortProbes(t)
	pids := launchedPIDs(t)
	_, err := StartDevServer(context.Background(), opts)
	if err == nil {
		t.Fatal("a vite whose every port was taken started")
	}
	if *picks != portTries {
		t.Errorf("picked %d ports, want %d", *picks, portTries)
	}
	for _, w := range []string{"each of the 3 free ports", "taken before it bound it", "address already in use"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error lacks %q:\n%v", w, err)
		}
	}
	waitAllGone(t, pids(), portTries)
}

func TestStartDevServerReturnsTheLastLinesOfAViteThatExitsEarly(t *testing.T) {
	opts, _ := newFakeVite(t, "exit-early")
	_, picks := holdPorts(t, 0, nil)
	pids := launchedPIDs(t)
	_, err := StartDevServer(context.Background(), opts)
	if err == nil {
		t.Fatal("a vite that exited started")
	}
	if *picks != 1 {
		t.Errorf("picked %d ports for a vite that exited for another reason, want 1", *picks)
	}
	msg := err.Error()
	for _, w := range []string{"exited before it answered at http://127.0.0.1:", "exit status 1", "line 7\n", "line 25\nboom"} {
		if !strings.Contains(msg, w) {
			t.Errorf("error lacks %q:\n%s", w, msg)
		}
	}
	if strings.Contains(msg, "line 6") {
		t.Errorf("error keeps more than the last %d lines:\n%s", tailLines, msg)
	}
	waitAllGone(t, pids(), 1)
}

func TestStartDevServerStopsAViteThatDoesNotAnswerInTime(t *testing.T) {
	opts, _ := newFakeVite(t, "never-answer")
	opts.Timeout = 500 * time.Millisecond
	pids := launchedPIDs(t)
	_, err := StartDevServer(context.Background(), opts)
	if err == nil {
		t.Fatal("a vite that never answered started")
	}
	for _, w := range []string{"did not answer at http://127.0.0.1:", "within 500ms", "flai stopped it", "waiting"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error lacks %q:\n%v", w, err)
		}
	}
	waitAllGone(t, pids(), 1)
}

// I-0329: a vite that answers 404 is waited for until the deadline, and the
// error names the 404 only when the fake was serving before it. Under host
// load the fake had not started within the old 600ms deadline. The fake's
// start delay, longer than that deadline, makes that happen every time. The
// deadline allows the delay with room for a loaded host's start, and here
// passes as soon as the fake says it has answered.
func TestStartDevServerSaysWhatAViteThatDoesNotAnswer200Answered(t *testing.T) {
	opts, _ := newFakeVite(t, "not-found")
	t.Setenv("FLAI_FAKE_VITE_DELAY", "1")
	opts.Timeout = 5 * time.Second
	passed := endDeadline(t)
	var out syncBuffer
	opts.Output = writerFunc(func(p []byte) {
		if _, _ = out.Write(p); strings.Contains(out.String(), "answered 404") {
			passed()
		}
	})
	pids := launchedPIDs(t)
	_, err := StartDevServer(context.Background(), opts)
	if err == nil || !strings.Contains(err.Error(), "it answered 404, and the harness answers 200") {
		t.Errorf("error %v, want the 404 it answered", err)
	}
	waitAllGone(t, pids(), 1)
}

func TestStartDevServerStopsViteWhenItsContextEnds(t *testing.T) {
	opts, _ := newFakeVite(t, "never-answer")
	pids := launchedPIDs(t)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, err := StartDevServer(ctx, opts)
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "stopped the Vite dev server") {
		t.Errorf("error %v, want the context's", err)
	}
	waitAllGone(t, pids(), 1)
}

// I-0311: on a loaded host the fake vite was not yet running when the
// context ended, so it never wrote its pid, and the test lost the process it
// checks. A start delay longer than the context makes that happen every time.
func TestStartDevServerStopsAViteStillStartingWhenItsContextEnds(t *testing.T) {
	opts, state := newFakeVite(t, "never-answer")
	t.Setenv("FLAI_FAKE_VITE_DELAY", "10")
	pids := launchedPIDs(t)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, err := StartDevServer(ctx, opts)
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "stopped the Vite dev server") {
		t.Errorf("error %v, want the context's", err)
	}
	if _, err := os.Stat(filepath.Join(state, "pid")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the fake vite wrote its pid within its start delay (%v); the test needs it still starting", err)
	}
	waitAllGone(t, pids(), 1)
}

func TestErrSaysWhyAServerExitedOnItsOwn(t *testing.T) {
	opts, _ := newFakeVite(t, "crash-later")
	s, err := StartDevServer(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-s.Done():
	case <-time.After(5 * time.Second):
		_ = s.Stop()
		t.Fatal("the server did not exit on its own")
	}
	for _, check := range []string{"before Stop", "after Stop"} {
		err := s.Err()
		if err == nil || !strings.Contains(err.Error(), "exit status 2") || !strings.Contains(err.Error(), "crashed") {
			t.Errorf("%s, Err %v; want its exit status and last lines", check, err)
		}
		if err := s.Stop(); err != nil {
			t.Errorf("Stop of an exited server: %v", err)
		}
	}
}

func TestStartDevServerRefusesASubProjectWithoutVite(t *testing.T) {
	dir := t.TempDir()
	_, err := StartDevServer(context.Background(), DevServerOptions{Dir: dir, Token: "t"})
	if !errors.Is(err, ErrViteMissing) || !strings.Contains(err.Error(), "npm install or pnpm install in "+dir) {
		t.Errorf("error %v, want ErrViteMissing with the fix", err)
	}
}

func TestStartDevServerRefusesOptionsWithoutAToken(t *testing.T) {
	opts, _ := newFakeVite(t, "serve")
	opts.Token = ""
	pids := launchedPIDs(t)
	if _, err := StartDevServer(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "needs the token its harness was written with") {
		t.Errorf("error %v, want one asking for the token", err)
	}
	waitAllGone(t, pids(), 0)
}

// harnessAnswer answers 200 at the harness path, as vite would, without the
// header flai's harness sets: another process's server on the port.
func harnessAnswer() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(HarnessPath, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "another server")
	})
	return mux
}

// I-0342: another process's server held the port picked for vite and
// answered 200, and flai took it for vite. Its answers lack the token, so
// flai waits past them, vite finds the port taken and exits, and flai starts
// it on another port.
func TestStartDevServerDoesNotTakeAnotherServerOnItsPortForVite(t *testing.T) {
	opts, _ := newFakeVite(t, "serve")
	held, picks := holdPorts(t, 1, harnessAnswer())
	s, err := StartDevServer(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Stop() })
	if s.Port() == held || *picks != 2 {
		t.Fatalf("serves on %d after %d picks, and another server holds %d; want vite on a second port", s.Port(), *picks, held)
	}
	resp, err := http.Get(s.URL())
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body) != "harness" || resp.Header.Get(HarnessHeader) != s.Token() {
		t.Errorf("GET %s: %d %q, %s %q; want vite's answer with the token %q", s.URL(), resp.StatusCode, body, HarnessHeader, resp.Header.Get(HarnessHeader), s.Token())
	}
}

func TestStartDevServerSaysAnotherServerAnswersWhenOnlyItDoes(t *testing.T) {
	opts, _ := newFakeVite(t, "never-answer")
	opts.Timeout = 2 * time.Second
	passed := endDeadline(t)
	another := harnessAnswer()
	held, _ := holdPorts(t, 1, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		another.ServeHTTP(w, r)
		passed()
	}))
	pids := launchedPIDs(t)
	_, err := StartDevServer(context.Background(), opts)
	if err == nil {
		t.Fatal("a start whose only answers came from another server succeeded")
	}
	for _, w := range []string{"another server, not this vite, answers there", "it answered 200 without the " + HarnessHeader + " header", fmt.Sprintf("listens on port %d", held), "flai stopped it"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error lacks %q:\n%v", w, err)
		}
	}
	waitAllGone(t, pids(), 1)
}

func TestStartDevServerRefusesARelativeFolder(t *testing.T) {
	if _, err := StartDevServer(context.Background(), DevServerOptions{Dir: "web"}); err == nil || !strings.Contains(err.Error(), "absolute path") {
		t.Errorf("error %v, want one asking for an absolute path", err)
	}
}

// I-0342: a port from the ephemeral range went, once vite stopped
// listening, to another process's test server, which answered 404.
func TestFreePortAnswersAPortOutsideTheHostsEphemeralRange(t *testing.T) {
	data, err := os.ReadFile("/proc/sys/net/ipv4/ip_local_port_range")
	if err != nil {
		t.Skipf("this host says no ephemeral port range: %v", err)
	}
	var lo, hi int
	if _, err := fmt.Sscan(string(data), &lo, &hi); err != nil {
		t.Fatalf("cannot read the range %q: %v", data, err)
	}
	for range 50 {
		port, err := freePort()
		if err != nil {
			t.Fatal(err)
		}
		if port < 10000 || port > 65535 || (port >= lo && port <= hi) {
			t.Fatalf("freePort answered %d; want one from 10000 to 65535 outside the ephemeral range %d-%d", port, lo, hi)
		}
	}
}

func TestEphemeralRangeIsTheHostsOrIANAs(t *testing.T) {
	for _, c := range []struct {
		name   string
		data   string
		err    error
		lo, hi int
	}{
		{"linux's", "40525\t44620\n", nil, 40525, 44620},
		{"one starting low", "1024 30000", nil, 1024, 30000},
		{"unreadable", "", fs.ErrNotExist, 49152, 65535},
		{"empty", "", nil, 49152, 65535},
		{"one number", "40525", nil, 49152, 65535},
		{"three numbers", "1 2 3", nil, 49152, 65535},
		{"not numbers", "low high", nil, 49152, 65535},
		{"backwards", "44620 40525", nil, 49152, 65535},
		{"port zero", "0 30000", nil, 49152, 65535},
		{"past the last port", "40000 70000", nil, 49152, 65535},
	} {
		t.Run(c.name, func(t *testing.T) {
			var asked string
			lo, hi := ephemeralRange(func(p string) ([]byte, error) {
				asked = p
				return []byte(c.data), c.err
			})
			if asked != ephemeralRangeFile {
				t.Errorf("read %q, want %q", asked, ephemeralRangeFile)
			}
			if lo != c.lo || hi != c.hi {
				t.Errorf("range %d-%d, want %d-%d", lo, hi, c.lo, c.hi)
			}
		})
	}
}

func TestPortOutsideChoosesAmongThePortsOutsideTheRange(t *testing.T) {
	for _, c := range []struct {
		lo, hi, first, last, count int
	}{
		{40525, 44620, 10000, 65535, 65536 - 10000 - (44620 - 40525 + 1)},
		{1024, 30000, 30001, 65535, 65535 - 30000},
		{49152, 65535, 10000, 49151, 49152 - 10000},
		{10000, 10000, 10001, 65535, 65535 - 10000},
	} {
		t.Run(fmt.Sprintf("%d-%d", c.lo, c.hi), func(t *testing.T) {
			n := 0
			if _, ok := portOutside(c.lo, c.hi, func(m int) int { n = m; return 0 }); !ok {
				t.Fatal("found no port")
			}
			if n != c.count {
				t.Errorf("chose among %d ports, want %d", n, c.count)
			}
			first, last := maxPort, minPort
			for k := range n {
				port, ok := portOutside(c.lo, c.hi, func(int) int { return k })
				if !ok || port < minPort || port > maxPort || (port >= c.lo && port <= c.hi) {
					t.Fatalf("choice %d is port %d (%v), inside %d-%d or outside %d-%d", k, port, ok, c.lo, c.hi, minPort, maxPort)
				}
				first, last = min(first, port), max(last, port)
			}
			if first != c.first || last != c.last {
				t.Errorf("chose from %d to %d, want %d to %d", first, last, c.first, c.last)
			}
		})
	}
}

func TestPortOutsideFindsNoneWhenTheRangeCoversThemAll(t *testing.T) {
	if port, ok := portOutside(1024, 65535, func(int) int { return 0 }); ok {
		t.Errorf("chose port %d inside 1024-65535", port)
	}
}

func TestTailKeepsTheLastLinesThatAreNotBlank(t *testing.T) {
	var copied bytes.Buffer
	tl := &tail{out: &copied}
	var in strings.Builder
	for i := 1; i <= tailLines+2; i++ {
		fmt.Fprintf(&in, "line %d\r\n\n", i)
	}
	in.WriteString(strings.Repeat("x", maxLine+10))
	in.WriteString("\nhalf")
	for _, chunk := range strings.SplitAfter(in.String(), "e") {
		if _, err := tl.Write([]byte(chunk)); err != nil {
			t.Fatal(err)
		}
	}
	if copied.String() != in.String() {
		t.Errorf("out got %d bytes, want all %d written", copied.Len(), in.Len())
	}
	got := strings.Split(string(tl.last()), "\n")
	want := []string{}
	for i := 4; i <= tailLines+2; i++ {
		want = append(want, fmt.Sprintf("line %d", i))
	}
	want = append(want, strings.Repeat("x", maxLine), "half")
	if !slices.Equal(got, want) {
		t.Errorf("kept\n%q\nwant\n%q", got, want)
	}
}
