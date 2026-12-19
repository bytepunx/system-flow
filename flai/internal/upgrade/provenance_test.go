package upgrade

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// provCase is three versions of a file and what merging them gives.
type provCase struct {
	name              string
	base              string
	noBase            bool
	template, project string
	result            string   // the merge's text
	lines             []string // each line as provLine writes it
	blocks            []Block
}

// provLine writes a line as its class's short name, "~" when moved, its
// block, a space, and its text: "t a", "c1 b", "-p2 x", "t~ moved".
func provLine(l Line) string {
	short := map[string]string{ClassTemplate: "t", ClassProject: "p", ClassConflict: "c", ClassTemplateDropped: "-t", ClassProjectDropped: "-p"}[l.Class]
	if l.Moved {
		short += "~"
	}
	if l.Block > 0 {
		short += fmt.Sprint(l.Block)
	}
	return short + " " + l.Text
}

// provLines writes every line of a provenance as provLine does.
func provLines(p *Provenance) []string {
	out := make([]string, len(p.Lines))
	for i, l := range p.Lines {
		out[i] = provLine(l)
	}
	return out
}

// checkProv fails unless a provenance has the text, lines, and blocks given.
func checkProv(t *testing.T, got *Provenance, text string, lines []string, blocks []Block) {
	t.Helper()
	if string(got.Text) != text {
		t.Errorf("text = %q, want %q", got.Text, text)
	}
	if g := provLines(got); !reflect.DeepEqual(g, lines) {
		t.Errorf("lines =\n%s\nwant\n%s", strings.Join(g, "\n"), strings.Join(lines, "\n"))
	}
	if blocks == nil {
		blocks = []Block{}
	}
	if !reflect.DeepEqual(got.Blocks, blocks) {
		t.Errorf("blocks = %+v, want %+v", got.Blocks, blocks)
	}
}

// block builds an expected block.
func block(id int, kind string, after int, base, template, project []string) Block {
	or := func(s []string) []string {
		if s == nil {
			return []string{}
		}
		return s
	}
	return Block{ID: id, Kind: kind, After: after, Base: or(base), Template: or(template), Project: or(project)}
}

