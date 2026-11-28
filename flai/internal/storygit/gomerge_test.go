package storygit

import (
	"errors"
	"go/format"
	"testing"
)

// goSrc joins a head and declarations into a Go file, one blank line between
// each, ending in a newline.
func goSrc(head string, decls ...string) string {
	out := head
	for _, d := range decls {
		out += "\n\n" + d
	}
	return out + "\n"
}

// goTest is a test function named Test<name> that logs its name.
func goTest(name string) string {
	return "func Test" + name + "(t *testing.T) {\n\tt.Log(\"" + name + "\")\n}"
}

// verifyHead is the head of a test file shaped like verify's select_test.go.
const verifyHead = "package verify\n\nimport \"testing\""

func TestMergeGoSettles(t *testing.T) {
	a, b, c, d := goTest("A"), goTest("B"), goTest("C"), goTest("D")
	for _, tc := range []struct {
		name, base, ours, theirs, want string
	}{
		{
			name:   "each side appends a test after the same one (I-0409)",
			base:   goSrc(verifyHead, a),
			ours:   goSrc(verifyHead, a, b),
			theirs: goSrc(verifyHead, a, c),
			want:   goSrc(verifyHead, a, b, c),
		},
		{
			name:   "additions at different places",
			base:   goSrc(verifyHead, b),
			ours:   goSrc(verifyHead, a, b),
			theirs: goSrc(verifyHead, b, c),
			want:   goSrc(verifyHead, a, b, c),
		},
		{
			name:   "both add at one middle place, ours first",
			base:   goSrc(verifyHead, a, d),
			ours:   goSrc(verifyHead, a, b, d),
			theirs: goSrc(verifyHead, a, c, d),
			want:   goSrc(verifyHead, a, b, c, d),
		},
		{
			name:   "an addition both make alike is kept once",
			base:   goSrc(verifyHead, a),
			ours:   goSrc(verifyHead, a, b),
			theirs: goSrc(verifyHead, a, b),
			want:   goSrc(verifyHead, a, b),
		},
		{
			name:   "doc comments travel with their declaration",
			base:   goSrc(verifyHead, "// TestA checks a.\n"+a),
			ours:   goSrc(verifyHead, "// TestA checks a.\n"+a, "// TestB checks b.\n"+b),
			theirs: goSrc(verifyHead, "// TestC checks c.\n"+c, "// TestA checks a.\n"+a),
			want:   goSrc(verifyHead, "// TestC checks c.\n"+c, "// TestA checks a.\n"+a, "// TestB checks b.\n"+b),
		},
		{
			name:   "a base without declarations takes both sides' in order",
			base:   "package verify\n",
			ours:   goSrc("package verify", "func A() {}"),
			theirs: goSrc("package verify", "func B() {}"),
			want:   goSrc("package verify", "func A() {}", "func B() {}"),
		},
		{
			name:   "methods of different receivers with one name both stay",
			base:   goSrc("package p", "type T struct{}", "type U struct{}"),
			ours:   goSrc("package p", "type T struct{}", "type U struct{}", "func (T) M() {}"),
			theirs: goSrc("package p", "type T struct{}", "type U struct{}", "func (*U) M() {}"),
			want:   goSrc("package p", "type T struct{}", "type U struct{}", "func (T) M() {}", "func (*U) M() {}"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MergeGo(tc.base, tc.ours, tc.theirs)
			if err != nil {
				t.Fatalf("MergeGo: %v", err)
			}
			if got != tc.want {
				t.Errorf("MergeGo =\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

func TestMergeGoKeepsAnUnchangedFile(t *testing.T) {
	base := "// Package p is a fixture.\npackage p\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n\n" +
		"// Limit bounds things.\nconst Limit = 3\n\n" +
		"var a = 1\nvar b = 2\n\n" +
		"// T is a type.\ntype T[E any] struct{ e E }\n\n" +
		"// M prints.\nfunc (t *T[E]) M() { fmt.Println(t.e) }\n\n" +
		"func init() {}\n\n" +
		"func up(s string) string { return strings.ToUpper(s) }\n"
	if formatted, err := format.Source([]byte(base)); err != nil || string(formatted) != base {
		t.Fatalf("fixture is not gofmt-clean: %v\n%s", err, formatted)
	}
	got, err := MergeGo(base, base, base)
	if err != nil {
		t.Fatalf("MergeGo: %v", err)
	}
	if got != base {
		t.Errorf("MergeGo(b, b, b) =\n%s\nwant\n%s", got, base)
	}
}

func TestMergeGoRefuses(t *testing.T) {
	a, b, c := goTest("A"), goTest("B"), goTest("C")
	base := goSrc(verifyHead, a)
	for _, tc := range []struct {
		name, base, ours, theirs string
	}{
		{
			name:   "a side edits an existing function's body",
			base:   base,
			ours:   goSrc(verifyHead, "func TestA(t *testing.T) {\n\tt.Log(\"changed\")\n}"),
			theirs: goSrc(verifyHead, a, c),
		},
		{
			name:   "a side adds an import",
			base:   base,
			ours:   goSrc("package verify\n\nimport (\n\t\"strings\"\n\t\"testing\"\n)", a, "var _ = strings.ToUpper"),
			theirs: goSrc(verifyHead, a, c),
		},
		{
			name:   "both add a function of one name with different bodies",
			base:   base,
			ours:   goSrc(verifyHead, a, b),
			theirs: goSrc(verifyHead, a, "func TestB(t *testing.T) {\n\tt.Log(\"other\")\n}"),
		},
		{
			name:   "both add a method of one receiver and name",
			base:   goSrc("package p", "type T struct{}"),
			ours:   goSrc("package p", "type T struct{}", "func (T) M() {}"),
			theirs: goSrc("package p", "type T struct{}", "func (t *T) M() { _ = t }"),
		},
		{
			name:   "a version that does not parse",
			base:   base,
			ours:   goSrc(verifyHead, a, b),
			theirs: "package verify\n\nfunc {\n",
		},
		{
			name:   "a free comment between declarations",
			base:   base,
			ours:   goSrc(verifyHead, a, "// a note", b),
			theirs: base,
		},
		{
			name:   "a side removes a base declaration",
			base:   goSrc(verifyHead, a, b),
			ours:   goSrc(verifyHead, a),
			theirs: goSrc(verifyHead, a, b, c),
		},
		{
			name:   "a side adds a name base declares",
			base:   goSrc(verifyHead, a),
			ours:   goSrc(verifyHead, "func TestA(t *testing.T) {}", a),
			theirs: base,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MergeGo(tc.base, tc.ours, tc.theirs)
			if !errors.Is(err, ErrGoNotSettled) {
				t.Fatalf("MergeGo = %q, %v; want an error wrapping ErrGoNotSettled", got, err)
			}
		})
	}
}
