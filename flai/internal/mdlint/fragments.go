package mdlint

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MD051, link-fragments: a link whose destination is a fragment alone,
// [Keys](#keys) or a definition [k]: #keys, must name an anchor of the same
// document (I-0473, S-0960). The anchors are what markdownlint's md051.mjs
// collects: each heading's GitHub slug, numbered when repeated, a heading's
// {#custom} anchor, the id of an HTML element and the name of an a element,
// #top, and GitHub's line fragments. Images and destinations with a path
// before the # are not judged, as markdownlint does not judge them.
//
// The lint refuses writes, so where mdlint cannot work out a heading's slug
// as micromark's tokens give it, or a destination as micromark reads it, it
// reports nothing in the document (ADR-0061).

var (
	customAnchorRe = regexp.MustCompile(`\{(#[a-z\d]+(?:[-_]+[a-z\d]+)*)\}`)
	lineFragmentRe = regexp.MustCompile(`^#(?:L\d+(?:C\d+)?-L\d+(?:C\d+)?|L\d+)$`)
	htmlAnchorRe   = regexp.MustCompile(`(?i)(?:^|\s)(id|name)\s*=\s*['"]?([^'"\s>]*)`)
	tagOpenRe      = regexp.MustCompile(`<([A-Za-z][^\s/>]*)`)
	definitionRe   = regexp.MustCompile(`^\[((?:[^\[\]\\]|\\.)*)\]:[ \t]*(?:<((?:[^<>\n\\]|\\.)*)>|([^\s<]\S*))(?:[ \t]+(?:"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|\((?:[^()\\]|\\.)*\)))?[ \t]*$`)
	charRefRe      = regexp.MustCompile(`^&(?:#[0-9]{1,7}|#[xX][0-9a-fA-F]{1,6}|[A-Za-z][A-Za-z0-9]{1,31});`)
)

// knownRefs are the named character references a slug drops for certain;
// any other name may or may not be one HTML knows.
var knownRefs = map[string]bool{"&amp;": true, "&lt;": true, "&gt;": true, "&quot;": true, "&apos;": true, "&nbsp;": true, "&copy;": true}

// definition is a link reference definition on one line: its line, its
// label as matched, its destination, and its text from the [ to the line's
// end, which markdownlint gives as the context.
type definition struct {
	line              int
	label, dest, text string
}

// fragments is the anchors of a document in markdownlint's order, each with
// the count md051.mjs keeps for it.
type fragments struct {
	count map[string]int
	keys  []string
}

func (f *fragments) set(key string, n int) {
	if _, ok := f.count[key]; !ok {
		f.keys = append(f.keys, key)
	}
	f.count[key] = n
}

