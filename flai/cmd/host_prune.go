package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/agentimage"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// flai host prune removes the flaiover images the dashboard does not run,
// the agent images no served project needs, and finished stories' agent
// cache folders (ADR-0393).

// The kinds of item flai host prune removes.
const (
	pruneFlaiover = "flaiover-image"
	pruneAgent    = "agent-image"
	pruneFolder   = "cache-folder"
)

// pruneItem is one thing flai host prune removes: its kind; an image's ID
// and names, or a folder's path, project, story, and the story's status
// (gone when no file of it is left); its size in bytes, Docker's for an
// image, the total of its files for a folder; and, after a removal, whether
// it went and Docker's or the file system's reason when it did not.
type pruneItem struct {
	Kind        string   `json:"kind"`
	ID          string   `json:"id,omitempty"`
	Names       []string `json:"names,omitempty"`
	Path        string   `json:"path,omitempty"`
	Project     string   `json:"project,omitempty"`
	Story       string   `json:"story,omitempty"`
	StoryStatus string   `json:"story_status,omitempty"`
	Size        int64    `json:"size"`
	Removed     *bool    `json:"removed,omitempty"`
	Error       string   `json:"error,omitempty"`

	image agentimage.LocalImage
}

// pruneReport is what flai host prune prints: whether it only listed, each
// item, their total size, and how many went and how many did not.
type pruneReport struct {
	DryRun  bool        `json:"dry_run"`
	Items   []pruneItem `json:"items"`
	Size    int64       `json:"size"`
	Removed int         `json:"removed"`
	Failed  int         `json:"failed"`
}

// storyIDName is the name of a story's agent cache folder.
var storyIDName = regexp.MustCompile(`^S-\d{3,}$`)

// storyIDFile is the story ID an item file's name begins with.
var storyIDFile = regexp.MustCompile(`^(S-\d{3,})(?:[-.]|$)`)

func newHostPruneCmd(a *app) *cobra.Command {
	var dryRun bool
	c := &cobra.Command{
		Use:   "prune",
		Short: "Remove the flaiover images the dashboard does not run, the agent images no served project needs, and finished stories' agent cache folders",
		Long: `flai host prune lists what it removes, across every project flai serve
serves, and removes it (ADR-0393); --dry-run lists it and removes nothing.

  flaiover-image  every local image of the repository the dashboard's record
                  names (ghcr.io/bytepunx/flaiover with no record), except the
                  image the record holds, which flai host starts again, and
                  any image a container, running or stopped, uses
  agent-image     every local image named flai-agent-* or
                  ghcr.io/bytepunx/flai-agent-*, or labelled
                  dev.system-flow.flai, untagged ones included, except those
                  a served project's agents need (as flai image status lists
                  them), every image a harness names with --image, the images
                  those build on (dev.system-flow.base), and any image a
                  container uses
  cache-folder    each .flai-cache/agents/<S-nnnn> of a served project whose
                  story is done, cancelled, archived, or gone, and that no
                  container of that story (flai-agent-<story>-*,
                  flai-closeout-<story>-*, flai-check-<story>-*) mounts; a
                  folder of any other name, a role's, stays

An image goes with docker image rm, never forced, so Docker refuses one a
container has started on since; a folder goes with the files under it. A
refusal is reported for that item and the others still go. It exits 1 when
something it listed was not removed, and 0 otherwise, also with nothing to
remove. --json prints each item with its kind, its ID and names or its path,
project, and story, its size in bytes, and after a removal whether it went and
why not.`,
		Example: `  flai host prune --dry-run   # what would go, and its size
  flai host prune             # remove it
  flai host prune --dry-run --json`,
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return a.hostPrune(dryRun)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "list what would be removed and remove nothing")
	return c
}

// hostPrune lists what flai host prune removes and, unless dryRun, removes
// it, printing each item and the total; it exits 1 when one was not removed.
func (a *app) hostPrune(dryRun bool) error {
	if err := a.requireDocker(); err != nil {
		return err
	}
	items, err := a.prunable()
	if err != nil {
		return err
	}
	report := pruneReport{DryRun: dryRun, Items: items}
	for i := range report.Items {
		it := &report.Items[i]
		report.Size += it.Size
		if dryRun {
			continue
		}
		err := a.removePruned(*it)
		removed := err == nil
		it.Removed = &removed
		if err != nil {
			it.Error = err.Error()
			report.Failed++
		} else {
			report.Removed++
		}
	}
	if a.jsonOut {
		if err := a.printJSON(report); err != nil {
			return err
		}
	} else {
		writePruneReport(a.out, report)
	}
	if report.Failed > 0 {
		return &exitError{code: 1, msg: fmt.Sprintf("%d of %d items were not removed, each for the reason its line gives; mend that, or leave the item, and run flai host prune again", report.Failed, len(report.Items))}
	}
	return nil
}

