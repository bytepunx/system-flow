package manifest

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"
)

// listEntry is one item of a list flai manifest set writes, a test tier or a
// component of the kluster: block, with its fields in the order they are
// written.
type listEntry struct {
	name   string
	fields []mapField
}

// mapField is a key of a mapping flai writes: its value on one line of YAML,
// or, when fields is not nil, a mapping of those under it.
type mapField struct {
	key, value string
	fields     []mapField
}

// lines are the field's lines where it replaces none.
func (n mapField) lines() []string {
	if n.fields == nil {
		return []string{n.key + ": " + n.value}
	}
	return append([]string{n.key + ":"}, prefixed("  ", oldFields{}.lines(n.fields))...)
}

// mapLines are the lines of the field n at indent, keeping the comments of
// the lines old they replace: those of each field still in it with that
// field, at any depth, and those of one no longer in it where they were. They
// are old as it is when it says what n does, and so is each field of it that
// says what it did.
func mapLines(n mapField, indent string, old []string) []string {
	f := oldField{lines: dedented(old, len(indent))}
	if len(old) > 0 && f.says(n) {
		return old
	}
	above, lines := f.written(n)
	return prefixed(indent, slices.Concat(above, lines))
}

// listLines are the lines of a list of entries under key at indent, one entry
// an item and each of its fields on one line, keeping the comments of the
// lines old they replace: the key's line's, those that head and end the list,
// and those of each item whose name is still among entries, with that item. An
// item's field that says what it did keeps its lines.
func listLines(entries []listEntry, indent, key string, old []string) []string {
	was := readList(old)
	if len(entries) == 0 {
		comments := commentsIn(slices.Concat(was.head, was.foot))
		return append([]string{keyLine(indent, key, "[]", oldLine(old))}, prefixed(indent+"  ", comments)...)
	}
	head := indent + key + ":"
	if rest, ok := keyRest(oldLine(old), key); ok {
		_, comment := splitComment(rest)
		head = withComment(head, comment)
	}
	out := append([]string{head}, prefixed(indent+"  ", was.head)...)
	for _, e := range entries {
		out = append(out, was.item(e.name).lines(e.fields, indent+"  ")...)
	}
	return append(out, prefixed(indent+"  ", was.foot)...)
}

// commandLines are the lines of a command's arguments under key at indent,
// laid out as the lines old they replace are: a block list an argument an
// item, each still in it with its comments and the comments of one no longer
// in it above the key, and any other on one line. They are old as it is when
// it says the same.
func commandLines(args []string, indent, key string, old []string) []string {
	n := mapField{key: key, value: flowList(args)}
	l := readList(old)
	if len(l.items) == 0 || (oldField{lines: dedented(old, len(indent))}).says(n) {
		return mapLines(n, indent, old)
	}
	in := dashIndent(old)
	list := append([]string{blockHead(indent, key, old[0])}, prefixed(in, l.head)...)
	for _, arg := range args {
		i := slices.IndexFunc(l.items, func(it oldItem) bool { return it.says(arg) })
		if i < 0 {
			list = append(list, in+"- "+yamlScalar(arg))
			continue
		}
		list = append(list, l.items[i].placed(l.items[i].all(), in)...)
		l.items = slices.Delete(l.items, i, i+1)
	}
	var gone []string
	for _, it := range l.items {
		gone = slices.Concat(gone, commentsIn(it.above), commentsIn(it.all()))
	}
	return append(prefixed(indent, gone), list...)
}

// dashIndent is the indent of the items of a block list, its key's line
// first.
func dashIndent(list []string) string {
	i := slices.IndexFunc(list[1:], isItem)
	return indent(list[1+i])
}

// says reports whether the item is the text arg.
func (it oldItem) says(arg string) bool {
	var text string
	return yaml.Unmarshal([]byte(strings.Join(it.all(), "\n")), &text) == nil && text == arg
}

// oldLine is the first of the lines a write replaces, the key's, or empty
// when it replaces none.
func oldLine(old []string) string {
	if len(old) == 0 {
		return ""
	}
	return old[0]
}

// oldList is a list as the manifest has it: the comments that head it, its
// items, and the comments below the last that are not its own, such as an item
// commented out. A list not written as a block has no items and all its
// comments at its head.
type oldList struct {
	head, foot []string
	items      []oldItem
}

// oldItem is an item of a list as the manifest has it: the comments on lines
// above it, which go where it goes, and its fields. Its lines are without its
// indent.
type oldItem struct {
	oldFields
	name  string
	above []string
}