func md051(c *Config, d *doc, in *inlineOut, add adder) {
	ignoreCase := c.boolOpt("MD051", "ignore_case", false)
	pattern, _ := c.strOpt("MD051", "ignored_pattern", "")
	if pattern == "" {
		pattern = "^$"
	}
	ignored, err := regexp.Compile(pattern)
	if err != nil {
		return // a JavaScript pattern Go cannot read: markdownlint judges it
	}
	for _, l := range d.lines {
		if !utf8.ValidString(l.raw) {
			return
		}
	}
	defs := definitions(d)
	labels := map[string]bool{}
	for _, df := range defs {
		labels[normalLabel(df.label)] = true
	}
	f := &fragments{count: map[string]int{}}
	f.set("#top", 0)
	for _, h := range d.headings {
		text, sure := slugText(h.text, labels)
		if !sure || strings.ContainsAny(text, "İΣ") {
			return // JavaScript lowers these as Go does not
		}
		frag := "#" + slug(text)
		if frag == "#" {
			continue
		}
		if n := f.count[frag]; n > 0 {
			f.set(fmt.Sprintf("%s-%d", frag, n), 0)
			f.set(frag, n+1)
		} else {
			f.set(frag, 1)
		}
		for _, m := range customAnchorRe.FindAllStringSubmatch(h.text, -1) {
			if _, ok := f.count[m[1]]; !ok {
				f.set(m[1], 1)
			}
		}
	}
	htmlAnchors(d, f)
	lower := map[string]string{}
	for _, k := range f.keys {
		if _, ok := lower[strings.ToLower(k)]; !ok {
			lower[strings.ToLower(k)] = k
		}
	}
	judge := func(line int, dest, context string) {
		frag, sure := unescapeDest(dest)
		if !sure || len(frag) < 2 || frag[0] != '#' {
			return
		}
		rest := frag[1:]
		if _, ok := f.count["#"+encodeURIComponent(rest)]; ok || lineFragmentRe.MatchString("#"+encodeURIComponent(rest)) || ignored.MatchString(rest) {
			return
		}
		if key, ok := lower[strings.ToLower(frag)]; ok {
			if !ignoreCase && key != frag {
				add(line, fmt.Sprintf("Expected: %s; Actual: %s", key, frag), context)
			}
			return
		}
		add(line, "", context)
	}
	defLines := map[int]bool{}
	for _, df := range defs {
		defLines[df.line] = true
	}
	for _, l := range in.links {
		if l.image || l.nested {
			continue
		}
		dest, ok := resourceDest(l.seg.text[l.paren+1 : l.close])
		if !ok {
			continue
		}
		line, _ := l.seg.where(l.open)
		if defLines[line] || d.lines[line].kind == kHeading && strings.HasPrefix(dest, "#tab/") {
			continue // a definition's title, or a docfx tab, which markdownlint leaves
		}
		context := l.seg.text[l.open : l.close+1]
		if strings.Contains(context, "\n") {
			context = ""
		}
		judge(line, dest, context)
	}
	for _, df := range defs {
		judge(df.line, df.dest, df.text)
	}
}

// definitions finds the link reference definitions written on one line each
// at the start of a paragraph. A definition over several lines is not found,
// and the rule does not judge it.
func definitions(d *doc) []definition {
	var out []definition
	for _, p := range d.paras {
		if p.heading != nil {
			continue
		}
		for _, i := range p.lines {
			text := d.lines[i].raw[d.lines[i].start:]
			m := definitionRe.FindStringSubmatchIndex(text)
			if m == nil {
				break
			}
			label := text[m[2]:m[3]]
			if strings.TrimSpace(label) == "" || strings.HasPrefix(label, "^") {
				break // no label, or a footnote's
			}
			dest := ""
			if m[4] >= 0 {
				dest = text[m[4]:m[5]]
			} else {
				dest = text[m[6]:m[7]]
				if !balanced(dest) {
					break
				}
			}
			out = append(out, definition{line: i, label: label, dest: dest, text: text})
		}
	}
	return out
}

func normalLabel(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// balanced reports whether a bare destination's unescaped parentheses
// balance, as CommonMark requires of one.
func balanced(s string) bool {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}

// resourceDest reads a link's resource, what its parentheses hold, as
// CommonMark does: a destination, bare or in angle brackets, then an
// optional title. ok is false when the resource is not a valid one, so the
// brackets are no link.
func resourceDest(s string) (string, bool) {
	ws := func(i int) int {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') {
			i++
		}
		return i
	}
	i := ws(0)
	var dest string
	switch {
	case i == len(s):
		return "", true
	case s[i] == '<':
		j := i + 1
		for ; j < len(s) && s[j] != '>'; j++ {
			switch s[j] {
			case '\\':
				j++
			case '<', '\n':
				return "", false
			}
		}
		if j >= len(s) {
			return "", false
		}
		dest, i = s[i+1:j], j+1
	default:
		j := i
		for j < len(s) && s[j] > ' ' {
			if s[j] == '\\' {
				j++
			}
			j++
		}
		if j > len(s) {
			j = len(s)
		}
		dest, i = s[i:j], j
		if !balanced(dest) {
			return "", false
		}
	}
	k := ws(i)
	if k == len(s) {
		return dest, true
	}
	if k == i {
		return "", false
	}
	closer := map[byte]byte{'"': '"', '\'': '\'', '(': ')'}[s[k]]
	if closer == 0 {
		return "", false
	}
	j := k + 1
	for ; j < len(s) && s[j] != closer; j++ {
		if s[j] == '\\' {
			j++
		} else if s[k] == '(' && s[j] == '(' {
			return "", false
		}
	}
	if j >= len(s) || ws(j+1) != len(s) {
		return "", false
	}
	return dest, true
}

