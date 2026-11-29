package storygit

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// md joins lines into a file ending in a newline.
func md(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

func TestMergeMarkdownSettles(t *testing.T) {
	doc := md("# T", "", "## A", "", "a1", "", "## B", "", "b1")
	fm := func(updated, status string, body ...string) string {
		return md(append([]string{"---", "title: X", "updated: " + updated, "status: " + status, "---", ""}, body...)...)
	}
	// I-0425, ADR-0333: the orchestrator role file's start prompt as S-0852's
	// acceptance met it, trimmed. main adds its resolve sentence to the
	// accept_reviews line and drops the publish formula's sentences from the
	// publish line; the branch adds its keep_removals sentences to the
	// accept_reviews line at another place.
	role := func(updated, accept, publish string) string {
		return md("---", "title: Orchestrator", "updated: "+updated, "status: active", "start: |",
			"  {{if .Reasons}}You are {{.Name}}, the orchestrator.{{end}}", "",
			"  "+accept+"{{if .Queue}}", "", "  "+publish, "---", "", "# Orchestrator")
	}
	accept := "While accept_reviews is on, take each story in review in turn. A run that did not pass is a blocker. " +
		"Then hand its worktree to the verifier. Call accept with dry_run, and read the blockers in the preview it answers. " +
		"Files the main checkout has not committed stop nothing."
	resolve := "When the close-out did not pass, call the flai MCP tool resolve with the story (ADR-0331)."
	keep := "When it lists a path under undoes_main, the branch removes lines main added there. " +
		"Keep it by passing accept keep_removals (ADR-0322)."
	publish := "While publish is on, call release_evaluate. Where the project has a publish formula, run flai formula run publish --ready. " +
		"Where it has none, call release_publish."
	published := "While publish is on, call release_evaluate. Call release_publish: it publishes only what is pending (ADR-0316)."
	acceptOurs := strings.Replace(accept, "a blocker. ", "a blocker. "+resolve+" ", 1)
	acceptTheirs := strings.Replace(accept, "it answers. ", "it answers. "+keep+" ", 1)
	acceptBoth := strings.Replace(acceptOurs, "it answers. ", "it answers. "+keep+" ", 1)
	for _, tc := range []struct {
		name, base, ours, theirs, want string
	}{
		{
			name:   "a section only ours changed takes ours",
			base:   doc,
			ours:   md("# T", "", "## A", "", "a1 ours", "", "## B", "", "b1"),
			theirs: doc,
			want:   md("# T", "", "## A", "", "a1 ours", "", "## B", "", "b1"),
		},
		{
			name:   "a section only theirs changed takes theirs",
			base:   doc,
			ours:   doc,
			theirs: md("# T", "", "## A", "", "a1", "", "## B", "", "b1 theirs"),
			want:   md("# T", "", "## A", "", "a1", "", "## B", "", "b1 theirs"),
		},
		{
			name:   "each side changes its own section",
			base:   doc,
			ours:   md("# T", "", "## A", "", "a1 ours", "", "## B", "", "b1"),
			theirs: md("# T", "", "## A", "", "a1", "", "## B", "", "b1 theirs"),
			want:   md("# T", "", "## A", "", "a1 ours", "", "## B", "", "b1 theirs"),
		},
		{
			name:   "identical changes appear once",
			base:   doc,
			ours:   md("# T", "", "## A", "", "a1 both", "", "## B", "", "b1"),
			theirs: md("# T", "", "## A", "", "a1 both", "", "## B", "", "b1"),
			want:   md("# T", "", "## A", "", "a1 both", "", "## B", "", "b1"),
		},
		{
			name:   "both add a section at the end, ours first, a blank line between",
			base:   md("# T", "", "## A", "", "a1"),
			ours:   md("# T", "", "## A", "", "a1", "", "## O", "", "o1"),
			theirs: md("# T", "", "## A", "", "a1", "", "## H", "", "h1"),
			want:   md("# T", "", "## A", "", "a1", "", "## O", "", "o1", "", "## H", "", "h1"),
		},
		{
			name:   "both add the same section once",
			base:   md("# T", "", "## A", "", "a1"),
			ours:   md("# T", "", "## A", "", "a1", "", "## N", "", "n1"),
			theirs: md("# T", "", "## A", "", "a1", "", "## N", "", "n1"),
			want:   md("# T", "", "## A", "", "a1", "", "## N", "", "n1"),
		},
		{
			name:   "both add a section of one heading with different text, each once, ours first",
			base:   md("# T", "", "## A", "", "a1"),
			ours:   md("# T", "", "## A", "", "a1", "", "## N", "", "n ours"),
			theirs: md("# T", "", "## A", "", "a1", "", "## N", "", "n theirs"),
			want:   md("# T", "", "## A", "", "a1", "", "## N", "", "n ours", "", "## N", "", "n theirs"),
		},
		{
			name:   "both add a section in the middle at one place, ours first",
			base:   doc,
			ours:   md("# T", "", "## A", "", "a1", "", "## O", "", "o1", "", "## B", "", "b1"),
			theirs: md("# T", "", "## A", "", "a1", "", "## H", "", "h1", "", "## B", "", "b1"),
			want:   md("# T", "", "## A", "", "a1", "", "## O", "", "o1", "", "## H", "", "h1", "", "## B", "", "b1"),
		},
		{
			name:   "theirs adds a section where it put it while ours changes another",
			base:   doc,
			ours:   md("# T", "", "## A", "", "a1", "", "## B", "", "b1 ours"),
			theirs: md("# T", "", "## H", "", "h1", "", "## A", "", "a1", "", "## B", "", "b1"),
			want:   md("# T", "", "## H", "", "h1", "", "## A", "", "a1", "", "## B", "", "b1 ours"),
		},
		{
			name:   "both add a bullet at the end of the same list, ours first",
			base:   md("# T", "", "## L", "", "- a", "- b", "", "## M", "", "m"),
			ours:   md("# T", "", "## L", "", "- a", "- b", "- c", "", "## M", "", "m"),
			theirs: md("# T", "", "## L", "", "- a", "- b", "- d", "", "## M", "", "m"),
			want:   md("# T", "", "## L", "", "- a", "- b", "- c", "- d", "", "## M", "", "m"),
		},
		{
			name:   "adjacent line edits in one section are both kept",
			base:   md("# T", "", "## A", "", "one", "two", "three"),
			ours:   md("# T", "", "## A", "", "one ours", "two", "three"),
			theirs: md("# T", "", "## A", "", "one", "two theirs", "three"),
			want:   md("# T", "", "## A", "", "one ours", "two theirs", "three"),
		},
		{
			name:   "a section one side removes and the other leaves is removed",
			base:   doc,
			ours:   md("# T", "", "## A", "", "a1"),
			theirs: md("# T", "", "## A", "", "a1 theirs", "", "## B", "", "b1"),
			want:   md("# T", "", "## A", "", "a1 theirs"),
		},
		{
			name:   "a section both remove is removed",
			base:   doc,
			ours:   md("# T", "", "## A", "", "a1"),
			theirs: md("# T", "", "## A", "", "a1"),
			want:   md("# T", "", "## A", "", "a1"),
		},
		{
			name:   "sections of one heading under different parents are kept apart",
			base:   md("# T", "## A", "### X", "x", "## B", "### X", "x"),
			ours:   md("# T", "## A", "### X", "x ours", "## B", "### X", "x"),
			theirs: md("# T", "## A", "### X", "x", "## B", "### X", "x theirs"),
			want:   md("# T", "## A", "### X", "x ours", "## B", "### X", "x theirs"),
		},
		{
			name:   "the text before the first heading merges by lines",
			base:   md("intro one", "intro two", "", "# T"),
			ours:   md("intro one ours", "intro two", "", "# T"),
			theirs: md("intro one", "intro two theirs", "", "# T"),
			want:   md("intro one ours", "intro two theirs", "", "# T"),
		},
		{
			name:   "a heading inside a fenced code block does not cut a section",
			base:   md("# T", "", "## A", "", "```", "## B", "```", "", "## B", "", "b1"),
			ours:   md("# T", "", "## A", "", "```", "## B", "```", "", "## B", "", "b1 ours"),
			theirs: md("# T", "", "## A", "", "## B", "", "b1"),
			want:   md("# T", "", "## A", "", "## B", "", "b1 ours"),
		},
		{
			name:   "a heading inside a tilde fence does not cut a section",
			base:   md("# T", "", "~~~~", "# X", "~~~", "~~~~", "x"),
			ours:   md("# T", "", "~~~~", "# X", "~~~", "~~~~", "x ours"),
			theirs: md("# T", "", "~~~~", "# Y", "~~~", "~~~~", "x"),
			want:   md("# T", "", "~~~~", "# Y", "~~~", "~~~~", "x ours"),
		},
		{
			name:   "both bump updated, theirs later",
			base:   fm("2026-10-01", "active", "# T"),
			ours:   fm("2026-10-18", "active", "# T"),
			theirs: fm("2026-10-19", "active", "# T"),
			want:   fm("2026-10-19", "active", "# T"),
		},
		{
			name:   "both bump updated, ours later",
			base:   fm("2026-10-01", "active", "# T"),
			ours:   fm("2026-10-19", "active", "# T"),
			theirs: fm("2026-10-18", "active", "# T"),
			want:   fm("2026-10-19", "active", "# T"),
		},
		{
			name:   "both bump a quoted RFC 3339 updated, the later",
			base:   fm(`"2026-10-01T00:00:00Z"`, "active", "# T"),
			ours:   fm(`"2026-10-19T07:00:00Z"`, "active", "# T"),
			theirs: fm(`"2026-10-19T08:00:00Z"`, "active", "# T"),
			want:   fm(`"2026-10-19T08:00:00Z"`, "active", "# T"),
		},
		{
			name:   "front matter keys each side changes, and updated, with the body",
			base:   fm("2026-10-01", "active", "# T", "", "t"),
			ours:   fm("2026-10-18", "draft", "# T", "", "t ours"),
			theirs: fm("2026-10-19", "active", "# T", "", "t", "", "## H", "", "h"),
			want:   fm("2026-10-19", "draft", "# T", "", "t ours", "", "## H", "", "h"),
		},
		{
			name:   "keys theirs adds follow ours' keys",
			base:   md("---", "title: X", "updated: 2026-10-01", "---", "# T"),
			ours:   md("---", "title: X", "topics: [cli]", "updated: 2026-10-01", "---", "# T"),
			theirs: md("---", "title: X", "updated: 2026-10-01", "owner: me", "---", "# T"),
			want:   md("---", "title: X", "topics: [cli]", "updated: 2026-10-01", "owner: me", "---", "# T"),
		},
		{
			name:   "a multi-line value is one key",
			base:   md("---", "title: X", "tags:", "  - a", "status: active", "---", "# T"),
			ours:   md("---", "title: X", "tags:", "  - a", "  - b", "status: active", "---", "# T"),
			theirs: md("---", "title: Y", "tags:", "  - a", "status: active", "---", "# T"),
			want:   md("---", "title: Y", "tags:", "  - a", "  - b", "status: active", "---", "# T"),
		},
		{
			name:   "a role's start prompt both sides add sentences to merges by its sentences",
			base:   role("2026-11-15", accept, publish),
			ours:   role("2026-11-29", acceptOurs, published),
			theirs: role("2026-11-28", acceptTheirs, publish),
			want:   role("2026-11-29", acceptBoth, published),
		},
		{
			name:   "sentences each side adds to one indented line of a block scalar are both kept",
			base:   md("---", "title: X", "notes: >-", "  One is here. Two is here.", "  Last.", "---", "# T"),
			ours:   md("---", "title: X", "notes: >-", "  One is here. Ours is new. Two is here.", "  Last.", "---", "# T"),
			theirs: md("---", "title: X", "notes: >-", "  One is here. Two is here. Theirs is new.", "  Last.", "---", "# T"),
			want:   md("---", "title: X", "notes: >-", "  One is here. Ours is new. Two is here. Theirs is new.", "  Last.", "---", "# T"),
		},
		// I-0346, ADR-0287: a paragraph is one line, so two sides changing
		// different sentences of it change the same line; its sentences merge.
		{
			name:   "different sentences of a one-line paragraph changed by each side are both kept",
			base:   md("# T", "", "## A", "", "One is here. Two is here. Three is here."),
			ours:   md("# T", "", "## A", "", "One is ours. Two is here. Three is here."),
			theirs: md("# T", "", "## A", "", "One is here. Two is here. Three is theirs."),
			want:   md("# T", "", "## A", "", "One is ours. Two is here. Three is theirs."),
		},
		{
			name:   "adjacent sentences of a paragraph changed by each side are both kept",
			base:   md("# T", "", "## A", "", "One is here. Two is here? Three is here!"),
			ours:   md("# T", "", "## A", "", "One is ours. Two is here? Three is here!"),
			theirs: md("# T", "", "## A", "", "One is here. Two is theirs? Three is here!"),
			want:   md("# T", "", "## A", "", "One is ours. Two is theirs? Three is here!"),
		},
		{
			name:   "a sentence one side adds lands beside a sentence the other changes",
			base:   md("# T", "", "## A", "", "One is here. Two is here. Three is here."),
			ours:   md("# T", "", "## A", "", "One is here. New is ours. Two is here. Three is here."),
			theirs: md("# T", "", "## A", "", "One is here. Two is theirs. Three is here."),
			want:   md("# T", "", "## A", "", "One is here. New is ours. Two is theirs. Three is here."),
		},
		{
			name:   "different sentences of a list item changed by each side are both kept",
			base:   md("# T", "", "## L", "", "- First is here. Second is here.", "- Other."),
			ours:   md("# T", "", "## L", "", "- First is ours. Second is here.", "- Other."),
			theirs: md("# T", "", "## L", "", "- First is here.  Second is theirs.", "- Other."),
			want:   md("# T", "", "## L", "", "- First is ours.  Second is theirs.", "- Other."),
		},
		{
			name:   "a run of lines both change merges by sentences across its lines",
			base:   md("# T", "", "## A", "", "One is here. Two is here.", "Next is here.", "", "Last."),
			ours:   md("# T", "", "## A", "", "One is ours. Two is here.", "Next is ours.", "", "Last."),
			theirs: md("# T", "", "## A", "", "One is here. Two is theirs.", "Next is here.", "", "Last."),
			want:   md("# T", "", "## A", "", "One is ours. Two is theirs.", "Next is ours.", "", "Last."),
		},
		{
			name:   "a line one side inserts between prose lines the other changes lands between them",
			base:   md("# T", "", "## A", "", "one", "two", "three"),
			ours:   md("# T", "", "## A", "", "one ours", "two ours", "three"),
			theirs: md("# T", "", "## A", "", "one", "new", "two", "three"),
			want:   md("# T", "", "## A", "", "one ours", "new", "two ours", "three"),
		},
		// I-0387, ADR-0314: a line both change merges by its words when its
		// sentences do not settle it, or when it is a table row.
		{
			name: "words each side inserts at different places of one table row are both kept",
			base: md("# T", "", "## Commands", "", "| Command | What |", "|---|---|",
				"| `flai queue [--json]` | The merge queue as it stands, read-only. |", "| `flai x` | X. |"),
			ours: md("# T", "", "## Commands", "", "| Command | What |", "|---|---|",
				"| `flai queue [--json]` (S-0398) | The merge queue as it stands, read-only. |", "| `flai x` | X. |"),
			theirs: md("# T", "", "## Commands", "", "| Command | What |", "|---|---|",
				"| `flai queue [--json]` | The merge queue as it stands, with its batch, read-only. |", "| `flai x` | X. |"),
			want: md("# T", "", "## Commands", "", "| Command | What |", "|---|---|",
				"| `flai queue [--json]` (S-0398) | The merge queue as it stands, with its batch, read-only. |", "| `flai x` | X. |"),
		},
		{
			name:   "different cells of one table row changed by each side are both kept",
			base:   md("# T", "", "## A", "", "| one. | two. |"),
			ours:   md("# T", "", "## A", "", "| one ours. | two. |"),
			theirs: md("# T", "", "## A", "", "| one. | two theirs. |"),
			want:   md("# T", "", "## A", "", "| one ours. | two theirs. |"),
		},
		{
			name:   "words each side inserts at different places of one sentence are both kept",
			base:   md("# T", "", "## A", "", "The cat sat on the mat. It slept."),
			ours:   md("# T", "", "## A", "", "The black cat sat on the mat. It slept."),
			theirs: md("# T", "", "## A", "", "The cat sat on the old mat. It slept."),
			want:   md("# T", "", "## A", "", "The black cat sat on the old mat. It slept."),
		},
		{
			name:   "a word one side changes and words the other inserts in one sentence are both kept",
			base:   md("# T", "", "## A", "", "- The cat sat on the mat."),
			ours:   md("# T", "", "## A", "", "- The dog sat on the mat."),
			theirs: md("# T", "", "## A", "", "- The cat sat on the old mat."),
			want:   md("# T", "", "## A", "", "- The dog sat on the old mat."),
		},
		{
			name:   "words both insert alike in one sentence are kept once beside the others",
			base:   md("# T", "", "## A", "", "The cat sat on the mat."),
			ours:   md("# T", "", "## A", "", "The black cat sat on the old mat."),
			theirs: md("# T", "", "## A", "", "The cat sat on the old mat."),
			want:   md("# T", "", "## A", "", "The black cat sat on the old mat."),
		},
		{
			// I-0407: ours' insertion came first, so the merge sliced base backwards and panicked
			name:   "ours inserts a line just after the line theirs changes",
			base:   md("# T", "", "## A", "", "one", "two", "three"),
			ours:   md("# T", "", "## A", "", "one", "two", "two and a half", "three"),
			theirs: md("# T", "", "## A", "", "one", "TWO", "three"),
			want:   md("# T", "", "## A", "", "one", "TWO", "two and a half", "three"),
		},
		{
			name:   "theirs inserts a line just after the line ours changes",
			base:   md("# T", "", "## A", "", "one", "two", "three"),
			ours:   md("# T", "", "## A", "", "one", "TWO", "three"),
			theirs: md("# T", "", "## A", "", "one", "two", "two and a half", "three"),
			want:   md("# T", "", "## A", "", "one", "TWO", "two and a half", "three"),
		},
		{
			// I-0407: ours' later insertion came before theirs' earlier one
			name:   "ours inserts a line below the line theirs inserts",
			base:   md("# T", "", "## A", "", "one", "two", "three"),
			ours:   md("# T", "", "## A", "", "one", "two", "three", "four"),
			theirs: md("# T", "", "## A", "", "zero", "one", "two", "three"),
			want:   md("# T", "", "## A", "", "zero", "one", "two", "three", "four"),
		},
		{
			name:   "ours adds a sentence just after the sentence theirs changes",
			base:   md("# T", "", "## A", "", "A one. B two."),
			ours:   md("# T", "", "## A", "", "A one. B two. C three."),
			theirs: md("# T", "", "## A", "", "A one. B TWO."),
			want:   md("# T", "", "## A", "", "A one. B TWO. C three."),
		},
		{
			name:   "a file without a final newline stays without one",
			base:   "# T\n\nt",
			ours:   "# T\n\nt ours",
			theirs: "# T\n\nt",
			want:   "# T\n\nt ours",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MergeMarkdown(tc.base, tc.ours, tc.theirs)
			if err != nil {
				t.Fatalf("MergeMarkdown: %v", err)
			}
			if got != tc.want {
				t.Errorf("merged %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMergeMarkdownLeavesWhatItCannotSettle(t *testing.T) {
	doc := md("---", "title: X", "status: active", "---", "", "# T", "", "## A", "", "one", "two", "three", "", "## B", "", "b1")
	// ADR-0314 merges prose and table rows by words; these lines are neither.
	other := md("# T", "", "## A", "", "```", "one. two.", "```")
	for _, tc := range []struct {
		name, base, ours, theirs, where string
	}{
		{
			name:   "the same line changed differently",
			ours:   strings.Replace(doc, "two", "two ours", 1),
			theirs: strings.Replace(doc, "two", "two theirs", 1),
			where:  `section "T > A": both sides change the same lines`,
		},
		{
			name:   "lines inserted inside lines the other changes",
			ours:   strings.Replace(doc, "one\ntwo", "both", 1),
			theirs: strings.Replace(doc, "one\ntwo", "one\nnew\ntwo", 1),
			where:  `section "T > A": both sides change the same lines`,
		},
		{
			// I-0346, ADR-0287: a sentence both change is still for the agent.
			name:   "the same sentence of a paragraph changed differently",
			base:   strings.Replace(doc, "two", "One is here. Two is here.", 1),
			ours:   strings.Replace(doc, "two", "One is ours. Two is here.", 1),
			theirs: strings.Replace(doc, "two", "One is theirs. Two is here.", 1),
			where:  `section "T > A": both sides change the same lines`,
		},
		{
			// ADR-0314: a word both change, or a point both insert at, is still for the agent.
			name:   "the same word of a table row changed differently",
			base:   md("# T", "", "## A", "", "| one. | two. |"),
			ours:   md("# T", "", "## A", "", "| one. | ours. |"),
			theirs: md("# T", "", "## A", "", "| one. | theirs. |"),
			where:  `section "T > A": both sides change the same lines`,
		},
		{
			name:   "different words inserted at one point of a sentence",
			base:   md("# T", "", "## A", "", "The cat sat."),
			ours:   md("# T", "", "## A", "", "The black cat sat."),
			theirs: md("# T", "", "## A", "", "The white cat sat."),
			where:  `section "T > A": both sides change the same lines`,
		},
		{
			name:   "words one side inserts where the other changes a word",
			base:   md("# T", "", "## A", "", "The cat sat on the mat."),
			ours:   md("# T", "", "## A", "", "The cat sat on the old rug."),
			theirs: md("# T", "", "## A", "", "The cat sat on the old mat."),
			where:  `section "T > A": both sides change the same lines`,
		},
		{
			name:   "different words inserted at one point of a table row",
			base:   md("# T", "", "## A", "", "| a | b |"),
			ours:   md("# T", "", "## A", "", "| a | b ours |"),
			theirs: md("# T", "", "## A", "", "| a | b theirs |"),
			where:  `section "T > A": both sides change the same lines`,
		},
		{
			// The heading keeps its text, and so its section, on each side.
			name:   "a heading in the lines both change",
			base:   md("# T", "", "## A", "a1"),
			ours:   md("# T", "", "## A ##", "a1 ours"),
			theirs: md("# T", "", "## A", "new a1"),
			where:  `section "T > A": both sides change the same lines`,
		},
		{
			name:   "different words of one line in a fenced code block changed by each side",
			base:   other,
			ours:   strings.Replace(other, "one. two.\n```", "one ours. two.\n```", 1),
			theirs: strings.Replace(other, "one. two.\n```", "one. two theirs.\n```", 1),
			where:  `section "T > A": both sides change the same lines`,
		},
		{
			name:   "a section ours removes and theirs changes",
			ours:   strings.Replace(doc, "three\n\n## B\n\nb1\n", "three\n", 1),
			theirs: strings.Replace(doc, "b1", "b1 theirs", 1),
			where:  `section "T > B": one side removes it and the other changes it`,
		},
		{
			name:   "a section theirs removes and ours changes",
			ours:   strings.Replace(doc, "b1", "b1 ours", 1),
			theirs: strings.Replace(doc, "three\n\n## B\n\nb1\n", "three\n", 1),
			where:  `section "T > B": one side removes it and the other changes it`,
		},
		{
			name:   "a front matter key other than updated changed differently",
			ours:   strings.Replace(doc, "status: active", "status: draft", 1),
			theirs: strings.Replace(doc, "status: active", "status: superseded", 1),
			where:  `front matter key "status": both sides change it differently`,
		},
		{
			// ADR-0333: a block scalar merges as body text, so a sentence both change is still for the agent.
			name:   "the same sentence of a front matter block scalar changed differently",
			base:   md("---", "title: X", "start: |", "  One is here. Two is here.", "---", "# T"),
			ours:   md("---", "title: X", "start: |", "  One is ours. Two is here.", "---", "# T"),
			theirs: md("---", "title: X", "start: |", "  One is theirs. Two is here.", "---", "# T"),
			where:  `front matter key "start": both sides change it differently`,
		},
		{
			name:   "a front matter block scalar whose key line one side changes",
			base:   md("---", "title: X", "start: |", "  One is here. Two is here.", "---", "# T"),
			ours:   md("---", "title: X", "start: |", "  One is ours. Two is here.", "---", "# T"),
			theirs: md("---", "title: X", "start: >", "  One is here. Two is theirs.", "---", "# T"),
			where:  `front matter key "start": both sides change it differently`,
		},
		{
			name:   "a front matter list both sides add to differently",
			base:   md("---", "title: X", "tags:", "  - a", "---", "# T"),
			ours:   md("---", "title: X", "tags:", "  - a", "  - b", "---", "# T"),
			theirs: md("---", "title: X", "tags:", "  - a", "  - c", "---", "# T"),
			where:  `front matter key "tags": both sides change it differently`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := tc.base
			if base == "" {
				base = doc
			}
			got, err := MergeMarkdown(base, tc.ours, tc.theirs)
			if !errors.Is(err, ErrNotSettled) {
				t.Fatalf("MergeMarkdown = %q, %v; want an error wrapping ErrNotSettled", got, err)
			}
			if !strings.Contains(err.Error(), tc.where) {
				t.Errorf("error %q does not name %q", err, tc.where)
			}
		})
	}
}

func TestSentencesCutsTokensThatJoinBack(t *testing.T) {
	lines := []string{"  - One. Two?  e.g. three!", "", "no end\t"}
	got := sentences(lines)
	want := []string{"  ", "- One.", " ", "Two?", "  ", "e.g.", " ", "three!", "\n", "\n", "no end\t", "\n"}
	if !slices.Equal(got, want) {
		t.Errorf("sentences %q, want %q", got, want)
	}
	if back := strings.Join(got, ""); back != strings.Join(lines, "\n")+"\n" {
		t.Errorf("tokens join to %q, want the lines back", back)
	}
}

func TestWordsCutsTokensThatJoinBack(t *testing.T) {
	lines := []string{"  | `a b` |x|", "", "end.\t "}
	got := words(lines)
	want := []string{"  ", "|", " ", "`a", " ", "b`", " ", "|x|", "\n", "\n", "end.", "\t ", "\n"}
	if !slices.Equal(got, want) {
		t.Errorf("words %q, want %q", got, want)
	}
	if back := strings.Join(got, ""); back != strings.Join(lines, "\n")+"\n" {
		t.Errorf("tokens join to %q, want the lines back", back)
	}
}

func TestCutSectionsKeysByHeadingPathOutsideFences(t *testing.T) {
	doc := parseMarkdown(md("---", "title: X", "---", "intro", "# T", "```go", "# not a heading", "```", "## A", "#hashtag", "    # indented code", "## A", "### X ###", "x"))
	var where []string
	for _, s := range doc.sections {
		where = append(where, s.where)
	}
	want := []string{
		"the text before the first heading",
		`section "T"`,
		`section "T > A"`,
		`section "T > A" (occurrence 2)`,
		`section "T > A > X"`,
	}
	if !slices.Equal(where, want) {
		t.Errorf("sections %q, want %q", where, want)
	}
	if doc.front == nil || len(doc.front.entries) != 1 || doc.front.entries[0].where != `front matter key "title"` {
		t.Errorf("front matter %+v, want the one key title", doc.front)
	}
}
