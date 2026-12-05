package hostapi

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/perf"
)

// PathEntry is one folder or file paths.complete offers (S-0872): its path
// relative to the repository, a folder's ending in /.
type PathEntry struct {
	Path string `json:"path"`
	Dir  bool   `json:"dir"`
}

// PathCompletion is what paths.complete answers: the prefix asked, the
// entries that complete it, and whether more matched than the limit let in.
type PathCompletion struct {
	Prefix    string      `json:"prefix"`
	Entries   []PathEntry `json:"entries"`
	Truncated bool        `json:"truncated"`
}

// The number of entries paths.complete answers when the request names none,
// and the most it answers whatever the request names.
const (
	completeLimit    = 20
	completeLimitMax = 200
)

// splitPrefix checks a prefix the dashboard typed and splits it at its last
// slash into the folder it lists, "" for the repository's root, and the
// partial name the entries' next segment starts with. A prefix that is
// absolute, holds a .. segment, a backslash, or a NUL is a bad argument.
func splitPrefix(prefix string) (folder, partial string, e *channel.Error) {
	if strings.HasPrefix(prefix, "/") || filepath.IsAbs(prefix) {
		return "", "", bad("%q is absolute: give a path relative to the repository", prefix)
	}
	if strings.ContainsAny(prefix, "\x00\\") {
		return "", "", bad("%q holds a NUL or a backslash: give a path with forward slashes", prefix)
	}
	if slices.Contains(strings.Split(prefix, "/"), "..") {
		return "", "", bad("%q has a .. segment: give a path inside the repository", prefix)
	}
	i := strings.LastIndex(prefix, "/")
	if i < 0 {
		return "", prefix, nil
	}
	return prefix[:i], prefix[i+1:], nil
}

// completePaths is the entries one level below folder, from the repository's
// file paths listed, whose next segment starts with partial, ignoring case:
// folders first, each ending in /, then files, each group by name, at most
// limit of them.
func completePaths(listed []string, prefix, folder, partial string, limit int) PathCompletion {
	under := ""
	if folder != "" {
		under = folder + "/"
	}
	want := strings.ToLower(partial)
	dirs, files := map[string]bool{}, map[string]bool{}
	for _, p := range listed {
		rest, ok := strings.CutPrefix(p, under)
		if !ok || rest == "" {
			continue
		}
		name, _, isDir := strings.Cut(rest, "/")
		if !strings.HasPrefix(strings.ToLower(name), want) {
			continue
		}
		if isDir {
			dirs[name] = true
		} else {
			files[name] = true
		}
	}
	out := PathCompletion{Prefix: prefix, Entries: []PathEntry{}}
	for _, group := range []struct {
		names map[string]bool
		dir   bool
	}{{dirs, true}, {files, false}} {
		names := make([]string, 0, len(group.names))
		for n := range group.names {
			names = append(names, n)
		}
		slices.Sort(names)
		for _, n := range names {
			if len(out.Entries) == limit {
				out.Truncated = true
				return out
			}
			path := under + n
			if group.dir {
				path += "/"
			}
			out.Entries = append(out.Entries, PathEntry{Path: path, Dir: group.dir})
		}
	}
	return out
}

// listPaths is every file under folder in the repository at root that git
// tracks or would add, untracked ones included and ignored ones left out, each
// relative to the repository.
func listPaths(r execx.Runner, root, folder string) ([]string, error) {
	args := []string{"--literal-pathspecs", "ls-files", "--cached", "--others", "--exclude-standard", "-z"}
	if folder != "" {
		args = append(args, "--", folder+"/")
	}
	out, err := r.Run(root, "git", args...)
	if err != nil {
		return nil, fmt.Errorf("list the repository's files under %q with git ls-files: %w; check that the project's root is a git repository", folder+"/", err)
	}
	var listed []string
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			listed = append(listed, p)
		}
	}
	return listed, nil
}

func pathMethods() map[string]channel.Method {
	return map[string]channel.Method{
		// paths.complete: the folders and files one level below a typed
		// prefix's folder that complete it, for a story's touches (S-0872).
		"paths.complete": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				Prefix string `json:"prefix"`
				Limit  int    `json:"limit"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			folder, partial, e := splitPrefix(in.Prefix)
			if e != nil {
				return nil, e
			}
			limit := in.Limit
			if limit <= 0 {
				limit = completeLimit
			}
			limit = min(limit, completeLimitMax)
			done := perf.Track(ctx, "paths.list")
			listed, err := listPaths(execx.Timed(ctx, execx.System{}), p.Root, folder)
			done()
			if err != nil {
				return nil, failed(err)
			}
			return completePaths(listed, in.Prefix, folder, partial, limit), nil
		},
	}
}
