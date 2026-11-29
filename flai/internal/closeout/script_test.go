package closeout

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The close-out scripts the tests run: this repository's and the template's.
// The repository's calls scripts/flai.sh; the template's calls flai on PATH.
var closeOutScripts = []struct{ name, path string }{
	{"repository", "scripts/close-out.sh"},
	{"template", "template/root/scripts/close-out.sh"},
}

// stubFlai stands in for flai and scripts/flai.sh. It logs each call, and
// a line "env CLOSE_OUT_RESOLVE" when the variable reaches it. Unless
// $BEHIND is 0, the first verify --record-issues stops at sync, as flai
// verify does on a branch behind main. With $MOVED set, the first verify
// --sync-only finds main moved while the tiers ran: it stops at sync with
// $MOVED as its reason, or, with $ACCEPT_PASSES set and --as-acceptance
// given, passes saying main moved, as flai verify does when the acceptance's
// gate sends back no tier (ADR-0330 §1). stream sync exits $SYNC_EXIT; every
// other call passes.
const stubFlai = `#!/bin/sh
echo "flai $*" >>"$STUB_LOG"
[ -z "${CLOSE_OUT_RESOLVE+set}" ] || echo "env CLOSE_OUT_RESOLVE" >>"$STUB_LOG"
case "$1" in
  verify)
    case " $* " in
      *" --record-issues "*)
        n=$(cat "$STUB_COUNT" 2>/dev/null || echo 0)
        n=$((n + 1))
        echo "$n" >"$STUB_COUNT"
        if [ "$n" -eq 1 ] && [ "${BEHIND:-1}" != 0 ]; then
          echo "verify: S-0001 stopped at sync (main has 3 commits the branch lacks)"
          exit 1
        fi
        ;;
      *" --sync-only "*)
        n=$(cat "$STUB_COUNT.sync" 2>/dev/null || echo 0)
        n=$((n + 1))
        echo "$n" >"$STUB_COUNT.sync"
        if [ "$n" -eq 1 ] && [ -n "${MOVED:-}" ]; then
          case " $* " in
            *" --as-acceptance "*)
              if [ -n "${ACCEPT_PASSES:-}" ]; then
                echo "verify: sync passed (main moved by 36 paths since abc1234, none of which sends back a tier its last flai verify ran (ADR-0330))"
                echo "verify: S-0001 passed every step"
                exit 0
              fi
              ;;
          esac
          echo "verify: S-0001 stopped at sync ($MOVED)"
          exit 1
        fi
        ;;
    esac
    echo "verify: S-0001 passed"
    ;;
  stream) exit "${SYNC_EXIT:-0}" ;;
esac
`

// stubGit answers the checkout is on story/S-0001 with nothing uncommitted.
const stubGit = `#!/bin/sh
echo "git $*" >>"$STUB_LOG"
case "$1" in
  rev-parse) echo story/S-0001 ;;
esac
`

// stubEnv is scripts/env.sh reduced to what the close-out reads: ROOT.
const stubEnv = `ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export ROOT
`

// runCloseOut copies the script at rel into a root of stubs and runs it for
// S-0001 with sh and env added to the environment, answering the calls it
// logged and its output's lines.
func runCloseOut(t *testing.T, rel string, env ...string) (calls, lines []string) {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh on PATH")
	}
	script, err := os.ReadFile(filepath.Join("..", "..", "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	bin := filepath.Join(root, "stub-bin")
	for path, body := range map[string]string{
		"scripts/close-out.sh": string(script),
		"scripts/env.sh":       stubEnv,
		"scripts/flai.sh":      stubFlai,
		"stub-bin/flai":        stubFlai,
		"stub-bin/git":         stubGit,
	} {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	log := filepath.Join(root, "calls.log")
	cmd := exec.Command(sh, filepath.Join(root, "scripts", "close-out.sh"), "S-0001", "-m", "close out")
	cmd.Dir = root
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains([]string{"CLOSE_OUT_RESOLVE", "CLOSE_OUT_FRESH", "CLOSE_OUT_ALL", "BEHIND", "MOVED", "ACCEPT_PASSES", "SYNC_EXIT"}, name)
	}),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STUB_LOG="+log,
		"STUB_COUNT="+filepath.Join(root, "verify.count"),
	)
	cmd.Env = append(cmd.Env, env...)
	out, _ := cmd.CombinedOutput()
	logged, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("the close-out called nothing: %v\n%s", err, out)
	}
	return strings.Split(strings.TrimSpace(string(logged)), "\n"), strings.Split(strings.TrimSpace(string(out)), "\n")
}

// lastOf is the last of lines.
func lastOf(lines []string) string { return lines[len(lines)-1] }

