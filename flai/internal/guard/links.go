package guard

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// linkLimit is how many links follow goes through before it takes them for a
// loop, as Linux does.
const linkLimit = 40

// follow is where the absolute path p leads (ADR-0414 § 7): each link in it
// followed, each .. taken from where the links before it lead, and a link
// that leads nowhere yet followed to what it names, since a write through it
// makes that. The part that does not exist is joined on as it stands. false
// when a link cannot be followed: a loop of them, or a folder that cannot be
// read.
func follow(p string) (string, bool) {
	sep := string(filepath.Separator)
	root := filepath.VolumeName(p) + sep
	at, left := root, strings.Split(p[len(filepath.VolumeName(p)):], sep)
	for links := 0; len(left) > 0; {
		part := left[0]
		left = left[1:]
		switch part {
		case "", ".":
			continue
		case "..":
			at = filepath.Dir(at)
			continue
		}
		next := filepath.Join(at, part)
		info, err := os.Lstat(next)
		switch {
		case errors.Is(err, fs.ErrNotExist), err == nil && info.Mode()&fs.ModeSymlink == 0:
			at = next
			continue
		case err != nil:
			return "", false
		}
		to, err := os.Readlink(next)
		if links++; err != nil || links > linkLimit {
			return "", false
		}
		if filepath.IsAbs(to) {
			at = root
		}
		left = append(strings.Split(to, sep), left...)
	}
	return at, true
}

// devices matches the files under /dev that a command may write by name:
// they hold nothing, or are the command's own output, and /dev/stdout and
// /dev/fd/1 lead into the hook's own descriptors, not the command's.
var devices = regexp.MustCompile(`^/dev/(null|stdout|stderr|stdin|tty|zero|full|fd/[0-9]+)$`)

// temporary says whether a file is one a read-only sub-agent, or a strategic
// role whatever its role file says (ADR-0351), may write: one of devices, or
// an absolute path that leads in or under the temporary folder, as follow
// says (ADR-0414 § 7), so that a folder there may be a cp's or mv's
// destination. A relative path resolves inside the checkout, and a variable
// is not expanded, so neither is (ADR-0141).
func temporary(file string) bool {
	if !path.IsAbs(file) {
		return false
	}
	if devices.MatchString(path.Clean(file)) {
		return true
	}
	at, ok := follow(filepath.FromSlash(file))
	return ok && inTemporary(at)
}

// inTemporary says whether at, absolute and with its links followed, is in or
// under /tmp, os.TempDir, or /dev/shm, with theirs followed. An os.TempDir of
// / is not taken as the temporary folder.
func inTemporary(at string) bool {
	return slices.ContainsFunc([]string{"/tmp", "/dev/shm", os.TempDir()}, func(dir string) bool {
		dir, ok := follow(filepath.FromSlash(dir))
		return ok && filepath.Dir(dir) != dir && (at == dir || inside(dir, at))
	})
}

// leads is a file as a refusal of a write to it names it: with where its
// links lead when that is another place, or that they cannot be followed.
func leads(file string) string {
	if !path.IsAbs(file) {
		return file
	}
	at, ok := follow(filepath.FromSlash(file))
	switch {
	case !ok:
		return file + ", whose links cannot be followed"
	case at != filepath.Clean(filepath.FromSlash(file)):
		return file + ", which leads to " + at
	}
	return file
}

// linked are the files a link that ln, or cp with -l or -s, makes leads to,
// given its sources and dest, the last operand or -t's folder: a write
// through the link writes them, and the link is not there to follow when the
// guard reads the line (ADR-0414 § 7). A symbolic link's relative source is
// taken from the folder the link is in, dest itself when folder says dest is
// one, or it is one on the file system. A source that holds an expansion
// stays as it is.
func linked(sources []string, dest string, symbolic, folder bool) []string {
	if !symbolic {
		return sources
	}
	in := dest
	if info, err := os.Stat(dest); !folder && !strings.HasSuffix(dest, "/") && (err != nil || !info.IsDir()) {
		in = path.Dir(dest)
	}
	out := make([]string, len(sources))
	for i, s := range sources {
		out[i] = s
		if !path.IsAbs(s) && !strings.ContainsAny(s, "$`") {
			// not path.Join, which would take a .. before the links are followed
			out[i] = strings.TrimSuffix(in, "/") + "/" + s
		}
	}
	return out
}
