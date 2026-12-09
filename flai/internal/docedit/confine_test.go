package docedit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// link makes a symbolic link at path to target, with the folders path lacks.
func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

// I-0392: confine judges a path by its real location, every link followed,
// against the checkout's real location; a path not there yet by its deepest
// part that is.
func TestConfine(t *testing.T) {
	outside := t.TempDir()
	put(t, filepath.Join(outside, "secret.txt"), "secret\n")
	base := t.TempDir()
	root := filepath.Join(base, "checkout")
	put(t, filepath.Join(root, "design/system/palette.json"), "{}\n")
	link(t, filepath.Join(outside, "secret.txt"), filepath.Join(root, "design/out.txt"))
	link(t, outside, filepath.Join(root, "design/away"))
	link(t, "system/palette.json", filepath.Join(root, "design/inside.json"))
	link(t, "../design/system", filepath.Join(root, "docs/system"))
	link(t, filepath.Join(outside, "gone.txt"), filepath.Join(root, "design/dangling.txt"))
	// The checkout reached through a link of its own is still the checkout.
	link(t, root, filepath.Join(base, "via"))

	for _, c := range []struct {
		root, clean, refused string
	}{
		{root, "design/system/palette.json", ""},
		{root, "design/inside.json", ""},
		{root, "design/system/new/notes.json", ""},
		{root, "docs/system/palette.json", ""},
		{filepath.Join(base, "via"), "design/system/palette.json", ""},
		{root, "design/out.txt", "leads outside the repository through a link"},
		{root, "design/away/secret.txt", "leads outside the repository through a link"},
		{root, "design/away/new/notes.json", "leads outside the repository through a link"},
		{root, "design/dangling.txt", "is a link that leads nowhere"},
	} {
		err := confine(c.root, filepath.Join(c.root, filepath.FromSlash(c.clean)), c.clean)
		switch {
		case c.refused == "" && err != nil:
			t.Errorf("%s under %s is reached: %v", c.clean, c.root, err)
		case c.refused != "" && (err == nil || !strings.Contains(err.Error(), c.refused)):
			t.Errorf("%s under %s is refused with %q: %v", c.clean, c.root, c.refused, err)
		case err != nil && strings.Contains(err.Error(), outside):
			t.Errorf("the refusal names the link's target on the host: %v", err)
		}
	}
}
