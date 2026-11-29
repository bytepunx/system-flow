package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// FromManifest is the manifest's test tiers as a run takes them, in order.
func FromManifest(tiers []manifest.TestTier) []Tier {
	out := make([]Tier, 0, len(tiers))
	for _, t := range tiers {
		out = append(out, Tier{
			Name:       t.Name,
			Command:    slices.Clone(t.Command),
			Dir:        t.Dir,
			Paths:      slices.Clone(t.Paths),
			Format:     t.FormatOrDefault(),
			Suite:      strings.TrimSpace(t.Suite),
			AllOnly:    t.AllOnly,
			AllCommand: slices.Clone(t.AllCommand),
			FixCommand: slices.Clone(t.FixCommand),
			Covers:     slices.Clone(t.Covers),
			Queue:      t.Queue,
			Manual:     t.Manual,
			When:       slices.Clone(t.When),
			Parallel:   t.Parallel,
		})
	}
	return out
}

// CheckoutTiers are the test tiers in the manifest of the checkout at root,
// a story's worktree as its branch has them or the main checkout, or the
// default tier when the manifest declares none, a tier that gives no When
// giving no Queue unless the checkout honours the keys (QueueKeysHonoured);
// a queue tier that gives When keeps both. It refuses a manifest it cannot
// read and tiers that are not valid, naming what to fix.
func CheckoutTiers(root string) ([]Tier, error) { return CheckoutTiersFor(root, nil, "") }

// CheckoutTiersFor is CheckoutTiers for the flai at version running, asking
// git through r. When the tiers are not valid and running is older than the
// newest flai release reachable from the checkout's HEAD, the refusal says
// so and names the upgrade instead of the fix, since the manifest's tests
// may use what this flai does not know (ADR-0158, I-0141). With no runner,
// a running version that is not a release, or no newer release, it refuses
// as CheckoutTiers does.
func CheckoutTiersFor(root string, r execx.Runner, running string) ([]Tier, error) {
	m, err := manifest.Load(filepath.Join(root, "system-flow.yaml"))
	if err != nil {
		return nil, fmt.Errorf("read the test tiers: %w", err)
	}
	tiers, err := m.TestTiers(os.DirFS(root))
	if err != nil {
		if out := release.FlaiOutdated(r, root, running); out != nil {
			return nil, fmt.Errorf("the manifest's tests are not valid for this flai, so no tier runs: %w; this flai is %s, older than flai %s in the project's history, so the manifest's tests may use what this flai does not know: upgrade it with %s",
				err, out.Running, out.Newest, out.Upgrade)
		}
		return nil, fmt.Errorf("the manifest's tests are not valid, so no tier runs: %w; fix them with flai manifest set tests='<JSON list>'", err)
	}
	out := FromManifest(tiers)
	if !keysHonoured(root, m.Layout["design"]) {
		// a queue tier that gives when stays honoured: the workflow file
		// cannot say what its when says (ADR-0323 §1, TH-1336)
		for i := range out {
			if len(out[i].When) == 0 {
				out[i].Queue = false
			}
		}
	}
	return out, nil
}

// QueueKeysHonoured reports whether the checkout at root honours the queue of
// its tiers that give no when (ADR-0323 §2): while its workflow file gives
// none of ADR-0312's keys, or it has none, so that it runs what it ran
// before; not once its file gives any, which then decides what runs. A queue
// tier that gives when is honoured either way (ADR-0323 §1). A manifest or a
// workflow file flai cannot read honours them, as the baseline it then runs
// does: flai check refuses the file, and the tiers still run.
func QueueKeysHonoured(root string) bool {
	m, err := manifest.Load(filepath.Join(root, "system-flow.yaml"))
	return err != nil || keysHonoured(root, m.Layout["design"])
}

// keysHonoured is QueueKeysHonoured for the checkout at root whose design
// folder is design.
func keysHonoured(root, design string) bool {
	w, err := workflow.Load(root, design)
	return err != nil || w == nil || !w.UsesSuiteKeys()
}
