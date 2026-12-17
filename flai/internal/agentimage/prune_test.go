package agentimage

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// pruneRunner answers each docker run whose arguments begin with a key of
// answers with that answer, and records every run.
type pruneRunner struct {
	answers map[string]pruneAnswer
	runs    []string
}

type pruneAnswer struct {
	out string
	err error
}

func (r *pruneRunner) Run(_, name string, args ...string) (string, error) {
	line := name + " " + strings.Join(args, " ")
	r.runs = append(r.runs, line)
	for prefix, a := range r.answers {
		if strings.HasPrefix(line, prefix) {
			return a.out, a.err
		}
	}
	return "", nil
}

func (r *pruneRunner) RunInput(dir, name, _ string, args ...string) (string, error) {
	return r.Run(dir, name, args...)
}

func (r *pruneRunner) LookPath(name string) (string, error) { return "/usr/bin/" + name, nil }

func TestRepositoryIsTheNameLessItsTagOrDigest(t *testing.T) {
	for ref, want := range map[string]string{
		"flai-agent-claude-code:local":                "flai-agent-claude-code",
		"ghcr.io/bytepunx/flaiover@sha256:abc":        "ghcr.io/bytepunx/flaiover",
		"localhost:5000/flai-agent-claude-code:1.2.0": "localhost:5000/flai-agent-claude-code",
		"localhost:5000/flai-agent-claude-code":       "localhost:5000/flai-agent-claude-code",
		"ghcr.io/bytepunx/flai-agent-claude-code":     "ghcr.io/bytepunx/flai-agent-claude-code",
	} {
		if got := Repository(ref); got != want {
			t.Errorf("Repository(%q) = %q, want %q", ref, got, want)
		}
	}
}

func TestAnAgentImageIsOneByItsNameOrItsLabel(t *testing.T) {
	for _, c := range []struct {
		img  LocalImage
		want bool
	}{
		{LocalImage{Names: []string{"flai-agent-claude-code:1.0.0"}}, true},
		{LocalImage{Names: []string{"ghcr.io/bytepunx/flai-agent-bedrock@sha256:1"}}, true},
		{LocalImage{Labels: map[string]string{LabelFlai: "1.0.0"}}, true},
		{LocalImage{Names: []string{"ghcr.io/bytepunx/flaiover:0.2.0"}}, false},
		{LocalImage{Names: []string{"example.com/flai-agent-x:1"}}, false},
		{LocalImage{}, false},
	} {
		if got := IsAgentImage(c.img); got != c.want {
			t.Errorf("IsAgentImage(%+v) = %v, want %v", c.img, got, c.want)
		}
	}
}

// I-0495: the agent images a flai release or a rebuild replaced are listed,
// and those an agent needs, what they build on, and others' images are not.
func TestPrunableAgentImagesKeepWhatIsNeededAndItsBases(t *testing.T) {
	images := []LocalImage{
		{ID: "sha256:oldbase", Names: []string{"flai-agent-bedrock:1.0.0"}, Labels: map[string]string{LabelFlai: "1.0.0"}},
		{ID: "sha256:old", Names: []string{"flai-agent-claude-code:1.0.0"}, Labels: map[string]string{LabelFlai: "1.0.0", LabelBase: "sha256:oldbase"}},
		{ID: "sha256:base", Names: []string{"flai-agent-bedrock:2.0.0"}, Labels: map[string]string{LabelFlai: "2.0.0"}},
		{ID: "sha256:cc", Names: []string{"flai-agent-claude-code:local", "ghcr.io/bytepunx/flai-agent-claude-code@sha256:x"}, Labels: map[string]string{LabelFlai: "2.0.0", LabelBase: "base"}},
		{ID: "sha256:layer", Names: []string{"flai-agent-t-claude-code:local"}, Labels: map[string]string{LabelBase: "sha256:cc"}},
		{ID: "sha256:untagged", Labels: map[string]string{LabelFlai: "0.9.0"}},
		{ID: "sha256:inuse", Names: []string{"flai-agent-claude-code:0.8.0"}},
		{ID: "sha256:ubuntu", Names: []string{"ubuntu:24.04"}},
	}
	keep := map[string]bool{"sha256:layer": true, "sha256:inuse": true}
	got := PrunableAgentImages(images, keep)
	var ids []string
	for _, img := range got {
		ids = append(ids, img.ID)
	}
	// the old claude-code image before the bedrock image it builds on
	want := []string{"sha256:old", "sha256:untagged", "sha256:oldbase"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("prunable = %v, want %v", ids, want)
	}
}

