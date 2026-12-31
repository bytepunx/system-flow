package cmd

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
)

// S-1096 criterion 1, I-0490's first instance: the remote's main gained a
// commit and a release tag, and flai release --pending refuses, which only git
// fetch and git merge in a shell put right. Now the dashboard's main.update
// takes them, and the publish goes through with nothing forced: the remote
// keeps its commit and has the accepted story and its tag.
func TestReleasePendingGoesThroughOnceTheDashboardTookTheRemotesCommits(t *testing.T) {
	t.Parallel()
	root, remote := pendingProject(t)
	if _, errOut, code := runIn(t, root, "accept", "S-0001"); code != 0 {
		t.Fatalf("accept: %s", errOut)
	}
	other := filepath.Join(t.TempDir(), "other")
	gitIn(t, filepath.Dir(other), "clone", "-q", remote, other)
	gitIn(t, other, "commit", "-q", "--allow-empty", "-m", "docs: from elsewhere")
	gitIn(t, other, "tag", "cli/v1.4.0")
	gitIn(t, other, "push", "-q", "origin", "HEAD:refs/heads/main", "cli/v1.4.0")
	theirs := gitIn(t, other, "rev-parse", "HEAD")

	_, errOut, code := runIn(t, root, "release", "--pending")
	if code != exitPushDiverged || !strings.Contains(errOut, "refusing to publish") {
		t.Fatalf("a publish over a moved remote: %d %s", code, errOut)
	}

	host := hostapi.Host{Enabled: func(action, _ string) bool { return action == hostapi.ActionPush }}
	update := hostapi.MethodsFor("1.0.0", time.Now, host)["main.update"]
	if _, e := update(context.Background(), channel.Project{Key: "p", Root: root}, json.RawMessage(`{"request_id":"req-00000001"}`)); e != nil {
		t.Fatalf("main.update: %+v", e)
	}

	out, errOut, code := runIn(t, root, "release", "--pending")
	if code != 0 || !strings.Contains(out, "cli 1.4.1") || !strings.Contains(out, "pushed to origin") {
		t.Fatalf("the publish after it: %d %s %s", code, out, errOut)
	}
	gitIn(t, remote, "merge-base", "--is-ancestor", theirs, "main")
	if local, now := gitIn(t, root, "rev-parse", "HEAD"), gitIn(t, remote, "rev-parse", "main"); local != now {
		t.Errorf("the remote's main is at %s, want %s", now, local)
	}
	if tags := gitIn(t, remote, "tag", "--list", "cli/v1.4.*"); tags != "cli/v1.4.0\ncli/v1.4.1" {
		t.Errorf("the remote has the tags %q", tags)
	}
}