// oldFields are the fields of a mapping as the manifest has them, and the
// comments below the last. Their lines are without its indent.
type oldFields struct {
	fields []oldField
	below  []string
}

// oldField is a field of a mapping as the manifest has it: the comments on
// the lines above it and its own lines. Its key is empty when the mapping is
// not laid out a field a line, as a flow mapping is not.
type oldField struct {
	key          string
	above, lines []string
}

// item is the item named name, or one with nothing to keep.
func (l oldList) item(name string) oldItem {
	if i := slices.IndexFunc(l.items, func(it oldItem) bool { return it.name == name }); i >= 0 {
		return l.items[i]
	}
	return oldItem{}
}

// readList reads a list's lines, its key's first.
func readList(lines []string) oldList {
	if len(lines) == 0 {
		return oldList{}
	}
	lines = lines[1:]
	first := slices.IndexFunc(lines, isContent)
	if first < 0 || !isItem(lines[first]) {
		head := commentsIn(lines)
		if len(head) > 0 {
			head = append(head, "") // apart from the first item's own comments
		}
		return oldList{head: head}
	}
	dash := len(indent(lines[first]))
	var starts []int
	for i := first; i < len(lines); i++ {
		if isItem(lines[i]) && len(indent(lines[i])) == dash {
			starts = append(starts, i)
		}
	}
	var l oldList
	// a comment above the first item heads the list when a blank line parts
	// them, and is the first item's otherwise
	above := dedented(lines[:first], dash)
	for i := len(above) - 1; i >= 0; i-- {
		if above[i] == "" && slices.ContainsFunc(above[:i], func(s string) bool { return s != "" }) {
			l.head, above = above[:i+1], above[i+1:]
			break
		}
	}
	for n, at := range starts {
		to := len(lines)
		if n+1 < len(starts) {
			to = starts[n+1]
		}
		end := contentEnd(lines, at, to)
		// below the item's last line, the comments indented past the dash are
		// its own, and the rest the next item's
		own := end
		for i := end; i < to; i++ {
			if t := strings.TrimSpace(lines[i]); t != "" && len(indent(lines[i])) <= dash {
				break
			} else if t != "" {
				own = i + 1
			}
		}
		it := readItem(lines[at:own], dash)
		it.above = above
		l.items = append(l.items, it)
		above = dedented(lines[own:to], dash)
	}
	l.foot = above
	return l
}

// isItem reports whether a line begins an item of a block list.
func isItem(line string) bool {
	t := strings.TrimSpace(line)
	return t == "-" || strings.HasPrefix(t, "- ")
}

// fieldStart is a line that begins a field of a mapping, its key plain.
var fieldStart = regexp.MustCompile(`^([A-Za-z_][\w.-]*):(\s|$)`)

// readItem reads an item's lines, its first with its dash at the column dash.
func readItem(lines []string, dash int) oldItem {
	lines = slices.Clone(lines)
	lines[0] = strings.Repeat(" ", dash+1) + lines[0][dash+1:]
	if strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	it := oldItem{oldFields: readFields(lines)}
	for _, f := range it.fields {
		if name, ok := readYAML[any](strings.Join(f.lines, "\n"))["name"]; ok && it.name == "" {
			it.name = fmt.Sprint(name)
		}
	}
	return it
}

// readFields reads the lines of a mapping, at the indent of its first field.
func readFields(lines []string) oldFields {
	if i := slices.IndexFunc(lines, isContent); i >= 0 {
		lines = dedented(lines, len(indent(lines[i])))
	}
	var o oldFields
	var pending []string // the comments since the last content line
	for _, line := range lines {
		if !isContent(line) {
			pending = append(pending, line)
			continue
		}
		m := fieldStart.FindStringSubmatch(line)
		if m == nil && len(o.fields) > 0 {
			f := &o.fields[len(o.fields)-1]
			f.lines = append(append(f.lines, pending...), line)
		} else {
			f := oldField{above: pending, lines: []string{line}}
			if m != nil {
				f.key = m[1]
			}
			o.fields = append(o.fields, f)
		}
		pending = nil
	}
	o.below = pending
	return o
}

// lines are the item's lines with its dash at the indent in, each field
// written as oldFields.lines says.
func (it oldItem) lines(fields []mapField, in string) []string {
	return it.placed(it.oldFields.lines(fields), in)
}

