package docedit

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// confine refuses abs, the path clean under root, when its real location,
// with every link on the way followed, lies outside root's real location,
// so that a link committed under the design or docs folder cannot lead a
// read or a save out of the checkout (I-0392), as hostapi/docs.go confines
// doc.get. A path not there yet is judged by its deepest part that is there,
// the folder a create would make it in. A link that stays inside root is
// followed.
func confine(root, abs, clean string) error {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("resolve the checkout %s to reach %s: %w", root, clean, err)
	}
	at, err := deepest(abs)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", clean, err)
	}
	resolved, err := filepath.EvalSymlinks(at)
	if err != nil {
		return fmt.Errorf("%s is a link that leads nowhere; remove or fix the link in the repository", clean)
	}
	if resolved != realRoot && !strings.HasPrefix(resolved, realRoot+string(filepath.Separator)) {
		// The link's target is left out: it is a path on the host that the
		// caller, such as the dashboard, has no business learning.
		return fmt.Errorf("%s leads outside the repository through a link; flai reaches only files inside the checkout, so replace the link with the file", clean)
	}
	return nil
}

// deepest is the deepest part of the path abs that is there, a link that
// leads nowhere among them.
func deepest(abs string) (string, error) {
	for at := abs; ; at = filepath.Dir(at) {
		_, err := os.Lstat(at)
		if err == nil || errors.Is(err, fs.ErrNotExist) && at == filepath.Dir(at) {
			return at, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
}

// leads is where the path abs leads with every link on the way followed, its
// part that is not there joined on as it stands.
func leads(abs string) (string, error) {
	at, err := deepest(abs)
	if err != nil {
		return "", err
	}
	rest, err := filepath.Rel(at, abs)
	if err != nil {
		return "", err
	}
	to, err := filepath.EvalSymlinks(at)
	return filepath.Join(to, rest), err
}