func provCases() []provCase {
	return []provCase{
		{
			name:     "a file the project never changed",
			base:     "alpha line\nbeta line\ngamma line\n",
			template: "alpha line\nbeta line changed\ngamma line\ndelta line added\n",
			project:  "alpha line\nbeta line\ngamma line\n",
			result:   "alpha line\nbeta line changed\ngamma line\ndelta line added\n",
			lines:    []string{"t alpha line", "t beta line changed", "t gamma line", "t delta line added"},
		},
		{
			name:     "the project added lines while the template changed another",
			base:     "# Title\n\nalpha one\n\nbeta two\n",
			template: "# Title\n\nalpha uno\n\nbeta two\n",
			project:  "# Title\n\nalpha one\n\nbeta two\nproject line here\n",
			result:   "# Title\n\nalpha uno\n\nbeta two\nproject line here\n",
			lines:    []string{"t # Title", "t ", "t alpha uno", "t ", "t beta two", "p project line here"},
		},
		{
			name:     "both changed in different places",
			base:     "line a\nline b\nline c\nline d\nline e\n",
			template: "line a\nline B by template\nline c\nline d\nline e\n",
			project:  "line a\nline b\nline c\nline D by project\nline e\n",
			result:   "line a\nline B by template\nline c\nline D by project\nline e\n",
			lines:    []string{"t line a", "t line B by template", "t line c", "p line D by project", "t line e"},
		},
		{
			name:     "both changed the same place",
			base:     "line a\nline b\nline c\n",
			template: "line a\ntemplate b\nline c\n",
			project:  "line a\nproject b\nline c\n",
			result:   "line a\ntemplate b\nline c\n",
			lines:    []string{"t line a", "c1 template b", "t line c"},
			blocks:   []Block{block(1, ClassConflict, 1, []string{"line b"}, []string{"template b"}, []string{"project b"})},
		},
		{
			name:     "a section both changed keeps the content both hold out of its block",
			base:     "head line\nold words here\ntail line\n",
			template: "head line\nshared new words\ntemplate extra words\ntail line\n",
			project:  "head line\nshared new words\nproject extra words\ntail line\n",
			result:   "head line\nshared new words\ntemplate extra words\ntail line\n",
			lines:    []string{"t head line", "t shared new words", "c1 template extra words", "t tail line"},
			blocks:   []Block{block(1, ClassConflict, 2, []string{"old words here"}, []string{"template extra words"}, []string{"project extra words"})},
		},
		{
			name:     "a section both changed where only the project adds to what both hold",
			base:     "head line\nold words here\ntail line\n",
			template: "head line\nshared new words\ntail line\n",
			project:  "head line\nshared new words\nproject extra words\ntail line\n",
			result:   "head line\nshared new words\nproject extra words\ntail line\n",
			lines:    []string{"t head line", "t shared new words", "p project extra words", "t tail line"},
		},
		{
			name:     "a marker file",
			base:     "# Rules\n\n- rule one\n\n<!-- system-flow:end-of-baseline -->\n",
			template: "# Rules\n\n- rule one, reworded\n- rule two\n\n<!-- system-flow:end-of-baseline -->\n",
			project:  "# Rules\n\n- rule one\n\n<!-- system-flow:end-of-baseline -->\n\n## Project additions\n- our rule\n",
			result:   "# Rules\n\n- rule one, reworded\n- rule two\n\n<!-- system-flow:end-of-baseline -->\n\n## Project additions\n- our rule\n",
			lines: []string{"t # Rules", "t ", "t - rule one, reworded", "t - rule two", "t ", "t <!-- system-flow:end-of-baseline -->",
				"p ", "p ## Project additions", "p - our rule"},
		},
		{
			name:     "a run the template moved",
			base:     "first line here\nsecond line here\nthird line here\nfourth line here\nthe moved line has words\n",
			template: "the moved line has words\nfirst line here\nsecond line here\nthird line here\nfourth line here\n",
			project:  "first line here\nsecond line here\nthird line here\nfourth line here\nthe moved line has words\nproject tail line\n",
			result:   "the moved line has words\nfirst line here\nsecond line here\nthird line here\nfourth line here\nproject tail line\n",
			lines: []string{"t~ the moved line has words", "t first line here", "t second line here", "t third line here",
				"t fourth line here", "p project tail line"},
		},
		{
			name:     "a paragraph the project rewrapped",
			base:     "# Title\n\nThis paragraph has quite a few words in it.\n\nEnd.\n",
			template: "# Title\n\nThis paragraph has quite a few words in it.\n\nThe end.\n",
			project:  "# Title\n\nThis paragraph has quite\na few words in it.\n\nEnd.\n",
			result:   "# Title\n\nThis paragraph has quite\na few words in it.\n\nThe end.\n",
			lines:    []string{"t # Title", "t ", "t This paragraph has quite", "t a few words in it.", "t ", "t The end."},
		},
		{
			name:     "a paragraph both rewrapped differently",
			base:     "# Title\n\nThis paragraph has quite a few words in it.\n",
			template: "# Title\n\nThis paragraph has\nquite a few words in it.\n",
			project:  "# Title\n\nThis paragraph has quite a\nfew words in it.\n",
			result:   "# Title\n\nThis paragraph has\nquite a few words in it.\n",
			lines:    []string{"t # Title", "t ", "t This paragraph has", "t quite a few words in it."},
		},
		{
			name:     "trailing whitespace, indentation, and CRLF",
			base:     "key one\n  key two\nkey three\n",
			template: "key one\n  key two\nkey three\nkey four\n",
			project:  "key one  \r\n    key two\r\nkey three\r\n",
			result:   "key one  \n    key two\nkey three\nkey four\n",
			lines:    []string{"t key one  ", "t     key two", "t key three", "t key four"},
		},
		{
			name:     "a table row padded differently",
			base:     "| a | b |\n|---|---|\n| one | two |\n",
			template: "| a | b |\n|---|---|\n| one | two |\n| three | four |\n",
			project:  "| a | b |\n| --- | --- |\n|one|two|\n",
			result:   "| a | b |\n| --- | --- |\n|one|two|\n| three | four |\n",
			lines:    []string{"t | a | b |", "t | --- | --- |", "t |one|two|", "t | three | four |"},
		},
		{
			name:     "no base: one-side runs kept, a differing run at one place a conflict",
			noBase:   true,
			template: "head line one\ntemplate only line\nmiddle line one\nmiddle line two\ntemplate x line\nend line one\n",
			project:  "head line one\nmiddle line one\nproject only line\nmiddle line two\nproject y line\nend line one\n",
			result:   "head line one\ntemplate only line\nmiddle line one\nproject only line\nmiddle line two\ntemplate x line\nend line one\n",
			lines: []string{"t head line one", "t template only line", "t middle line one", "p project only line",
				"t middle line two", "c1 template x line", "t end line one"},
			blocks: []Block{block(1, ClassConflict, 5, nil, []string{"template x line"}, []string{"project y line"})},
		},
		{
			name:     "no base: content moved and rewrapped is matched",
			noBase:   true,
			template: "# Title\n\nA paragraph of several words\nwrapped here.\n\n## Section\n\nthe section text is here\n",
			project:  "# Title\n\n## Section\n\nthe section text is here\n\nA paragraph of several\nwords wrapped here.\n",
			result:   "# Title\n\nA paragraph of several words\nwrapped here.\n\n## Section\n\nthe section text is here\n",
			lines: []string{"t # Title", "t ", "t~ A paragraph of several words", "t~ wrapped here.", "t ", "t ## Section", "t ",
				"t the section text is here"},
		},
		{
			name:     "no final newline in the template",
			base:     "one line\ntwo line",
			template: "one line\ntwo lines",
			project:  "one line\ntwo line\n",
			result:   "one line\ntwo lines",
			lines:    []string{"t one line", "t two lines"},
		},
	}
}

func (c provCase) baseBytes() []byte {
	if c.noBase {
		return nil
	}
	return []byte(c.base)
}