// placed are lines as the item's, with its dash at the indent in and the
// comments above it.
func (it oldItem) placed(lines []string, in string) []string {
	out := prefixed(in, it.above)
	first := max(slices.IndexFunc(lines, isContent), 0)
	out = append(out, prefixed(in, lines[:first])...)
	out = append(out, in+"- "+lines[first])
	return append(out, prefixed(in+"  ", lines[first+1:])...)
}

// lines are the mapping's lines with fields, each written anew unless it says
// what it did; the comments of a field no longer there stay where it was.
func (o oldFields) lines(fields []mapField) []string {
	had := map[string]oldField{}
	var gone []string
	for _, f := range o.fields {
		if f.key == "" || !slices.ContainsFunc(fields, func(n mapField) bool { return n.key == f.key }) {
			gone = slices.Concat(gone, f.above, commentsIn(f.lines))
			continue
		}
		f.above = slices.Concat(gone, f.above)
		had[f.key], gone = f, nil
	}
	var out []string
	for _, n := range fields {
		above, lines := had[n.key].written(n)
		out = slices.Concat(out, above, lines)
	}
	return slices.Concat(out, gone, o.below)
}

// all are the mapping's lines as they were.
func (o oldFields) all() []string {
	var out []string
	for _, f := range o.fields {
		out = slices.Concat(out, f.above, f.lines)
	}
	return append(out, o.below...)
}

// written is the field as n, with the comments above it: its lines as they
// were when they say what n does. Otherwise a value is one line with its
// comment, and the comments inside it above it, and a mapping keeps its key's
// line's comment and those of the fields still in it.
func (f oldField) written(n mapField) (above, lines []string) {
	if len(f.lines) == 0 {
		return nil, n.lines()
	}
	if f.says(n) {
		return f.above, f.lines
	}
	inside := slices.Concat(f.above, commentsIn(f.lines[1:]))
	if n.fields == nil {
		return inside, []string{keyLine("", n.key, n.value, f.lines[0])}
	}
	head := blockHead("", n.key, f.lines[0])
	if !f.isBlock(n.key) {
		return inside, append([]string{head}, n.lines()[1:]...)
	}
	return f.above, append([]string{head}, prefixed("  ", readFields(f.lines[1:]).lines(n.fields))...)
}

// isBlock reports whether the field's value is on the lines below its key's.
func (f oldField) isBlock(key string) bool {
	rest, ok := keyRest(f.lines[0], key)
	value, _ := splitComment(rest)
	return ok && value == ""
}

// says reports whether the field's lines say what n does, in whatever order a
// mapping's are and whether or not a value that reads as a number or a
// boolean is quoted.
func (f oldField) says(n mapField) bool {
	was, now := strings.Join(f.lines, "\n"), strings.Join(n.lines(), "\n")
	if sameYAML[any](was, now) {
		return true
	}
	if n.fields == nil {
		return sameYAML[string](was, now)
	}
	if !f.isBlock(n.key) {
		return false
	}
	had := readFields(f.lines[1:]).fields
	return len(had) == len(n.fields) && !slices.ContainsFunc(n.fields, func(c mapField) bool {
		i := slices.IndexFunc(had, func(h oldField) bool { return h.key == c.key })
		return i < 0 || !had[i].says(c)
	})
}

// sameYAML reports whether two YAML mappings of T read the same.
func sameYAML[T any](a, b string) bool {
	x, y := readYAML[T](a), readYAML[T](b)
	return y != nil && reflect.DeepEqual(x, y)
}

// readYAML is a YAML mapping of T, or nil when the text is not one.
func readYAML[T any](text string) map[string]T {
	var doc map[string]T
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return nil
	}
	return doc
}

// commentsIn are the comments of lines, after a value or alone, each on a
// line of its own.
func commentsIn(lines []string) []string {
	var out []string
	for _, line := range lines {
		if _, comment := splitComment(line); comment != "" {
			out = append(out, comment)
		}
	}
	return out
}

// dedented are lines with up to n columns of their indent taken off, a blank
// one empty.
func dedented(lines []string, n int) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			out[i] = line[min(n, len(indent(line))):]
		}
	}
	return out
}

// prefixed are lines at the indent in, an empty one left empty.
func prefixed(in string, lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		if line != "" {
			out[i] = in + line
		}
	}
	return out
}

// listEnd is the line after the last line of the list whose key is at sp: past
// its last content line, the comments indented deeper than the key are the
// list's.
func listEnd(lines []string, sp span) int {
	end := sp.end
	for i := sp.end; i < len(lines) && !isContent(lines[i]); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		if len(indent(lines[i])) <= len(indent(lines[sp.at])) {
			break
		}
		end = i + 1
	}
	return end
}
