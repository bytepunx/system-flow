package cmd

import (
	"context"
	"path/filepath"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// installAccepted runs, in the main checkout, the install command of each
// sub-project whose install paths match changed, the repository-relative
// paths the acceptance of it brought into the main branch (ADR-0185). It
// reads the manifest the main checkout holds after the commit, so a
// sub-project's install declared by the accepted change itself counts. A run
// that fails is warned of and recorded; none fails the acceptance, which is
// committed by then.
func (a *app) installAccepted(repo *workitem.Repo, it *workitem.Item, changed []string) []verify.InstallRun {
	if len(changed) == 0 {
		return nil
	}
	m, err := manifest.Load(filepath.Join(repo.MainRoot, manifest.File))
	if err != nil {
		a.logger().Warn("sub-project installs not run after acceptance", "component", "accept", "item", it.ID, "err", err)
		return nil
	}
	runs := verify.RunInstalls(context.Background(), verify.OS{}, m.Projects, repo.MainRoot, changed, a.errOut)
	for _, r := range runs {
		if !r.OK {
			a.logger().Warn("sub-project install failed after acceptance", append([]any{"component", "accept", "item", it.ID}, r.LogAttrs()...)...)
		}
	}
	return runs
}
