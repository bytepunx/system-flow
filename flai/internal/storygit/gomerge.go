package storygit

import (
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

// ErrGoNotSettled marks a Go file that MergeGo cannot merge by its top-level declarations.
var ErrGoNotSettled = errors.New("the Go file is not settled by its declarations; resolve the stop by hand")

// MergeGo merges a Go file from a stopped rebase's three versions by its top-level declarations (ADR-0326).
//
// Each side must be base with whole declarations added. At each place it
// keeps ours' additions, then theirs', and a declaration both add there with
// the same text once. ours is the branch being rebased onto and theirs the
// commit being replayed, as Stages names them. A file it cannot settle is an
// error wrapping ErrGoNotSettled that says why.
func MergeGo(base, ours, theirs string) (string, error) {
	b, err := cutGo("base", base)
	if err != nil {
		return "", err
	}
	o, err := cutGo("ours", ours)
	if err != nil {
		return "", err
	}
	t, err := cutGo("theirs", theirs)
	if err != nil {
		return "", err
	}
	oAdd, err := goAdditions("ours", b, o)
	if err != nil {
		return "", err
	}
	tAdd, err := goAdditions("theirs", b, t)
	if err != nil {
		return "", err
	}
	decls, err := mergeGoDecls(b.decls, oAdd, tAdd)
	if err != nil {
		return "", err
	}
	text := renderGo(b.head, decls)
	formatted, err := format.Source([]byte(text))
	switch {
	case err != nil:
		return "", goNotSettled("the merged file does not parse: %v", err)
	case string(formatted) != text:
		return "", goNotSettled("the merged file is not as gofmt writes it")
	}
	return text, nil
}

// goFile is a Go file cut into its head, the text before its first
// declaration that is not an import without the blank text that ends it, and
// its top-level declarations.
type goFile struct {
	head  string
	decls []goDecl
}

// goDecl is a top-level declaration: the blank text before it, its text from
// its doc comment to its end, the names it declares, and, in a merged file,
// whether a side added it.
type goDecl struct {
	sep, text string
	names     []string
	added     bool
}

// goNotSettled is an error wrapping ErrGoNotSettled that says why.
func goNotSettled(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrGoNotSettled, fmt.Sprintf(format, args...))
}

// cutGo parses one version of a Go file, named side in errors, and cuts it
// into its head and declarations; the text between two declarations, and
// after the last, must be blank.
func cutGo(side, src string) (goFile, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, side, src, parser.ParseComments)
	if err != nil {
		return goFile{}, goNotSettled("%s does not parse: %v", side, err)
	}
	tf := fset.File(f.Package)
	rest := f.Decls
	for len(rest) > 0 && isImportDecl(rest[0]) {
		rest = rest[1:]
	}
	headEnd := len(src)
	if len(rest) > 0 {
		headEnd = tf.Offset(declStart(rest[0]))
	}
	out := goFile{head: strings.TrimRight(src[:headEnd], " \t\r\n")}
	prev := len(out.head)
	for _, d := range rest {
		start, end := tf.Offset(declStart(d)), tf.Offset(d.End())
		if gap := src[prev:start]; strings.TrimSpace(gap) != "" {
			return goFile{}, goNotSettled("%s has text between declarations that belongs to none: %q", side, firstLine(gap))
		}
		out.decls = append(out.decls, goDecl{sep: src[prev:start], text: src[start:end], names: declNames(d)})
		prev = end
	}
	if tail := src[prev:]; strings.TrimSpace(tail) != "" {
		return goFile{}, goNotSettled("%s has text after its last declaration that belongs to none: %q", side, firstLine(tail))
	}
	return out, nil
}

// isImportDecl reports whether d is an import declaration.
func isImportDecl(d ast.Decl) bool {
	g, ok := d.(*ast.GenDecl)
	return ok && g.Tok == token.IMPORT
}

// declStart is where a declaration begins: at its doc comment when it has one.
func declStart(d ast.Decl) token.Pos {
	switch d := d.(type) {
	case *ast.FuncDecl:
		if d.Doc != nil {
			return d.Doc.Pos()
		}
	case *ast.GenDecl:
		if d.Doc != nil {
			return d.Doc.Pos()
		}
	}
	return d.Pos()
}