// removePruned removes it: an image by agentimage.RemoveImage, a folder with
// the files under it.
func (a *app) removePruned(it pruneItem) error {
	if it.Kind == pruneFolder {
		if err := os.RemoveAll(it.Path); err != nil {
			return fmt.Errorf("remove %s: %w", it.Path, err)
		}
		return nil
	}
	return agentimage.RemoveImage(a.runner, "docker", it.image)
}

// prunable is every item flai host prune removes now: the flaiover images,
// then the agent images, then the cache folders.
func (a *app) prunable() ([]pruneItem, error) {
	cfg, _, err := a.loadConfig()
	if err != nil {
		return nil, err
	}
	served, err := a.serveDir().Projects()
	if err != nil {
		return nil, fmt.Errorf("read the projects flai serve serves: %w; mend or remove that file, then run flai host prune again", err)
	}
	images, err := agentimage.ListImages(a.runner, "docker")
	if err != nil {
		return nil, err
	}
	containers, err := agentimage.ListContainers(a.runner, "docker")
	if err != nil {
		return nil, err
	}
	inUse := map[string]bool{}
	for _, c := range containers {
		inUse[c.Image] = true
	}
	var projects []*workitem.Repo
	for _, e := range served {
		if _, err := os.Stat(e.Root); errors.Is(err, fs.ErrNotExist) {
			a.logger().Info("a served project's folder is gone: nothing of it is pruned", "component", "host", "root", e.Root)
			continue
		}
		repo, err := workitem.Open(e.Root)
		if err != nil {
			return nil, fmt.Errorf("open the served project at %s: %w; mend what flai check names there, then run flai host prune again", e.Root, err)
		}
		projects = append(projects, repo)
	}

	record, recorded := readDashboardRecord(string(a.serveDir()))
	items := prunableFlaiover(images, record, recorded, inUse)

	keep, err := a.agentImagesKept(cfg, projects)
	if err != nil {
		return nil, err
	}
	maps.Copy(keep, inUse)
	for _, img := range agentimage.PrunableAgentImages(withoutFlaiover(images, record, recorded), keep) {
		items = append(items, imageItem(pruneAgent, img))
	}

	for _, repo := range projects {
		folders, err := prunableFolders(repo, containers)
		if err != nil {
			return nil, err
		}
		items = append(items, folders...)
	}
	return items, nil
}

// flaioverRepository is the repository whose images are the dashboard's: the
// one record's reference names, else the signed image's.
func flaioverRepository(record dashboardRecord, recorded bool) string {
	if recorded {
		return agentimage.Repository(record.Ref)
	}
	return signedDashboardImage
}

// isFlaiover reports whether one of img's names is of repository repo.
func isFlaiover(img agentimage.LocalImage, repo string) bool {
	return slices.ContainsFunc(img.Names, func(n string) bool { return agentimage.Repository(n) == repo })
}

// prunableFlaiover is each image of images of the dashboard's repository,
// except the image record holds, by its ID or its reference, and those inUse
// holds the ID of.
func prunableFlaiover(images []agentimage.LocalImage, record dashboardRecord, recorded bool, inUse map[string]bool) []pruneItem {
	repo := flaioverRepository(record, recorded)
	var items []pruneItem
	for _, img := range images {
		if !isFlaiover(img, repo) || inUse[img.ID] {
			continue
		}
		if recorded && (img.ID == record.Image || slices.Contains(img.Names, record.Ref)) {
			continue
		}
		items = append(items, imageItem(pruneFlaiover, img))
	}
	return items
}

// withoutFlaiover is images less those of the dashboard's repository, so that
// no image is listed twice.
func withoutFlaiover(images []agentimage.LocalImage, record dashboardRecord, recorded bool) []agentimage.LocalImage {
	repo := flaioverRepository(record, recorded)
	return slices.DeleteFunc(slices.Clone(images), func(img agentimage.LocalImage) bool { return isFlaiover(img, repo) })
}

// imageItem is img as an item of kind.
func imageItem(kind string, img agentimage.LocalImage) pruneItem {
	return pruneItem{Kind: kind, ID: img.ID, Names: img.Names, Size: img.Size, image: img}
}

// agentImagesKept is the IDs of the agent images no prune removes: each image
// the agents of projects need, as flai image status lists them, and each image
// a harness of the host names with --image, served project or not.
func (a *app) agentImagesKept(cfg config.Config, projects []*workitem.Repo) (map[string]bool, error) {
	refs := hostImageRefs(cfg.Agent)
	for _, repo := range projects {
		agents, err := projectAgents(repo)
		if err != nil {
			return nil, fmt.Errorf("the served project at %s: %w", mainRootOf(repo), err)
		}
		for _, img := range agentimage.Needed(repo.Manifest, agents, imageResolver(cfg.Agent, mainRootOf(repo))) {
			refs = append(refs, img.Ref)
		}
	}
	inspect := agentimage.Docker(a.runner, "docker")
	keep := map[string]bool{}
	for _, ref := range refs {
		info, present, err := inspect(ref)
		if err != nil {
			return nil, err
		}
		if present {
			keep[info.ID] = true
		}
	}
	return keep, nil
}

