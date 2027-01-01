package manifest

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
)

// delegateKey is the manifest key of the delegate's settings.
const delegateKey = "roles." + DelegateRole

// plainKey is a key that needs no quotes in a dotted name.
var plainKey = regexp.MustCompile(`^[\w-]+$`)

// DelegateSettingsChanged is the keys under roles.delegate that differ
// between two versions of system-flow.yaml, each written out, such as
// roles.delegate.permissions.spend, sorted. The operator alone accepts a
// story that changes one (TH-1835).
//
// It compares what the files say and not what flai makes of it, so a key set
// to its default counts, and so does a key flai does not know. Aliases and
// merge keys are resolved; comments, the order of keys, and the layout do not
// count. A block added or removed is named key by key, an empty one by its
// own name, and a list as a whole. A version that is nil or empty, as for a
// file that is not there, has no settings. A version that does not parse is
// an error that says which one: before or after.
func DelegateSettingsChanged(before, after []byte) ([]string, error) {
	was, err := readDelegate(before)
	if err != nil {
		return nil, fmt.Errorf("the version before: %w", err)
	}
	is, err := readDelegate(after)
	if err != nil {
		return nil, fmt.Errorf("the version after: %w", err)
	}
	keys := append(changedKeys(delegateKey, was.asYAML, is.asYAML), changedKeys(delegateKey, was.asDecoded, is.asDecoded)...)
	slices.Sort(keys)
	return slices.Compact(keys), nil
}

// written is a value of the manifest, and whether the file has its key at
// all: a key without a value is not an absent one.
type written struct {
	value any
	set   bool
}

// delegateBlock is roles.delegate of one version, read in two ways. They
// differ only where a merge key and the block, or two merged maps, set the
// same key. YAML then takes the block's own value, and the first map's. The
// decoder flai reads its manifest with takes the one written last. A change
// that only one of the two shows is still a change.
type delegateBlock struct {
	asYAML, asDecoded written
}

func readDelegate(data []byte) (delegateBlock, error) {
	var b delegateBlock
	var decoded map[string]any
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		return b, fmt.Errorf("%s does not parse: %w", File, err)
	}
	file, err := parser.ParseBytes(data, 0)
	if err != nil {
		return b, fmt.Errorf("%s does not parse: %w", File, err)
	}
	var resolved map[string]any
	// Like Unmarshal, read the first document only.
	if len(file.Docs) > 0 && file.Docs[0].Body != nil {
		body := file.Docs[0].Body
		ast.Walk(mergesFirst{}, body)
		if err := yaml.NodeToValue(body, &resolved); err != nil {
			return b, fmt.Errorf("%s does not parse: %w", File, err)
		}
	}
	if b.asDecoded, err = delegateOf(decoded); err != nil {
		return b, err
	}
	b.asYAML, err = delegateOf(resolved)
	return b, err
}

// delegateOf is roles.delegate of a parsed manifest.
func delegateOf(m map[string]any) (written, error) {
	if m["roles"] == nil {
		return written{}, nil
	}
	roles, ok := m["roles"].(map[string]any)
	if !ok {
		return written{}, fmt.Errorf("roles in %s is not a map of roles, so the delegate's settings cannot be read from it", File)
	}
	return valueOf(roles, DelegateRole), nil
}

func valueOf(m map[string]any, key string) written {
	v, ok := m[key]
	return written{value: v, set: ok}
}

// mergesFirst puts what each map merges in before the map's own keys, and the
// maps of a merged list last to first. The decoder lets the last one win, so
// it then reads merge keys as YAML defines them.
type mergesFirst struct{}

// Visit reorders one node, and goes on to those beneath it.
func (v mergesFirst) Visit(n ast.Node) ast.Visitor {
	switch n := n.(type) {
	case *ast.MappingNode:
		slices.SortStableFunc(n.Values, func(a, b *ast.MappingValueNode) int {
			switch am, bm := a.Key.IsMergeKey(), b.Key.IsMergeKey(); {
			case am && !bm:
				return -1
			case bm && !am:
				return 1
			}
			return 0
		})
	case *ast.MappingValueNode:
		if list, ok := n.Value.(*ast.SequenceNode); ok && n.Key.IsMergeKey() {
			slices.Reverse(list.Values)
		}
	}
	return v
}

// changedKeys is the keys at and under key whose values differ.
func changedKeys(key string, was, is written) []string {
	if reflect.DeepEqual(was, is) {
		return nil
	}
	wasMap, _ := was.value.(map[string]any)
	isMap, _ := is.value.(map[string]any)
	names := slices.Collect(maps.Keys(wasMap))
	for k := range isMap {
		if _, ok := wasMap[k]; !ok {
			names = append(names, k)
		}
	}
	var out []string
	for _, k := range names {
		name := k
		if !plainKey.MatchString(k) {
			name = strconv.Quote(k)
		}
		out = append(out, changedKeys(key+"."+name, valueOf(wasMap, k), valueOf(isMap, k))...)
	}
	// The keys beneath say it all, unless there are none, or one side is a
	// single value or a list.
	if len(names) == 0 || was.single() || is.single() {
		out = append(out, key)
	}
	return out
}

// single reports whether the value is neither a map nor empty.
func (w written) single() bool {
	_, isMap := w.value.(map[string]any)
	return w.value != nil && !isMap
}
