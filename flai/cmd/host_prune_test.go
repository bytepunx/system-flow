package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/agentimage"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// pruneImage is one image the prune tests' docker has.
type pruneImage struct {
	id     string
	names  []string
	labels map[string]string
	size   int64
}

// pruneDocker fakes the docker flai host prune runs: images, containers by
// name with the image ID each uses, and the image IDs it refuses to remove.
type pruneDocker struct {
	images     []pruneImage
	containers map[string]string
	refuse     map[string]bool
	ran        []string
}

func (d *pruneDocker) find(ref string) int {
	return slices.IndexFunc(d.images, func(img pruneImage) bool { return img.id == ref || slices.Contains(img.names, ref) })
}

func (d *pruneDocker) Run(_, name string, args ...string) (string, error) {
	line := name + " " + strings.Join(args, " ")
	d.ran = append(d.ran, line)
	if name != "docker" {
		return "", fmt.Errorf("%s is not faked", name)
	}
	switch {
	case line == "docker image ls -q --no-trunc":
		var ids []string
		for _, img := range d.images {
			ids = append(ids, img.id)
		}
		return strings.Join(ids, "\n"), nil
	case strings.HasPrefix(line, "docker image inspect --format {{json .}} "):
		var out []string
		var err error
		for _, ref := range args[4:] {
			i := d.find(ref)
			if i < 0 {
				out, err = append(out, "Error: No such image: "+ref), errors.New("exit status 1")
				continue
			}
			img := d.images[i]
			var tags, digests []string
			for _, n := range img.names {
				if strings.Contains(n, "@") {
					digests = append(digests, n)
				} else {
					tags = append(tags, n)
				}
			}
			data, _ := json.Marshal(map[string]any{"Id": img.id, "RepoTags": tags, "RepoDigests": digests, "Size": img.size, "Config": map[string]any{"Labels": img.labels}})
			out = append(out, string(data))
		}
		return strings.Join(out, "\n"), err
	case line == "docker ps -a -q --no-trunc":
		var ids []string
		for _, n := range slices.Sorted(maps.Keys(d.containers)) {
			ids = append(ids, "id-"+n)
		}
		return strings.Join(ids, "\n"), nil
	case strings.HasPrefix(line, "docker container inspect --format "):
		var out []string
		for _, id := range args[3:] {
			n := strings.TrimPrefix(id, "id-")
			out = append(out, d.containers[n]+" /"+n)
		}
		return strings.Join(out, "\n"), nil
	case strings.HasPrefix(line, "docker image rm "):
		for _, ref := range args[2:] {
			i := d.find(ref)
			if i < 0 {
				return "Error: No such image: " + ref, errors.New("exit status 1")
			}
			if d.refuse[d.images[i].id] {
				return "Error response from daemon: conflict: unable to delete " + ref + " (must be forced) - image is being used by stopped container 1", errors.New("exit status 1")
			}
			// a name goes alone, and the image with its last name or by its ID
			if img := &d.images[i]; ref != img.id {
				img.names = slices.DeleteFunc(img.names, func(n string) bool { return n == ref })
				if len(img.names) > 0 {
					continue
				}
			}
			d.images = slices.Delete(d.images, i, i+1)
		}
		return "", nil
	}
	return "", fmt.Errorf("docker %s is not faked", strings.Join(args, " "))
}

func (d *pruneDocker) RunInput(dir, name, _ string, args ...string) (string, error) {
	return d.Run(dir, name, args...)
}

func (d *pruneDocker) LookPath(name string) (string, error) { return "/usr/bin/" + name, nil }

// pruneStory is a story file with id and status.
func pruneStory(id, status string) string {
	return "---\nid: " + id + "\ntype: story\nnature: feature\ntitle: " + id + " title\nstatus: " + status + "\nparent: \nowner: alex\ncreated: 2026-08-01T00:00:00Z\nupdated: 2026-08-01T00:00:00Z\ntransitions:\n  - to: " + status + "\n    at: 2026-08-01T00:00:00Z\n    by: alex\n---\n\n# " + id + " title\n"
}