// count is how many calls start with prefix.
func count(calls []string, prefix string) int {
	n := 0
	for _, c := range calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

// A close-out asked for a branch behind main syncs and verifies again, rather
// than ending at its first flai verify's stop at sync (I-0383).
func TestACloseOutWhoseFirstVerifyStopsAtSyncSyncsAndVerifiesAgain(t *testing.T) {
	for _, s := range closeOutScripts {
		t.Run(s.name, func(t *testing.T) {
			calls, lines := runCloseOut(t, s.path, "SYNC_EXIT=0")
			last := lastOf(lines)
			if n := count(calls, "flai stream sync S-0001"); n != 1 {
				t.Errorf("flai stream sync ran %d times, want 1; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if n := count(calls, "flai verify S-0001 --record-issues"); n != 2 {
				t.Errorf("flai verify --record-issues ran %d times, want 2; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if want := "close-out: S-0001 passed every step in round 2 of 3; ready to move to review"; last != want {
				t.Errorf("last line %q, want %q", last, want)
			}
		})
	}
}

// A close-out whose sync of a branch behind main fails stops at flai stream
// sync, in the round it synced for, and verifies nothing more.
func TestACloseOutWhoseSyncOfABranchBehindMainFailsStopsAtTheSync(t *testing.T) {
	for _, s := range closeOutScripts {
		t.Run(s.name, func(t *testing.T) {
			calls, lines := runCloseOut(t, s.path, "SYNC_EXIT=1")
			last := lastOf(lines)
			if n := count(calls, "flai verify S-0001 --record-issues"); n != 1 {
				t.Errorf("flai verify --record-issues ran %d times, want 1; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if want := "close-out: S-0001 stopped at flai stream sync in round 2 of 3 (exit 1)"; !strings.HasPrefix(last, want) {
				t.Errorf("last line %q, want it to start %q", last, want)
			}
		})
	}
}

// I-0398, ADR-0330 §3, §4: a rebase and resolve job's close-out, under
// CLOSE_OUT_RESOLVE=1, passes --as-acceptance to its last check, and a check
// that passes over a main that moved while the tiers ran ends the close-out
// in round 1, its last line the usual pass after verify's own saying main
// moved. The variable does not reach the tiers flai verify runs. Before
// S-0824 the close-out synced and ran every tier main's paths selected again,
// up to three rounds.
func TestAResolveCloseOutWhoseLastCheckPassesOverAMovedMainEndsInRoundOne(t *testing.T) {
	for _, s := range closeOutScripts {
		t.Run(s.name, func(t *testing.T) {
			calls, lines := runCloseOut(t, s.path, "CLOSE_OUT_RESOLVE=1", "BEHIND=0", "ACCEPT_PASSES=1", "MOVED=main has 2 commits the branch lacks")
			if n := count(calls, "flai verify S-0001 --sync-only --as-acceptance"); n != 1 {
				t.Errorf("flai verify --sync-only --as-acceptance ran %d times, want 1; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if n := count(calls, "flai stream sync"); n != 0 {
				t.Errorf("flai stream sync ran %d times, want none; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if n := count(calls, "env CLOSE_OUT_RESOLVE"); n != 0 {
				t.Errorf("CLOSE_OUT_RESOLVE reached flai %d times, want never; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if !slices.Contains(lines, "close-out: flai verify S-0001 --sync-only --as-acceptance") {
				t.Errorf("the close-out does not say the last check it runs:\n%s", strings.Join(lines, "\n"))
			}
			if want := "close-out: S-0001 passed every step; ready to move to review"; lastOf(lines) != want {
				t.Errorf("last line %q, want %q", lastOf(lines), want)
			}
			if !slices.ContainsFunc(lines[:len(lines)-1], func(l string) bool { return strings.Contains(l, "main moved by 36 paths") }) {
				t.Errorf("no line of verify's before the last says main moved:\n%s", strings.Join(lines, "\n"))
			}
		})
	}
}

// ADR-0330 §3, ADR-0156: without CLOSE_OUT_RESOLVE, as for a close-out job
// and the agent's close-out before review, the last check is asked without
// --as-acceptance, and its stop at sync over a moved main syncs and runs
// round 2, as before.
func TestACloseOutWithoutResolveSyncsAgainWhenMainMoved(t *testing.T) {
	for _, s := range closeOutScripts {
		t.Run(s.name, func(t *testing.T) {
			calls, lines := runCloseOut(t, s.path, "BEHIND=0", "ACCEPT_PASSES=1", "MOVED=main has 2 commits the branch lacks")
			if n := count(calls, "flai verify S-0001 --sync-only --as-acceptance"); n != 0 {
				t.Errorf("flai verify was passed --as-acceptance %d times, want never; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if n := count(calls, "flai stream sync S-0001"); n != 1 {
				t.Errorf("flai stream sync ran %d times, want 1; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if !slices.Contains(lines, "close-out: main moved during the run; flai stream sync S-0001 (round 2 of 3)") {
				t.Errorf("no round line for round 2:\n%s", strings.Join(lines, "\n"))
			}
			if want := "close-out: S-0001 passed every step in round 2 of 3; ready to move to review"; lastOf(lines) != want {
				t.Errorf("last line %q, want %q", lastOf(lines), want)
			}
		})
	}
}

// ADR-0330 §4, §5: a resolve close-out whose last check stops on a tier main
// sends back syncs and runs round 2, and the round line names the tiers and
// paths the check named, which closeout.Status reads as the round's why.
func TestAResolveCloseOutWhoseLastCheckSendsBackATierRunsRoundTwoNamingIt(t *testing.T) {
	for _, s := range closeOutScripts {
		t.Run(s.name, func(t *testing.T) {
			calls, lines := runCloseOut(t, s.path, "CLOSE_OUT_RESOLVE=1", "BEHIND=0", "MOVED=sends back integration for flai/x.go")
			if n := count(calls, "flai verify S-0001 --sync-only --as-acceptance"); n != 2 {
				t.Errorf("flai verify --sync-only --as-acceptance ran %d times, want 2, one each round; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if n := count(calls, "flai stream sync S-0001"); n != 1 {
				t.Errorf("flai stream sync ran %d times, want 1; calls:\n%s", n, strings.Join(calls, "\n"))
			}
			if want := "close-out: main moved during the run and sends back integration for flai/x.go; flai stream sync S-0001 (round 2 of 3)"; !slices.Contains(lines, want) {
				t.Errorf("no round line %q:\n%s", want, strings.Join(lines, "\n"))
			}
			if want := "close-out: S-0001 passed every step in round 2 of 3; ready to move to review"; lastOf(lines) != want {
				t.Errorf("last line %q, want %q", lastOf(lines), want)
			}
		})
	}
}