// declNames are the names a declaration declares at the package's top level,
// a method's as "Recv.Name", without "_" and init functions.
func declNames(d ast.Decl) []string {
	var names []string
	switch d := d.(type) {
	case *ast.FuncDecl:
		switch {
		case d.Recv != nil && len(d.Recv.List) > 0:
			names = append(names, receiverType(d.Recv.List[0].Type)+"."+d.Name.Name)
		case d.Name.Name != "init" && d.Name.Name != "_":
			names = append(names, d.Name.Name)
		}
	case *ast.GenDecl:
		for _, s := range d.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				names = append(names, s.Name.Name)
			case *ast.ValueSpec:
				for _, n := range s.Names {
					names = append(names, n.Name)
				}
			}
		}
	}
	return slices.DeleteFunc(names, func(n string) bool { return n == "_" })
}

// receiverType is the name of a method's receiver type, without its pointer
// and its type parameters.
func receiverType(e ast.Expr) string {
	for {
		switch t := e.(type) {
		case *ast.StarExpr:
			e = t.X
		case *ast.ParenExpr:
			e = t.X
		case *ast.IndexExpr:
			e = t.X
		case *ast.IndexListExpr:
			e = t.X
		case *ast.Ident:
			return t.Name
		default:
			return fmt.Sprintf("%T", e)
		}
	}
}

// firstLine is the first non-blank line of text, trimmed, for an error.
func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return line
}

// describeDecl names a declaration for an error: by the names it declares,
// or by its first line when it declares none.
func describeDecl(d goDecl) string {
	if len(d.names) > 0 {
		return strings.Join(d.names, ", ")
	}
	return fmt.Sprintf("%q", firstLine(d.text))
}

// goAdditions checks that side is base with whole declarations added and
// returns them by place: place k is after base's declaration k-1, place 0
// right after the head.
func goAdditions(name string, base, side goFile) ([][]goDecl, error) {
	if side.head != base.head {
		return nil, goNotSettled("%s changes the text before the first declaration, the package clause and the imports included", name)
	}
	places := make([][]goDecl, len(base.decls)+1)
	i := 0
	for _, d := range side.decls {
		if i < len(base.decls) && d.text == base.decls[i].text {
			i++
			continue
		}
		places[i] = append(places[i], d)
	}
	if i < len(base.decls) {
		return nil, goNotSettled("%s changes, moves, or removes the declaration of %s", name, describeDecl(base.decls[i]))
	}
	return places, nil
}

// mergeGoDecls lays out base's declarations with, at each place, ours'
// additions, then theirs' that ours lacks there. It refuses two additions of
// one name by the two sides, and a merged file that declares a name twice.
func mergeGoDecls(base []goDecl, oAdd, tAdd [][]goDecl) ([]goDecl, error) {
	oursNames := map[string]bool{}
	for _, place := range oAdd {
		for _, d := range place {
			for _, n := range d.names {
				oursNames[n] = true
			}
		}
	}
	var out []goDecl
	for k := range oAdd {
		for _, d := range oAdd[k] {
			d.added = true
			out = append(out, d)
		}
		for _, d := range tAdd[k] {
			if slices.ContainsFunc(oAdd[k], func(o goDecl) bool { return o.text == d.text }) {
				continue
			}
			for _, n := range d.names {
				if oursNames[n] {
					return nil, goNotSettled("both sides add a declaration of %s", n)
				}
			}
			d.added = true
			out = append(out, d)
		}
		if k < len(base) {
			out = append(out, base[k])
		}
	}
	seen := map[string]bool{}
	for _, d := range out {
		for _, n := range d.names {
			if seen[n] {
				return nil, goNotSettled("the merged file declares %s twice", n)
			}
			seen[n] = true
		}
	}
	return out, nil
}

// renderGo writes the merged file: the head, then each declaration after
// base's blank text before it, or after one blank line where a side added
// it or the one before it, and a final newline.
func renderGo(head string, decls []goDecl) string {
	var sb strings.Builder
	sb.WriteString(head)
	prevAdded := false
	for _, d := range decls {
		sep := d.sep
		if d.added || prevAdded {
			sep = "\n\n"
		}
		sb.WriteString(sep)
		sb.WriteString(d.text)
		prevAdded = d.added
	}
	sb.WriteString("\n")
	return sb.String()
}