// pruneHost is a served project with a layer, its stories and agent cache
// folders, the dashboard's record, and the docker of the runbooks' I-0495:
// superseded flaiover and agent images, and folders of finished stories,
// beside what must stay.
func pruneHost(t *testing.T) (root, cfgPath string, d *pruneDocker) {
	t.Helper()
	root, cfgPath = imageProject(t, imageLayerYAML)
	cfg := `{"agent":{"harnesses":{"boxed":{"type":"container","images":{"claude-code":"flai-agent-custom:1"}}}}}`
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{
		"wip/kanban/stories/S-0001-open.md":         pruneStory("S-0001", "in-progress"),
		"wip/kanban/stories/S-0002-done.md":         pruneStory("S-0002", "done"),
		"wip/kanban/stories/S-0003-cancelled.md":    pruneStory("S-0003", "cancelled"),
		"wip/archive/kanban/stories/S-0004-old.md":  pruneStory("S-0004", "done"),
		"wip/kanban/stories/S-0005-closing.md":      pruneStory("S-0005", "done"),
		".flai-cache/agents/S-0001/session.jsonl":   "open",
		".flai-cache/agents/S-0002/session.jsonl":   "12345",
		".flai-cache/agents/S-0003/a/b.json":        "x",
		".flai-cache/agents/S-0004/.claude.json":    "x",
		".flai-cache/agents/S-0005/session.jsonl":   "x",
		".flai-cache/agents/S-0009/session.jsonl":   "gone",
		".flai-cache/agents/plan/session.jsonl":     "role",
		".flai-cache/agents/reviewer.md/notes.json": "role definition",
	} {
		p := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sdir := serve.DirFor(cfgPath)
	if err := sdir.Register(serve.Entry{Key: "t", Name: "T", Root: root, URL: "http://127.0.0.1:4242", KeyFile: filepath.Join(root, "k")}); err != nil {
		t.Fatal(err)
	}
	// the dashboard's container is gone, and flai host starts it again from its record
	if err := writeDashboardRecord(string(sdir), dashboardRecord{Name: "flaiover", Ref: "ghcr.io/bytepunx/flaiover@sha256:rec", Image: "sha256:frec", Publish: "0.0.0.0:4242:3000"}); err != nil {
		t.Fatal(err)
	}
	flai := func(v string) map[string]string { return map[string]string{agentimage.LabelFlai: v} }
	d = &pruneDocker{
		images: []pruneImage{
			{id: "sha256:fold", names: []string{"ghcr.io/bytepunx/flaiover:0.1.0", "ghcr.io/bytepunx/flaiover@sha256:old"}, size: 300_000_000},
			{id: "sha256:frec", names: []string{"ghcr.io/bytepunx/flaiover@sha256:rec"}, size: 310_000_000},
			{id: "sha256:fused", names: []string{"ghcr.io/bytepunx/flaiover:0.0.9"}, size: 290_000_000},
			{id: "sha256:bedrock", names: []string{"flai-agent-bedrock:2.0.0"}, labels: flai("2.0.0"), size: 100},
			{id: imageBaseID, names: []string{imageHarnessRef}, labels: map[string]string{agentimage.LabelFlai: "2.0.0", agentimage.LabelBase: "sha256:bedrock"}, size: 200},
			{id: "sha256:layer", names: []string{imageLayerRef}, labels: map[string]string{agentimage.LabelBase: imageBaseID}, size: 300},
			{id: "sha256:custom", names: []string{"flai-agent-custom:1"}, size: 50},
			{id: "sha256:agentold", names: []string{"flai-agent-claude-code:1.0.0", "ghcr.io/bytepunx/flai-agent-claude-code@sha256:x"}, labels: flai("1.0.0"), size: 1_500_000_000},
			{id: "sha256:untagged", labels: flai("0.9.0"), size: 1_400_000_000},
			{id: "sha256:ubuntu", names: []string{"ubuntu:24.04"}, size: 80_000_000},
		},
		containers: map[string]string{"flaiover-probe": "sha256:fused", "flai-closeout-S-0005-r2": "sha256:layer"},
	}
	return root, cfgPath, d
}

// runHostPrune runs flai host prune with args, with the config file cfgPath
// and docker d, and answers its output and exit code.
func runHostPrune(t *testing.T, root, cfgPath string, d *pruneDocker, args ...string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	a := &app{configPath: cfgPath, cwd: root, runner: d, out: &out, errOut: &errOut}
	c := newRootCmdWith(a)
	c.SetArgs(append([]string{"host", "prune"}, args...))
	code := 0
	if err := c.Execute(); err != nil {
		code = 1
		var ee *exitError
		if errors.As(err, &ee) {
			code = ee.code
		}
		errOut.WriteString(err.Error())
	}
	return out.String(), errOut.String(), code
}

// prunedReport decodes flai host prune --json's output.
func prunedReport(t *testing.T, out string) pruneReport {
	t.Helper()
	var r pruneReport
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("flai host prune --json printed %q: %v", out, err)
	}
	return r
}

// what is each item's ID or path.
func what(items []pruneItem) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Kind+" "+it.ID+it.Path)
	}
	return out
}

