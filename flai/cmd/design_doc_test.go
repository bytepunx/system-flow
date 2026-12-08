package cmd

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/metrics"
)

// The design pages the code can check against itself, relative to this
// package (I-0390).
const (
	flaiCLIPage = "../../design/system/flai-cli.md"
	metricsPage = "../../design/system/metrics.md"
)

// TestFlaiCLINamesEveryMCPTool checks that flai-cli.md names, in backticks,
// every tool the MCP server registers (I-0390).
func TestFlaiCLINamesEveryMCPTool(t *testing.T) {
	t.Parallel()
	page := readDesignPage(t, flaiCLIPage)
	names := mcpToolNames(t)
	if len(names) == 0 {
		t.Fatal("the MCP server listed no tool, so no page could fail this check: see mcpToolNames in role_test.go")
	}
	for _, name := range unnamedIn(page, names, "`") {
		t.Errorf("design/system/flai-cli.md names no MCP tool `%s`: add it where the page lists flai mcp's tools", name)
	}
}

// TestMetricsNamesEveryStatsReportKey checks that metrics.md names, in
// backticks, every top-level key of flai stats --json's report (ADR-0343).
func TestMetricsNamesEveryStatsReportKey(t *testing.T) {
	t.Parallel()
	page := readDesignPage(t, metricsPage)
	for _, key := range unnamedIn(page, jsonKeys(reflect.TypeFor[metrics.Report]()), "`", "[]", ".") {
		t.Errorf("design/system/metrics.md names no report key `%s`: name it beside the aggregate it carries, in the same change that adds it (ADR-0343)", key)
	}
}

// TestDesignDocChecksFindAMissingName checks that the two checks above report
// a name a page leaves out, and accept the forms a page names a key in.
func TestDesignDocChecksFindAMissingName(t *testing.T) {
	t.Parallel()
	tools := "| `flai mcp` | Serves `inbox`, `board`, and `item_get`. |\n"
	if got := unnamedIn(tools, []string{"inbox", "board", "item_get", "subprojects"}, "`"); !reflect.DeepEqual(got, []string{"subprojects"}) {
		t.Errorf("a page without `subprojects`: got %v, want [subprojects]", got)
	}
	if got := unnamedIn("`item_getter`", []string{"item_get"}, "`"); !reflect.DeepEqual(got, []string{"item_get"}) {
		t.Errorf("a longer name is not the tool's: got %v, want [item_get]", got)
	}
	type report struct {
		Summary int    `json:"summary"`
		Items   []int  `json:"items"`
		Queue   *int   `json:"queue,omitempty"`
		Skipped string `json:"-"`
		Digest  int    `json:"digest,omitempty"`
	}
	keys := jsonKeys(reflect.TypeFor[report]())
	if want := []string{"summary", "items", "queue", "digest"}; !reflect.DeepEqual(keys, want) {
		t.Errorf("report keys: got %v, want %v", keys, want)
	}
	page := "`summary.lead_time`, `items[]`, and `queue` are named.\n"
	if got := unnamedIn(page, keys, "`", "[]", "."); !reflect.DeepEqual(got, []string{"digest"}) {
		t.Errorf("a page without `digest`: got %v, want [digest]", got)
	}
}

// readDesignPage reads a design page by its path from this package.
func readDesignPage(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// unnamedIn are the names page does not name in backticks: an opening
// backtick, the name, and one of the suffixes that may follow it (a closing
// backtick for the name alone).
func unnamedIn(page string, names []string, suffixes ...string) []string {
	var out []string
	for _, n := range names {
		named := false
		for _, s := range suffixes {
			named = named || strings.Contains(page, "`"+n+s)
		}
		if !named {
			out = append(out, n)
		}
	}
	return out
}

// jsonKeys are the top-level JSON keys of a struct's exported fields, in
// field order, without their options and leaving out those tagged "-".
func jsonKeys(t reflect.Type) []string {
	var out []string
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if !f.IsExported() || name == "-" {
			continue
		}
		if name == "" {
			name = f.Name
		}
		out = append(out, name)
	}
	return out
}
