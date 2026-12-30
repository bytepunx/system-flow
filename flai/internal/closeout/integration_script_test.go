package closeout

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// S-1078, ADR-0409: scripts/integration.sh runs the whole suite on four cores
// for the validating lane, the packages given after --packages, and no other,
// on one core without -short for flai test --suite integration-changed, which
// no close-out runs (ADR-0411), and the whole suite under the
// race detector with --race, each through no-git-identity.sh. --packages with
// no package runs nothing and exits 2, since go test with none would test the
// package in flai/ alone and pass.
func TestTheIntegrationScriptsThreeRuns(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh on PATH")
	}
	script, err := os.ReadFile(filepath.Join("..", "..", "..", "scripts", "integration.sh"))
	if err != nil {
		t.Skip("monorepo not present")
	}
	for name, c := range map[string]struct {
		args []string
		// want is the go run the script makes; "" is none, and exit 2
		want string
	}{
		"whole":                   {[]string{"-json"}, "GOMAXPROCS=2 go test -p 4 -count=1 -timeout 10m -skip ^TestGateway -json ./..."},
		"packages":                {[]string{"--packages", "-json", "./cmd", "./internal/verify"}, "GOMAXPROCS=1 go test -p 1 -count=1 -timeout 20m -skip ^TestGateway -json ./cmd ./internal/verify"},
		"race":                    {[]string{"--race", "-json"}, "GOMAXPROCS= go test -race -count=1 -timeout 20m -skip ^TestGateway -json ./..."},
		"packages, a flag alone":  {[]string{"--packages", "-json"}, ""},
		"packages, nothing given": {[]string{"--packages"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for path, body := range map[string]string{
				"scripts/integration.sh":     string(script),
				"scripts/env.sh":             stubEnv + "CACHE_ROOT=\"$ROOT\"\n",
				"scripts/no-git-identity.sh": "#!/bin/sh\necho \"GOMAXPROCS=${GOMAXPROCS:-} $*\" >>\"$STUB_LOG\"\n",
				"flai/go.mod":                "module stub\n",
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
			cmd := exec.Command(sh, append([]string{filepath.Join(root, "scripts", "integration.sh")}, c.args...)...)
			for _, kv := range os.Environ() {
				if !strings.HasPrefix(kv, "GOMAXPROCS=") {
					cmd.Env = append(cmd.Env, kv)
				}
			}
			cmd.Env = append(cmd.Env, "STUB_LOG="+log)
			out, err := cmd.CombinedOutput()
			calls, _ := os.ReadFile(log)
			if got := strings.TrimSpace(string(calls)); got != c.want {
				t.Errorf("integration.sh %q ran %q, want %q\n%s", c.args, got, c.want, out)
			}
			if c.want != "" {
				if err != nil {
					t.Errorf("integration.sh %q: %v\n%s", c.args, err, out)
				}
				return
			}
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.Contains(string(out), "--packages needs at least one Go package") {
				t.Errorf("integration.sh %q must exit 2 and say it needs a package: %v\n%s", c.args, err, out)
			}
		})
	}
}
