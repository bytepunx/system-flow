package cmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// settingsPage is the operators' settings index, relative to this package.
const settingsPage = "../../docs/operators/settings.md"

// The settings index names every key of the configuration and the manifest,
// each in its own section, so that a key added without a row fails here. It
// reads one page and reflects over two types, so it runs under -short too,
// and flai test checks a change to either schema (I-0304).
func TestSettingsIndexHasEveryKey(t *testing.T) {
	t.Parallel()
	page, missing := readSettingsPage(t)
	missing("## flai configuration", pageSection(page, "## flai configuration"), keyPaths(reflect.TypeFor[config.Config](), "json", ""))
	missing("## Project manifest", pageSection(page, "## Project manifest"), keyPaths(reflect.TypeFor[manifest.Manifest](), "yaml", ""))
	// the delegate's classes are no fields of the manifest's type (ADR-0433 §4)
	var classes []string
	for _, name := range manifest.DelegateClassNames() {
		classes = append(classes, manifest.DelegateClassKey(name))
	}
	missing("## Project manifest", pageSection(page, "## Project manifest"), classes)
}

// The settings index names every environment variable flai, flaiover, and
// install.sh read or set, so that a variable added without a row fails here.
// It runs under -short, so that flai test reports the variable and not first
// the close-out's integration tier (I-0498).
func TestSettingsIndexIsComplete(t *testing.T) {
	t.Parallel()
	page, missing := readSettingsPage(t)
	// flai also hands the container its secrets' paths and an image its build
	// arguments, which the flaiover section lists.
	missing("## Environment variables or ## flaiover container", pageSection(page, "## Environment variables")+pageSection(page, "## flaiover container"),
		append(goVariables(t, ".."), scriptVariables(t, "../../install.sh")...))
	missing("## flaiover container", pageSection(page, "## flaiover container"), flaioverVariables(t, "../../flaiover"))
}

// goVariables are the environment variables the Go sources under root read or
// set, scriptVariables those an install script takes with a default, and
// flaioverVariables those flaiover's sources under root read.
func goVariables(t *testing.T, root string) []string {
	t.Helper()
	return namesIn(t, root, `\.go$`, `_test\.go$`, regexp.MustCompile(`"((?:FLAI|FLAIOVER)_[A-Z0-9_]+)|os\.(?:Getenv|LookupEnv)\("([A-Z][A-Z0-9_]*)"`))
}

func scriptVariables(t *testing.T, path string) []string {
	t.Helper()
	return namesIn(t, path, `install\.sh$`, `^$`, regexp.MustCompile(`\$\{([A-Z][A-Z0-9_]*):-`))
}

func flaioverVariables(t *testing.T, root string) []string {
	t.Helper()
	return namesIn(t, root, `/(src/.*\.ts|server\.js|scheme\.js)$`, `(\.test\.ts|\.spec\.ts|/testing\.ts)$|/node_modules/|/\.svelte-kit/|/build/`, regexp.MustCompile(`env\.([A-Z][A-Z0-9_]+)`))
}

// The walk that feeds the test above finds what it should: a key of every
// shape the schemas use, and a variable where it is only a prefix of a string.
func TestSettingsIndexWalks(t *testing.T) {
	t.Parallel()
	type leaf struct {
		On *bool `json:"on"`
	}
	type schema struct {
		Plain  string              `json:"plain"`
		Nested struct{ A int }     `json:"nested"`
		Map    map[string][]string `json:"map,omitempty"`
		Rich   map[string]leaf     `json:"rich,omitzero"`
		List   []leaf              `json:"list"`
		Ptr    *leaf               `json:"ptr"`
		Words  []string            `json:"words"`
	}
	got := strings.Join(keyPaths(reflect.TypeFor[schema](), "json", ""), " ")
	if want := "list[].on map.<name> nested.A plain ptr.on rich.<name>.on words"; got != want {
		t.Errorf("key paths:\n got %s\nwant %s", got, want)
	}
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a.go"), []byte(`x := "FLAI_STORY="+id; os.Getenv("HOME"); "FLAI_HOST_TEST_ENV"`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "a_test.go"), []byte(`"FLAI_ONLY_IN_TESTS"`), 0o644)
	if got := strings.Join(goVariables(t, dir), " "); got != "FLAI_STORY HOME" {
		t.Errorf("names: got %q", got)
	}
}