// unescapeDest is a destination's text as markdownlint reads it: escapes
// resolved. sure is false when it holds a character reference, which
// micromark drops from the text markdownlint reads.
func unescapeDest(s string) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && i+1 < len(s) && isASCIIPunct(s[i+1]):
			i++
		case s[i] == '&' && charRefRe.MatchString(s[i:]):
			return "", false
		}
		b.WriteByte(s[i])
	}
	return b.String(), true
}

// htmlAnchors adds the id of every HTML element and the name of every a
// element. It reads every line, code too, and an attribute on a line no tag
// opens: an anchor too many only lets a broken link by, where one too few
// would refuse a good one.
func htmlAnchors(d *doc, f *fragments) {
	for _, l := range d.lines {
		if !strings.Contains(strings.ToLower(l.raw), "id") && !strings.Contains(strings.ToLower(l.raw), "name") {
			continue
		}
		for _, m := range htmlAnchorRe.FindAllStringSubmatchIndex(l.raw, -1) {
			if strings.EqualFold(l.raw[m[2]:m[3]], "name") {
				tags := tagOpenRe.FindAllStringSubmatch(l.raw[:m[2]], -1)
				if len(tags) > 0 && !strings.EqualFold(tags[len(tags)-1][1], "a") {
					continue
				}
			}
			f.set("#"+l.raw[m[4]:m[5]], 0)
		}
	}
}

