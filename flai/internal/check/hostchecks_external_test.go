package check_test

import (
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0886: checks.host-wide reads the host action hostapi.ActionChecks names,
// which package check cannot import, and its advice is the refusal every
// checks run gets.
func TestHostChecksReadsTheChecksActionAndSaysTheRefusal(t *testing.T) {
	const main = "/p/main"
	held := config.ChecksConfig{Commands: []config.NamedCommand{{Name: "golden", Command: []string{"true"}}}, TimeoutMinutes: 25}
	cfg := config.Config{HostActions: map[string][]string{hostapi.ActionChecks: {main}}, Checks: held}
	res := &check.Result{}
	check.HostChecks(res, &workitem.Repo{Root: main}, func() (config.Config, bool) { return cfg, true })
	if len(res.Findings) != 1 {
		t.Fatalf("want one checks.host-wide with the checks action on, got %+v", res.Findings)
	}
	if want := held.HostWideRefusal(); res.Findings[0].Message != want {
		t.Errorf("\n got %s\nwant %s", res.Findings[0].Message, want)
	}
}