func TestMergeFileLayersTheProjectOverTheTemplate(t *testing.T) {
	for _, c := range provCases() {
		t.Run(c.name, func(t *testing.T) {
			got := MergeFile(c.baseBytes(), !c.noBase, []byte(c.template), []byte(c.project))
			checkProv(t, got, c.result, c.lines, c.blocks)
			if got.Base == c.noBase {
				t.Errorf("Base = %v, want %v", got.Base, !c.noBase)
			}
		})
	}
}

func TestClassifyOfTheMergedTextIsTheMerge(t *testing.T) {
	for _, c := range provCases() {
		t.Run(c.name, func(t *testing.T) {
			merged := MergeFile(c.baseBytes(), !c.noBase, []byte(c.template), []byte(c.project))
			got := Classify(c.baseBytes(), !c.noBase, []byte(c.template), []byte(c.project), merged.Text)
			if !reflect.DeepEqual(got, merged) {
				t.Errorf("Classify = %+v\nMergeFile = %+v", got, merged)
			}
		})
	}
}

func TestClassifyAResultSomeoneWrote(t *testing.T) {
	added := provCases()[1]
	same := provCases()[3]
	cases := []struct {
		name   string
		c      provCase
		result string
		lines  []string
		blocks []Block
	}{
		{
			name:   "the kept workflow file",
			c:      provCase{base: "states:\n  - ready\n  - done\nverify: make test\n", template: "states:\n  - ready\n  - review\n  - done\nverify: make test\n", project: "states:\n  - ready\n  - done\nverify: make check\n"},
			result: "states:\n  - ready\n  - done\nverify: make check\n",
			lines:  []string{"t states:", "t   - ready", "-t1   - review", "t   - done", "p verify: make check"},
			blocks: []Block{block(1, ClassTemplateDropped, 2, nil, []string{"  - review"}, nil)},
		},
		{
			name:   "a merger dropped a project line",
			c:      added,
			result: "# Title\n\nalpha uno\n\nbeta two\n",
			lines:  []string{"t # Title", "t ", "t alpha uno", "t ", "t beta two", "-p1 project line here"},
			blocks: []Block{block(1, ClassProjectDropped, 5, nil, nil, []string{"project line here"})},
		},
		{
			name:   "a merger dropped a template line",
			c:      added,
			result: "# Title\n\n\nbeta two\nproject line here\n",
			lines:  []string{"t # Title", "t ", "-t1 alpha uno", "t ", "t beta two", "p project line here"},
			blocks: []Block{block(1, ClassTemplateDropped, 2, nil, []string{"alpha uno"}, nil)},
		},
		{
			name:   "a merger settled a conflict with the project's side",
			c:      same,
			result: "line a\nproject b\nline c\n",
			lines:  []string{"t line a", "-t1 template b", "p project b", "t line c"},
			blocks: []Block{block(1, ClassTemplateDropped, 1, []string{"line b"}, []string{"template b"}, []string{"project b"})},
		},
		{
			name:   "a merger wrote a line of its own in a conflict",
			c:      same,
			result: "line a\nmerged b\nline c\n",
			lines:  []string{"t line a", "-t1 template b", "-p2 project b", "p merged b", "t line c"},
			blocks: []Block{
				block(1, ClassTemplateDropped, 1, []string{"line b"}, []string{"template b"}, []string{"project b"}),
				block(2, ClassProjectDropped, 1, []string{"line b"}, []string{"template b"}, []string{"project b"}),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Classify(tc.c.baseBytes(), !tc.c.noBase, []byte(tc.c.template), []byte(tc.c.project), []byte(tc.result))
			checkProv(t, got, tc.result, tc.lines, tc.blocks)
		})
	}
}

func TestCountsCountsLinesPerClass(t *testing.T) {
	c := provCases()[3]
	got := Classify([]byte(c.base), true, []byte(c.template), []byte(c.project), []byte("line a\nmerged b\nline c\n")).Counts()
	want := map[string]int{ClassTemplate: 2, ClassProject: 1, ClassTemplateDropped: 1, ClassProjectDropped: 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Counts = %v, want %v", got, want)
	}
}

func TestMergeFileOnALargeFile(t *testing.T) {
	var base, template, project strings.Builder
	for i := range 4000 {
		line := fmt.Sprintf("line %d of the file\n", i)
		base.WriteString(line)
		switch {
		case i%97 == 0:
			template.WriteString(fmt.Sprintf("template line %d\n", i))
			project.WriteString(line)
		case i%89 == 0:
			template.WriteString(line)
			project.WriteString(line + fmt.Sprintf("project line %d\n", i))
		default:
			template.WriteString(line)
			project.WriteString(line)
		}
	}
	got := MergeFile([]byte(base.String()), true, []byte(template.String()), []byte(project.String()))
	counts := got.Counts()
	if counts[ClassProject] != 44 || len(got.Blocks) != 0 {
		t.Errorf("counts = %v, blocks = %d; want 44 project lines and no block", counts, len(got.Blocks))
	}
}