// slugText is the text of a heading that markdownlint makes its slug from:
// the text of its data, code, and escapes, without the destinations of its
// links, its images, its HTML, character references, emphasis markers, and
// literal autolinks. labels are the document's definitions, which decide
// whether brackets are a reference. sure is false where mdlint cannot tell
// what micromark makes of the text.
func slugText(text string, labels map[string]bool) (string, bool) {
	seg := &segment{}
	seg.add(0, text, 0)
	tmp := &inlineOut{}
	parseInline(seg, tmp)
	drop := map[int]bool{}
	for _, e := range tmp.emphs {
		if e.char != '_' {
			continue // an asterisk is punctuation the slug drops anyway
		}
		for k := e.from; k < e.inner; k++ {
			drop[k] = true
		}
		for k := e.inEnd; k < e.to; k++ {
			drop[k] = true
		}
	}
	var b strings.Builder
	sure, bracket := true, false
	var walk func(from, to int, label bool)
	walk = func(from, to int, label bool) {
		t := text[:to]
		for i := from; i < to && sure; {
			c := t[i]
			switch {
			case drop[i] || c == '\n':
				i++
			case c == '\\' && i+1 < to && isASCIIPunct(t[i+1]):
				b.WriteByte(t[i+1])
				i += 2
			case c == '`':
				n := runLen(t, i, '`')
				k := codeClose(t, i+n, n)
				if k < 0 {
					b.WriteString(t[i : i+n])
					i += n
					continue
				}
				code := t[i+n : k]
				if strings.HasPrefix(code, "\n") || strings.HasSuffix(code, "\n") {
					sure = false
					return
				}
				code = strings.ReplaceAll(code, "\n", "")
				if len(code) > 1 && code[0] == ' ' && code[len(code)-1] == ' ' && strings.Trim(code, " ") != "" {
					code = code[1 : len(code)-1]
				}
				b.WriteString(code)
				i = k + n
			case c == '<':
				n := 0
				if strings.HasPrefix(t[i:], "<!--") {
					if k := strings.Index(t[i+4:], "-->"); k >= 0 {
						n = 4 + k + 3
					}
				}
				for _, re := range []*regexp.Regexp{autolinkRe, emailRe, openTagRe, closeTagRe} {
					if n == 0 {
						n = len(re.FindString(t[i:]))
					}
				}
				if n == 0 {
					n = 1
					b.WriteByte(c)
				}
				i += n
			case c == '&':
				ref := charRefRe.FindString(t[i:])
				switch {
				case ref == "":
					b.WriteByte(c)
					i++
				case ref[1] == '#' || knownRefs[ref]:
					i += len(ref)
				default:
					sure = false
				}
			case c == '$' && strings.IndexByte(t[i+1:], '$') >= 0:
				sure = false // math, whose text micromark reads its own way
			case c == '!' && i+1 < to && t[i+1] == '[':
				end := matchBracket(t, i+1, to)
				if end < 0 {
					b.WriteByte(c)
					i++
					continue
				}
				if next, ok := linkTail(t, end, to); ok {
					i = next // an inline image: dropped
					continue
				}
				ref, refEnd := refLabel(t, i+1, end, to)
				if !labels[normalLabel(ref)] {
					sure = false
					return
				}
				i = refEnd + 1 // a reference image: dropped
			case c == '[':
				end := matchBracket(t, i, to)
				if end < 0 {
					b.WriteByte(c)
					bracket = true
					i++
					continue
				}
				if next, ok := linkTail(t, end, to); ok {
					walk(i+1, end, true)
					i = next
					continue
				}
				if end+1 < to && t[end+1] == '[' {
					ref, refEnd := refLabel(t, i, end, to)
					if refEnd < 0 || !labels[normalLabel(ref)] {
						sure = false
						return
					}
					walk(i+1, end, true)
					i = refEnd + 1
					continue
				}
				b.WriteByte(c) // a shortcut reference or text: the brackets go either way
				bracket = true
				i++
			case c == 'h' && bareURL(t, i) > 0 || (c == 'w' || c == 'W') && bareWww(t, i, from) > 0 || isAtext(c) && bareEmail(t, i) > 0:
				if label || bracket {
					sure = false // micromark takes no literal autolink while a [ is open
					return
				}
				n := bareURL(t, i)
				if n == 0 {
					n = bareWww(t, i, from)
				}
				if n == 0 {
					n = bareEmail(t, i)
				}
				i += n // a literal autolink: dropped
			default:
				_, size := utf8.DecodeRuneInString(t[i:])
				b.WriteString(t[i : i+size])
				i += size
			}
		}
	}
	walk(0, len(text), false)
	return b.String(), sure
}

// linkTail returns where an inline link or image ends when a valid resource
// follows its label's ] at end.
func linkTail(t string, end, to int) (int, bool) {
	j := end + 1
	if j >= to || t[j] != '(' {
		return 0, false
	}
	k := matchParen(t, j, to)
	if k < 0 {
		return 0, false
	}
	if _, ok := resourceDest(t[j+1 : k]); !ok {
		return 0, false
	}
	return k + 1, true
}

// refLabel returns the reference a label whose [ is at open and ] at end
// names, and where it ends: the second label of a full reference, the first
// of a collapsed or shortcut one.
func refLabel(t string, open, end, to int) (string, int) {
	if end+1 < to && t[end+1] == '[' {
		k := strings.IndexByte(t[end+2:to], ']')
		if k < 0 {
			return "", -1
		}
		if k == 0 {
			return t[open+1 : end], end + 2
		}
		return t[end+2 : end+2+k], end + 2 + k
	}
	return t[open+1 : end], end
}

// slug is GitHub's slug of a heading's text, as markdownlint computes it:
// lower case, every character but letters, marks, numbers, connector
// punctuation, hyphens, and spaces dropped, spaces to hyphens, then
// encodeURIComponent.
func slug(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.Pc):
			b.WriteRune(r)
		}
	}
	return encodeURIComponent(b.String())
}

// encodeURIComponent is JavaScript's, on valid UTF-8.
func encodeURIComponent(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isAlnum(c) || strings.IndexByte("-_.!~*'()", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}