// I-0495: the superseded images and finished stories' folders the runbooks
// remove by hand are listed, and what is in use, recorded, needed, or the
// host's own is not.
func TestHostPruneDryRunListsTheLeftoversAndRemovesNothing(t *testing.T) {
	root, cfgPath, d := pruneHost(t)
	out, errOut, code := runHostPrune(t, root, cfgPath, d, "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	r := prunedReport(t, out)
	folder := func(id string) string { return "cache-folder " + filepath.Join(root, ".flai-cache", "agents", id) }
	want := []string{
		"flaiover-image sha256:fold",
		"agent-image sha256:agentold",
		"agent-image sha256:untagged",
		folder("S-0002"), folder("S-0003"), folder("S-0004"), folder("S-0009"),
	}
	if got := what(r.Items); !reflect.DeepEqual(got, want) {
		t.Errorf("listed\n  %q\nwant\n  %q", got, want)
	}
	if !r.DryRun || r.Removed != 0 || r.Failed != 0 || r.Size != 300_000_000+1_500_000_000+1_400_000_000+5+1+1+4 {
		t.Errorf("report = %+v", r)
	}
	for _, it := range r.Items {
		if it.Removed != nil {
			t.Errorf("a dry run says %s was removed or not", it.ID+it.Path)
		}
		if it.Kind == pruneFolder && (it.Project != root || it.StoryStatus == "") {
			t.Errorf("folder item %+v names no project or story status", it)
		}
	}
	if statuses := []string{r.Items[3].StoryStatus, r.Items[4].StoryStatus, r.Items[5].StoryStatus, r.Items[6].StoryStatus}; !reflect.DeepEqual(statuses, []string{"done", "cancelled", "done", "gone"}) {
		t.Errorf("story statuses = %q", statuses)
	}
	for _, line := range d.ran {
		if strings.HasPrefix(line, "docker image rm") {
			t.Errorf("a dry run ran %s", line)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".flai-cache", "agents", "S-0002")); err != nil {
		t.Errorf("a dry run removed a folder: %v", err)
	}
}

func TestHostPruneRemovesWhatItListsAndKeepsTheRest(t *testing.T) {
	root, cfgPath, d := pruneHost(t)
	out, errOut, code := runHostPrune(t, root, cfgPath, d)
	if code != 0 {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	if !strings.Contains(out, "removed 7 of 7 items") || !strings.Contains(out, "agent-image untagged (untagged), 1.4 GB: removed") {
		t.Errorf("output:\n%s", out)
	}
	var left []string
	for _, img := range d.images {
		left = append(left, img.id)
	}
	want := []string{"sha256:frec", "sha256:fused", "sha256:bedrock", imageBaseID, "sha256:layer", "sha256:custom", "sha256:ubuntu"}
	if !reflect.DeepEqual(left, want) {
		t.Errorf("images left = %q, want %q", left, want)
	}
	// by its ID when its names are of one repository, by its names when of two
	for _, rm := range []string{"docker image rm sha256:fold", "docker image rm flai-agent-claude-code:1.0.0 ghcr.io/bytepunx/flai-agent-claude-code@sha256:x", "docker image rm sha256:untagged"} {
		if !slices.Contains(d.ran, rm) {
			t.Errorf("did not run %s: %q", rm, d.ran)
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, ".flai-cache", "agents"))
	if err != nil {
		t.Fatal(err)
	}
	var folders []string
	for _, e := range entries {
		folders = append(folders, e.Name())
	}
	if want := []string{"S-0001", "S-0005", "plan", "reviewer.md"}; !reflect.DeepEqual(folders, want) {
		t.Errorf("folders left = %q, want %q", folders, want)
	}
	// nothing is left to prune
	out, _, code = runHostPrune(t, root, cfgPath, d, "--dry-run")
	if code != 0 || !strings.Contains(out, "nothing to prune") {
		t.Errorf("a second prune: %d %s", code, out)
	}
}

func TestHostPruneReportsARefusalAndRemovesTheOthers(t *testing.T) {
	root, cfgPath, d := pruneHost(t)
	d.refuse = map[string]bool{"sha256:agentold": true}
	out, errOut, code := runHostPrune(t, root, cfgPath, d, "--json")
	if code != 1 || !strings.Contains(errOut, "1 of 7 items were not removed") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	r := prunedReport(t, out)
	if r.Removed != 6 || r.Failed != 1 {
		t.Errorf("report = %+v", r)
	}
	for _, it := range r.Items {
		switch {
		case it.Removed == nil:
			t.Errorf("%s does not say whether it went", it.ID+it.Path)
		case it.ID == "sha256:agentold" && (*it.Removed || !strings.Contains(it.Error, "being used by stopped container")):
			t.Errorf("the refused image: %+v", it)
		case it.ID != "sha256:agentold" && (!*it.Removed || it.Error != ""):
			t.Errorf("%s was not removed: %+v", it.ID+it.Path, it)
		}
	}
	if d.find("sha256:untagged") >= 0 || d.find("sha256:fold") >= 0 {
		t.Error("a refusal stopped the images after it")
	}
}

func TestHostPruneWithNoDashboardRecordKeepsOnlyFlaioverImagesInUse(t *testing.T) {
	root, cfgPath, d := pruneHost(t)
	forgetDashboard(string(serve.DirFor(cfgPath)))
	out, errOut, code := runHostPrune(t, root, cfgPath, d, "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	got := what(prunedReport(t, out).Items)
	if !slices.Contains(got, "flaiover-image sha256:frec") || !slices.Contains(got, "flaiover-image sha256:fold") || slices.Contains(got, "flaiover-image sha256:fused") {
		t.Errorf("listed %q", got)
	}
}

func TestFormatBytesIsInDecimalUnits(t *testing.T) {
	for n, want := range map[int64]string{0: "0 B", 999: "999 B", 1000: "1.0 kB", 1_500_000_000: "1.5 GB"} {
		if got := formatBytes(n); got != want {
			t.Errorf("formatBytes(%d) = %q, want %q", n, got, want)
		}
	}
}
