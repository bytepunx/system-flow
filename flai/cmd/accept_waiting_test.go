package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0923 criterion 4: flai accept --dry-run of a story the kluster gate
// blocks, whose state job on entering review waits on the kluster deploy at
// its head while flai serve's upgrade holds the kluster pass's jobs, prints
// the chain after the blocker: the state job, the deploy at its head, and the
// upgrade, naming its release.
func TestADryRunNamesTheJobABlockedAcceptanceWaitsOnAndWhatThatWaitsOn(t *testing.T) {
	t.Parallel()
	root, head := klusterStoryInReview(t)
	klusterOn(t, root, true)
	dir := closeout.Dir(filepath.Join(root, ".flai-cache"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	started := time.Date(2026, 12, 9, 17, 24, 4, 0, time.UTC)
	id := "S-0001-20261209T172404Z"
	job := closeout.Job{ID: id, Story: "S-0001", Kind: closeout.KindState, By: "flai-serve", Started: started, Head: head, State: workitem.Review, Entry: started,
		WaitsOn: &closeout.JobWait{Kind: closeout.WaitKlusterDeploy, Story: "S-0001", Commit: head, Since: started, Held: "1.115.43"}}
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}

	out, errOut, _ := runIn(t, root, "accept", "S-0001", "--by", "alex", "--dry-run")
	chain := "waits on: S-0001's state job " + id + " on entering review, at " + head[:12] + "\n" +
		"  which waits on: the kluster deploy of S-0001 at " + head[:12] + " since 17:24:04Z\n" +
		"  which waits on: flai serve's upgrade to flai 1.115.43, whose drain holds the kluster pass's jobs\n"
	if !strings.Contains(out, "blocked: "+klusterRefusal) || !strings.Contains(out, chain) || strings.Index(out, "blocked: ") > strings.Index(out, "waits on: ") {
		t.Errorf("--dry-run must print the chain after the kluster blocker:\n%s\nwant\n%s\nstderr: %s", out, chain, errOut)
	}
}
