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
// default tier when the manifest declares none, with their queue and when as
// the checkout's workflow file leaves them (ADR-0359 §5): while it gives none
// of ADR-0312's keys, or there is none, both as the manifest gives them; once
// it gives any (QueueKeysHonoured false), no Queue on a tier that gives no
// When, a queue tier that gives When keeping both; and once any transition's
// verify gives when, neither on any tier, which the caller gives back from
// that when with WithWhen. It refuses a manifest it cannot read and tiers
// that are not valid, naming what to fix.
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
	switch tierKeys(root, m.Layout["design"]) {
	case keysOfQueueWithWhen:
		// a queue tier that gives when stays honoured until the file gives
		// verify.when, so that the project runs what it ran before
		// (ADR-0323 §1, ADR-0359 §5)
		for i := range out {
			if len(out[i].When) == 0 {
				out[i].Queue = false
			}
		}
	case keysIgnored:
		// the file's verify.when says what they said (ADR-0359 §5)
		for i := range out {
			out[i].Queue, out[i].When = false, nil
		}
	}
	return out, nil
}

// The three steps of the tiers' queue and when's retirement (ADR-0359 §5).
const (
	// keysAll: the workflow file gives none of ADR-0312's keys, or there is
	// none, so both are honoured.
	keysAll = iota
	// keysOfQueueWithWhen: the file gives ADR-0312's keys but no
	// verify.when, so queue is honoured only beside when.
	keysOfQueueWithWhen
	// keysIgnored: a transition's verify gives when, so neither is.
	keysIgnored
)

// tierKeys is the step of the retirement the checkout at root, whose design
// folder is design, is at. A workflow file flai cannot read honours both, as
// the baseline it then runs does.
func tierKeys(root, design string) int {
	w, err := workflow.Load(root, design)
	switch {
	case err != nil || w == nil || !w.UsesSuiteKeys():
		return keysAll
	case w.GivesVerifyWhen():
		return keysIgnored
	}
	return keysOfQueueWithWhen
}

// QueueKeysHonoured reports whether the checkout at root honours the queue of
// its tiers that give no when (ADR-0323 §2): while its workflow file gives
// none of ADR-0312's keys, or it has none, so that it runs what it ran
// before; not once its file gives any, which then decides what runs. A queue
// tier that gives when is honoured until a transition's verify gives when
// (ADR-0323 §1, ADR-0359 §5), as CheckoutTiers reads them. A manifest or a
// workflow file flai cannot read honours them, as the baseline it then runs
// does: flai check refuses the file, and the tiers still run.
func QueueKeysHonoured(root string) bool {
	m, err := manifest.Load(filepath.Join(root, "system-flow.yaml"))
	return err != nil || keysHonoured(root, m.Layout["design"])
}

// keysHonoured is QueueKeysHonoured for the checkout at root whose design
// folder is design.
func keysHonoured(root, design string) bool { return tierKeys(root, design) == keysAll }

// WithWhen are tiers with the queue and when a verify's when gives them
// (ADR-0359 §3): each tier that is not manual of a suite when names gets
// Queue and that suite's patterns as its When, so that ADR-0174's queued
// tiers, ADR-0233's matching, and ADR-0221's queue_tiers judge it as they
// judge a queue tier. A tier of a suite when does not name is kept as it is.
// The tiers given are not changed; with no when they are returned as given.
func WithWhen(tiers []Tier, when map[string][]string) []Tier {
	if len(when) == 0 {
		return tiers
	}
	out := slices.Clone(tiers)
	for i := range out {
		patterns, ok := when[out[i].SuiteOrName()]
		if !ok || out[i].Manual {
			continue
		}
		out[i].Queue = true
		out[i].When = slices.Clone(patterns)
	}
	return out
}