// hostImageRefs is every image a harness of agent names with --image, the
// host-wide harnesses' and each project's own, each once, in byte order.
func hostImageRefs(agent config.AgentStart) []string {
	set := map[string]bool{}
	add := func(harnesses map[string]config.HarnessHost) {
		for _, h := range harnesses {
			for _, ref := range h.Images {
				if ref != "" {
					set[ref] = true
				}
			}
		}
	}
	add(agent.Harnesses)
	for _, p := range agent.Projects {
		add(p.Harnesses)
	}
	return slices.Sorted(maps.Keys(set))
}

// prunableFolders is each agent cache folder of repo named by a story ID
// whose story is done, cancelled, archived, or gone, and that no container
// of containers is that story's. A story whose file cannot be read keeps its
// folder.
func prunableFolders(repo *workitem.Repo, containers []agentimage.Container) ([]pruneItem, error) {
	root := mainRootOf(repo)
	dir := filepath.Dir(harness.ContainerCache(root, "S-0000"))
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the agent cache folders of %s: %w; check that it can be read", dir, err)
	}
	items, err := repo.List(true)
	if err != nil {
		return nil, fmt.Errorf("list the stories of the served project at %s: %w; mend what flai check names there, then run flai host prune again", root, err)
	}
	finished := map[string]string{} // story ID -> its status, closed or archived
	open := map[string]bool{}
	for _, it := range items {
		switch {
		case it.Type != workitem.Story:
		case it.Archived || it.Closed():
			finished[it.ID] = it.Status
		default:
			open[it.ID] = true
		}
	}
	for _, u := range repo.Unreadable() {
		if m := storyIDFile.FindStringSubmatch(filepath.Base(u.Path)); m != nil {
			open[m[1]] = true
		}
	}
	var out []pruneItem
	for _, e := range entries {
		id := e.Name()
		if !e.IsDir() || !storyIDName.MatchString(id) || open[id] || storyContainer(containers, id) {
			continue
		}
		status, ok := finished[id]
		if !ok {
			status = "gone"
		}
		path := harness.ContainerCache(root, id)
		out = append(out, pruneItem{Kind: pruneFolder, Path: path, Project: root, Story: id, StoryStatus: status, Size: folderSize(path)})
	}
	return out, nil
}

// storyContainer reports whether a container of containers is story's: named
// flai-<purpose>-<story>, or that followed by - and its session.
func storyContainer(containers []agentimage.Container, story string) bool {
	return slices.ContainsFunc(containers, func(c agentimage.Container) bool {
		return strings.HasPrefix(c.Name, "flai-") && (strings.HasSuffix(c.Name, "-"+story) || strings.Contains(c.Name, "-"+story+"-"))
	})
}

// folderSize is the total size of the files under path, those it can read.
func folderSize(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, ierr := d.Info(); ierr == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

// writePruneReport writes r as one line per item and a total.
func writePruneReport(w io.Writer, r pruneReport) {
	if len(r.Items) == 0 {
		fmt.Fprintln(w, "nothing to prune: no image or agent cache folder is left over")
		return
	}
	for _, it := range r.Items {
		what := it.Path + " (" + it.Story + " " + it.StoryStatus + ")"
		if it.Kind != pruneFolder {
			what = short(strings.TrimPrefix(it.ID, "sha256:"))
			if len(it.Names) > 0 {
				what += " " + strings.Join(it.Names, ", ")
			} else {
				what += " (untagged)"
			}
		}
		state := ""
		switch {
		case it.Removed == nil:
		case *it.Removed:
			state = ": removed"
		default:
			state = ": not removed: " + it.Error
		}
		fmt.Fprintf(w, "%s %s, %s%s\n", it.Kind, what, formatBytes(it.Size), state)
	}
	if r.DryRun {
		fmt.Fprintf(w, "would remove %d items, %s (flai host prune removes them)\n", len(r.Items), formatBytes(r.Size))
		return
	}
	fmt.Fprintf(w, "removed %d of %d items, %s listed\n", r.Removed, len(r.Items), formatBytes(r.Size))
}

// formatBytes is n bytes in decimal units, as Docker shows sizes.
func formatBytes(n int64) string {
	const unit = 1000
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	v, units := float64(n)/unit, []string{"kB", "MB", "GB", "TB"}
	i := 0
	for v >= unit && i < len(units)-1 {
		v /= unit
		i++
	}
	return fmt.Sprintf("%.1f %s", v, units[i])
}
