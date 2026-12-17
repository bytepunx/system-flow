package agentimage

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// flai host prune (ADR-0393 § 3, § 5): the images and containers on this
// host as docker lists them, which agent images no agent needs, and how one
// image is removed, never forced.

// LocalImage is one image on this host as docker image inspect gives it: its
// ID, its names (its RepoTags, then its RepoDigests, none for an untagged
// image), its labels, and its size in bytes.
type LocalImage struct {
	ID     string
	Names  []string
	Labels map[string]string
	Size   int64
}

// Container is one container on this host, running or stopped: its name and
// the ID of the image it was started from.
type Container struct {
	Name  string
	Image string
}

// agentRepositories are the repository prefixes an agent image is named with.
var agentRepositories = []string{"flai-agent-", "ghcr.io/bytepunx/flai-agent-"}

// ListImages is every image on this host, untagged ones included, through
// program, the docker client, by r: docker image ls -q --no-trunc, then one
// docker image inspect of them all. An image removed between the two is left
// out.
func ListImages(r execx.Runner, program string) ([]LocalImage, error) {
	ids, err := r.Run("", program, "image", "ls", "-q", "--no-trunc")
	if err != nil {
		return nil, fmt.Errorf("list the images on this host with %s image ls: %w; check that the Docker daemon is running", program, err)
	}
	unique := uniqueLines(ids)
	if len(unique) == 0 {
		return nil, nil
	}
	out, err := r.Run("", program, append([]string{"image", "inspect", "--format", "{{json .}}"}, unique...)...)
	if err != nil && !onlyGone(out, "no such image") {
		return nil, fmt.Errorf("inspect the images on this host with %s image inspect: %w; check that the Docker daemon is running, then run it again", program, err)
	}
	var images []LocalImage
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var v struct {
			ID          string   `json:"Id"`
			RepoTags    []string `json:"RepoTags"`
			RepoDigests []string `json:"RepoDigests"`
			Size        int64    `json:"Size"`
			Config      struct {
				Labels map[string]string `json:"Labels"`
			} `json:"Config"`
		}
		if err := json.Unmarshal([]byte(line), &v); err != nil {
			return nil, fmt.Errorf("read what %s image inspect says of an image: %w; run %s image inspect on the images %s image ls lists to see what it prints", program, err, program, program)
		}
		images = append(images, LocalImage{ID: v.ID, Names: append(slices.Clone(v.RepoTags), v.RepoDigests...), Labels: v.Config.Labels, Size: v.Size})
	}
	return images, nil
}

// ListContainers is every container on this host, running or stopped,
// through program, the docker client, by r: docker ps -a -q --no-trunc, then
// one docker container inspect of them all. A container removed between the
// two is left out.
func ListContainers(r execx.Runner, program string) ([]Container, error) {
	ids, err := r.Run("", program, "ps", "-a", "-q", "--no-trunc")
	if err != nil {
		return nil, fmt.Errorf("list the containers on this host with %s ps: %w; check that the Docker daemon is running", program, err)
	}
	unique := uniqueLines(ids)
	if len(unique) == 0 {
		return nil, nil
	}
	out, err := r.Run("", program, append([]string{"container", "inspect", "--format", "{{.Image}} {{.Name}}"}, unique...)...)
	if err != nil && !onlyGone(out, "no such container") {
		return nil, fmt.Errorf("inspect the containers on this host with %s container inspect: %w; check that the Docker daemon is running, then run it again", program, err)
	}
	var containers []Container
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 || !strings.HasPrefix(f[0], "sha256:") || !strings.HasPrefix(f[1], "/") {
			continue
		}
		containers = append(containers, Container{Name: strings.TrimPrefix(f[1], "/"), Image: f[0]})
	}
	return containers, nil
}

// uniqueLines are the non-empty lines of out, each once, in their order.
func uniqueLines(out string) []string {
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" && !slices.Contains(lines, line) {
			lines = append(lines, line)
		}
	}
	return lines
}

