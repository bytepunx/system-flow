package serve

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// The repository flai and flaiover are made in, whose project takes the
// issues of what they cannot do (S-0978).
const (
	upstreamOwner = "bytepunx"
	upstreamName  = "system-flow"
)

// ErrNoUpstream is that none of the projects served on this host is the
// system-flow project.
var ErrNoUpstream = errors.New("no system-flow project is served on this host")

// IsUpstream reports whether m is the system-flow project's manifest: its
// repo names github.com/bytepunx/system-flow, as an https, ssh, or
// git@github.com: address, with or without .git.
func IsUpstream(m *manifest.Manifest) bool {
	owner, name, err := forge.ParseGitHubRemote(strings.TrimSpace(m.Repo))
	return err == nil && strings.EqualFold(owner, upstreamOwner) && strings.EqualFold(name, upstreamName)
}

// Upstream is the first of roots, the main checkouts of the projects served
// on this host, whose project is the system-flow project. With none it is an
// ErrNoUpstream, which names the projects whose manifest does not load, since
// the system-flow project could be one of them.
func Upstream(roots []string) (string, error) {
	var unread []string
	for _, root := range roots {
		m, err := manifest.Load(filepath.Join(root, manifest.File))
		if err != nil {
			unread = append(unread, root)
			continue
		}
		if IsUpstream(&m) {
			return root, nil
		}
	}
	if len(unread) > 0 {
		return "", fmt.Errorf("%w whose %s loads; it does not load in %s", ErrNoUpstream, manifest.File, strings.Join(unread, ", "))
	}
	return "", ErrNoUpstream
}