// I-0498: flai guard came to read CLAUDE_PROJECT_DIR with no row for it, and
// flai test passed. The check names a variable the sources newly read that
// the page leaves out, and the walk never enters a folder its exclude names,
// such as node_modules with its tens of thousands of files: one it may not
// read fails a walk that enters it.
func TestSettingsIndexReportsANewVariable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(path, text string) {
		t.Helper()
		path = filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const page = "\n## Environment variables\n\n| `HOME` | the home folder |\n\n## flaiover container\n\n| `PORT` | the port |\n"
	write("flai/guard.go", `os.Getenv("HOME"); os.Getenv("NEW_VARIABLE")`)
	if got := unnamed(pageSection(page, "## Environment variables"), goVariables(t, filepath.Join(dir, "flai"))); !reflect.DeepEqual(got, []string{"NEW_VARIABLE"}) {
		t.Errorf("Go sources: reports %q, want NEW_VARIABLE", got)
	}
	write("install.sh", `"${NEW_IN_SCRIPT:-x}"`)
	if got := unnamed(pageSection(page, "## Environment variables"), scriptVariables(t, filepath.Join(dir, "install.sh"))); !reflect.DeepEqual(got, []string{"NEW_IN_SCRIPT"}) {
		t.Errorf("install.sh: reports %q, want NEW_IN_SCRIPT", got)
	}
	write("flaiover/src/lib/a.ts", "env.PORT; env.NEW_IN_FLAIOVER")
	write("flaiover/src/lib/a.test.ts", "env.ONLY_IN_TESTS")
	write("flaiover/.svelte-kit/src/b.ts", "env.GENERATED")
	if err := os.Mkdir(filepath.Join(dir, "flaiover", "node_modules"), 0); err != nil {
		t.Fatal(err)
	}
	if got := unnamed(pageSection(page, "## flaiover container"), flaioverVariables(t, filepath.Join(dir, "flaiover"))); !reflect.DeepEqual(got, []string{"NEW_IN_FLAIOVER"}) {
		t.Errorf("flaiover: reports %q, want NEW_IN_FLAIOVER", got)
	}
}

// readSettingsPage reads the settings index and returns it with a check that
// reports each name a section of it leaves out.
func readSettingsPage(t *testing.T) (string, func(where, text string, names []string)) {
	t.Helper()
	data, err := os.ReadFile(settingsPage)
	if err != nil {
		t.Fatalf("read the settings index: %v", err)
	}
	return string(data), func(where, text string, names []string) {
		t.Helper()
		for _, n := range unnamed(text, names) {
			t.Errorf("docs/operators/settings.md: %s does not name `%s`", where, n)
		}
	}
}

// unnamed are the names the text leaves out, each as code in backticks.
func unnamed(text string, names []string) []string {
	var out []string
	for _, n := range names {
		if !strings.Contains(text, "`"+n+"`") {
			out = append(out, n)
		}
	}
	return out
}

// pageSection is the text from a level-two heading to the next one.
func pageSection(page, heading string) string {
	_, rest, ok := strings.Cut(page, "\n"+heading+"\n")
	if !ok {
		return ""
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		return rest[:i]
	}
	return rest
}

// keyPaths are the dotted paths of every leaf of a schema, by the given
// struct tag: a map's key is <name> and a list's element is [].
func keyPaths(t reflect.Type, tag, prefix string) []string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	var out []string
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get(tag), ",")
		if !f.IsExported() || name == "-" {
			continue
		}
		if name == "" {
			name = f.Name
		}
		out = append(out, fieldPaths(f.Type, tag, prefix+name)...)
	}
	sort.Strings(out)
	return out
}

func fieldPaths(t reflect.Type, tag, path string) []string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch {
	case t.Kind() == reflect.Struct:
		return keyPaths(t, tag, path+".")
	case t.Kind() == reflect.Map && isStruct(t.Elem()):
		return keyPaths(t.Elem(), tag, path+".<name>.")
	case t.Kind() == reflect.Map:
		return []string{path + ".<name>"}
	case t.Kind() == reflect.Slice && isStruct(t.Elem()):
		return keyPaths(t.Elem(), tag, path+"[].")
	}
	return []string{path}
}

func isStruct(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Kind() == reflect.Struct
}

// namesIn are the variable names re's first non-empty group matches in the
// files under root whose slash path matches include and not exclude, leaving
// out the hooks only tests set (a name with _TEST in it), in order of first
// appearance. It never enters a folder whose path, ending in a slash, matches
// exclude.
func namesIn(t *testing.T, root, include, exclude string, re *regexp.Regexp) []string {
	t.Helper()
	in, ex := regexp.MustCompile(include), regexp.MustCompile(exclude)
	seen := map[string]bool{}
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(path)
		if d.IsDir() {
			if ex.MatchString(slash + "/") {
				return fs.SkipDir
			}
			return nil
		}
		if !in.MatchString(slash) || ex.MatchString(slash) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range re.FindAllStringSubmatch(string(data), -1) {
			for _, n := range m[1:] {
				if n != "" && !strings.Contains(n, "_TEST") && !seen[n] {
					seen[n] = true
					out = append(out, n)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read %s: %v", root, err)
	}
	return out
}