// onlyGone reports whether every line of out a failed inspect printed that is
// not an object says gone, as docker says of what was removed since it was
// listed.
func onlyGone(out, gone string) bool {
	said := false
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "{") || strings.HasPrefix(line, "sha256:") {
			continue
		}
		if !strings.Contains(strings.ToLower(line), gone) {
			return false
		}
		said = true
	}
	return said
}

// Repository is the repository of image name ref: what comes before its
// @digest, else before a :tag after its last slash, else ref.
func Repository(ref string) string {
	if at := strings.Index(ref, "@"); at >= 0 {
		return ref[:at]
	}
	if colon := strings.LastIndex(ref, ":"); colon > strings.LastIndex(ref, "/") {
		return ref[:colon]
	}
	return ref
}

// IsAgentImage reports whether img is an agent image: one of its names is of
// a repository named flai-agent-* or ghcr.io/bytepunx/flai-agent-*, or it
// carries LabelFlai.
func IsAgentImage(img LocalImage) bool {
	if img.Labels[LabelFlai] != "" {
		return true
	}
	for _, name := range img.Names {
		repo := Repository(name)
		for _, prefix := range agentRepositories {
			if strings.HasPrefix(repo, prefix) {
				return true
			}
		}
	}
	return false
}

// PrunableAgentImages is every agent image of images (IsAgentImage) that
// keep, a set of image IDs, does not hold, nor any image a kept one builds
// on, followed through LabelBase up the chain. They come in images' order,
// save that an image comes before the image it builds on, so that each is
// removed before its base.
func PrunableAgentImages(images []LocalImage, keep map[string]bool) []LocalImage {
	byID := map[string]LocalImage{}
	for _, img := range images {
		byID[img.ID] = img
	}
	kept := map[string]bool{}
	for id := range keep {
		for id != "" && !kept[id] {
			kept[id] = true
			id = imageID(byID[id].Labels[LabelBase])
		}
	}
	var prunable []LocalImage
	for _, img := range images {
		if IsAgentImage(img) && !kept[img.ID] {
			prunable = append(prunable, img)
		}
	}
	return childrenFirst(prunable)
}

// imageID is id with docker's sha256: prefix, as a base label may leave it
// out; "" for none.
func imageID(id string) string {
	if id == "" || strings.HasPrefix(id, "sha256:") {
		return id
	}
	return "sha256:" + id
}

// childrenFirst orders images so that each comes before every image among
// them it builds on (LabelBase), and otherwise keeps their order.
func childrenFirst(images []LocalImage) []LocalImage {
	left := slices.Clone(images)
	var out []LocalImage
	for len(left) > 0 {
		isBase := map[string]bool{}
		for _, img := range left {
			isBase[imageID(img.Labels[LabelBase])] = true
		}
		var rest []LocalImage
		for _, img := range left {
			if isBase[img.ID] {
				rest = append(rest, img)
			} else {
				out = append(out, img)
			}
		}
		if len(rest) == len(left) {
			// a cycle no build makes: keep the order rather than loop
			return append(out, rest...)
		}
		left = rest
	}
	return out
}

// RemoveImage removes img through program, the docker client, by r, never
// forced, so that Docker refuses an image a container uses: by its ID when
// its names are all of one repository or it has none, as Docker removes them
// with it, else by each of its names, as Docker refuses an image named in
// more than one repository by its ID unforced, and drops the image with its
// last name. It answers what Docker said when it refused.
func RemoveImage(r execx.Runner, program string, img LocalImage) error {
	args := []string{"image", "rm", img.ID}
	if repos := repositories(img.Names); len(repos) > 1 {
		args = append([]string{"image", "rm"}, img.Names...)
	}
	if out, err := r.Run("", program, args...); err != nil {
		if said := firstLine(out); said != "" {
			return fmt.Errorf("%s image rm refused it: %s", program, said)
		}
		return fmt.Errorf("%s image rm refused it: %w", program, err)
	}
	return nil
}

// repositories are the repositories of names, each once.
func repositories(names []string) []string {
	var repos []string
	for _, name := range names {
		if repo := Repository(name); !slices.Contains(repos, repo) {
			repos = append(repos, repo)
		}
	}
	return repos
}