func TestListImagesReadsEveryImageOnceAndLeavesOutOneGoneMeanwhile(t *testing.T) {
	r := &pruneRunner{answers: map[string]pruneAnswer{
		"docker image ls": {out: "sha256:a\nsha256:b\nsha256:a\nsha256:gone\n"},
		"docker image inspect --format {{json .}} sha256:a sha256:b sha256:gone": {
			out: `{"Id":"sha256:a","RepoTags":["flai-agent-claude-code:local"],"RepoDigests":["ghcr.io/bytepunx/flai-agent-claude-code@sha256:x"],"Size":1200,"Config":{"Labels":{"dev.system-flow.flai":"1.0.0"}}}
{"Id":"sha256:b","RepoTags":[],"RepoDigests":[],"Size":5,"Config":{"Labels":null}}
Error: No such image: sha256:gone`,
			err: errors.New("exit status 1"),
		},
	}}
	got, err := ListImages(r, "docker")
	if err != nil {
		t.Fatal(err)
	}
	want := []LocalImage{
		{ID: "sha256:a", Names: []string{"flai-agent-claude-code:local", "ghcr.io/bytepunx/flai-agent-claude-code@sha256:x"}, Labels: map[string]string{LabelFlai: "1.0.0"}, Size: 1200},
		{ID: "sha256:b", Names: []string{}, Size: 5},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("images = %+v, want %+v", got, want)
	}
}

func TestListImagesFailsWhenDockerCannotSay(t *testing.T) {
	r := &pruneRunner{answers: map[string]pruneAnswer{
		"docker image ls": {out: "Cannot connect to the Docker daemon", err: errors.New("exit status 1")},
	}}
	if _, err := ListImages(r, "docker"); err == nil || !strings.Contains(err.Error(), "daemon is running") {
		t.Errorf("a daemon down did not fail the list: %v", err)
	}
}

func TestListContainersNamesEachContainerAndItsImage(t *testing.T) {
	r := &pruneRunner{answers: map[string]pruneAnswer{
		"docker ps -a -q --no-trunc": {out: "c1\nc2\nc3\n"},
		"docker container inspect":   {out: "sha256:f /flaiover\nsha256:a /flai-agent-S-0001-x\nError: No such container: c3", err: errors.New("exit status 1")},
	}}
	got, err := ListContainers(r, "docker")
	if err != nil {
		t.Fatal(err)
	}
	want := []Container{{Name: "flaiover", Image: "sha256:f"}, {Name: "flai-agent-S-0001-x", Image: "sha256:a"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("containers = %+v, want %+v", got, want)
	}
}

func TestRemoveImageGoesByIDOrByNamesAcrossRepositoriesNeverForced(t *testing.T) {
	r := &pruneRunner{}
	if err := RemoveImage(r, "docker", LocalImage{ID: "sha256:a", Names: []string{"flai-agent-claude-code:1.0.0", "flai-agent-claude-code:local"}}); err != nil {
		t.Fatal(err)
	}
	if err := RemoveImage(r, "docker", LocalImage{ID: "sha256:b", Names: []string{"flai-agent-claude-code:local", "ghcr.io/bytepunx/flai-agent-claude-code@sha256:x"}}); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"docker image rm sha256:a",
		"docker image rm flai-agent-claude-code:local ghcr.io/bytepunx/flai-agent-claude-code@sha256:x",
	}
	if !reflect.DeepEqual(r.runs, want) {
		t.Errorf("runs = %q, want %q", r.runs, want)
	}
	refuse := &pruneRunner{answers: map[string]pruneAnswer{"docker image rm": {out: "Error response from daemon: conflict: unable to delete a (cannot be forced) - image is being used by running container 1", err: errors.New("exit status 1")}}}
	if err := RemoveImage(refuse, "docker", LocalImage{ID: "sha256:a"}); err == nil || !strings.Contains(err.Error(), "being used by running container") {
		t.Errorf("a refusal was not answered with what Docker said: %v", err)
	}
}
