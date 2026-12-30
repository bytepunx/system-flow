package mdlint

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"
)

// ConfigFiles are the files at a project's root that markdownlint-cli2 takes
// its rules from, in its order of precedence. A .markdownlint file wins over a
// .markdownlint-cli2 file, whose rules are under its config key, even when the
// cli2 file has one. The first file there gives the rules.
var ConfigFiles = []string{
	".markdownlint.jsonc", ".markdownlint.json", ".markdownlint.yaml", ".markdownlint.yml",
	".markdownlint.cjs", ".markdownlint.mjs",
	".markdownlint-cli2.jsonc", ".markdownlint-cli2.yaml",
}

// Config is a project's markdownlint configuration as flai applies it: which
// of the rules flai implements are on, and their options.
type Config struct {
	// Path is the file at the project root its rules were read from, relative
	// to the root. Files it extends are not named.
	Path    string
	enabled map[string]bool
	options map[string]map[string]any
	hash    string
}

// RulesVersion is the version of what flai's rules find. Bump it in the
// same change as any change to what a rule reports, its findings, lines, or
// words, so that findings kept under .flai-cache by an older flai are linted
// again rather than reused (S-0600).
const RulesVersion = 2

// Hash identifies the configuration and the rules it is applied with: the
// bytes and form of each file the configuration came from, the rules flai
// implements, RulesVersion, and the kept findings' format. Findings kept under
// one hash are reused only under the same hash. A nil configuration has none.
func (c *Config) Hash() string {
	if c == nil {
		return ""
	}
	return c.hash
}

// configHash is the hash of a configuration read from data alone.
func configHash(data []byte, cli2, json bool) string {
	h := sha256.New()
	fmt.Fprintf(h, "mdlint rules %d kept %d cli2 %t json %t\n", RulesVersion, keptVersion, cli2, json)
	for _, id := range Rules() {
		fmt.Fprintf(h, "%s\n", id)
	}
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

// Load reads the project's markdownlint configuration from root, following
// extends from file to file as markdownlint does. A project without one gets
// nil and no error: flai lints nothing there. So does one whose rules are in a
// script, which flai cannot run. An extends that leads to a file that cannot be
// read or parsed, or back to one already read, is an error naming both files.
func Load(root string) (*Config, error) {
	for _, name := range ConfigFiles {
		path := filepath.Join(root, name)
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if ext := filepath.Ext(name); ext == ".cjs" || ext == ".mjs" {
			return nil, nil
		}
		cli2, json := strings.HasPrefix(name, ".markdownlint-cli2"), isJSON(name)
		keys, err := decode(data, cli2, json)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		x := extender{root: root, read: map[string]bool{realPath(path): true}, hash: configHash(data, cli2, json)}
		merged, err := x.follow(path, keys)
		if err != nil {
			return nil, err
		}
		if cli2 {
			// markdownlint-cli2 writes the extended rules into the config
			// key's own object, whose keys so keep their places before them.
			merged = overlay(keys, merged)
		}
		c := build(merged, x.hash)
		c.Path = name
		return c, nil
	}
	return nil, nil
}

// extender follows extends from the file at a project's root.
type extender struct {
	root string
	read map[string]bool // the files read so far, by their real paths
	hash string          // of every file read so far
}

// follow returns the keys of file laid over those of the file it extends, and
// so on down the chain; keys alone when it extends none.
func (x *extender) follow(file string, keys yaml.MapSlice) (yaml.MapSlice, error) {
	ref, err := extendsOf(keys)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", x.name(file), err)
	}
	if ref == "" {
		return keys, nil
	}
	path := expandHome(ref)
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(file), path)
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("%s extends %q, and there is no file %s: flai reads extends as the path of a file, never as the name of a package", x.name(file), ref, x.name(path))
	}
	if err != nil {
		return nil, fmt.Errorf("%s extends %s, which cannot be read: %w", x.name(file), x.name(path), err)
	}
	at := realPath(path)
	if x.read[at] {
		return nil, fmt.Errorf("%s extends %s, which was read already: the extends of these files go round in a cycle", x.name(file), x.name(path))
	}
	x.read[at] = true
	json := holdsJSON(data)
	base, err := decode(data, false, json)
	if err != nil {
		return nil, fmt.Errorf("%s extends %s, which cannot be parsed: %w", x.name(file), x.name(path), err)
	}
	sum := sha256.Sum256([]byte(x.hash + "\n" + configHash(data, false, json)))
	x.hash = hex.EncodeToString(sum[:])
	if base, err = x.follow(path, base); err != nil {
		return nil, err
	}
	return overlay(base, keys), nil
}

// name is path relative to the project root, or path itself outside it.
func (x *extender) name(path string) string {
	if r, err := filepath.Rel(x.root, path); err == nil && filepath.IsLocal(r) {
		return filepath.ToSlash(r)
	}
	return path
}

// extendsOf returns what the keys' extends names, empty when they have none or
// give it no value.
func extendsOf(keys yaml.MapSlice) (string, error) {
	for _, it := range keys {
		if k, _ := it.Key.(string); k != "extends" {
			continue
		}
		switch v := it.Value.(type) {
		case string:
			return v, nil
		case nil:
			return "", nil
		default:
			if v == false {
				return "", nil
			}
			return "", fmt.Errorf("extends is %v, not the path of a file", v)
		}
	}
	return "", nil
}

// overlay returns base with each key of over laid on it, its value replaced
// whole. A key both have keeps its place in base, and one only over has comes
// after them, since markdownlint applies keys in order.
func overlay(base, over yaml.MapSlice) yaml.MapSlice {
	out := append(yaml.MapSlice(nil), base...)
	at := map[string]int{}
	for i, it := range out {
		if k, ok := it.Key.(string); ok {
			at[k] = i
		}
	}
	for _, it := range over {
		k, ok := it.Key.(string)
		if !ok {
			continue // names no rule
		}
		if i, ok := at[k]; ok {
			out[i].Value = it.Value
			continue
		}
		out = append(out, it)
	}
	return out
}

// expandHome turns a leading ~ into the user's home folder, as markdownlint
// does.
func expandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return home + path[1:]
}

// realPath is path with its symbolic links resolved, which tells a file read
// twice by two paths; path itself when they cannot be.
func realPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return path
}

// isJSON reports whether the file named is JSON or JSONC.
func isJSON(name string) bool {
	ext := filepath.Ext(name)
	return ext == ".json" || ext == ".jsonc"
}

// holdsJSON reports whether an extended file's bytes are JSON or JSONC: an
// object once its comments are out. markdownlint tries JSONC first whatever the
// file's name, such as .markdownlintrc, and taking comments out of YAML would
// cut a # comment that holds /* or a URL.
func holdsJSON(data []byte) bool {
	return bytes.HasPrefix(bytes.TrimSpace(stripComments(data)), []byte("{"))
}

// Parse reads markdownlint configuration in YAML, JSON, or JSONC. Keys are
// applied in order, as markdownlint applies them: default first, then each
// rule, alias, or tag. cli2 says the rules are under the config key; json
// that the file is JSON or JSONC, whose comments are taken out first. It has
// the file's bytes and not its path, so it passes over extends, which Load
// follows.
func Parse(data []byte, cli2, json bool) (*Config, error) {
	keys, err := decode(data, cli2, json)
	if err != nil {
		return nil, err
	}
	return build(keys, configHash(data, cli2, json)), nil
}

// decode reads a configuration file's rules, in order: its keys, or with cli2
// those under its config key, none when it has no such key.
func decode(data []byte, cli2, json bool) (yaml.MapSlice, error) {
	if json {
		data = stripComments(data)
	}
	var top yaml.MapSlice
	if err := yaml.UnmarshalWithOptions(data, &top, yaml.UseOrderedMap()); err != nil {
		return nil, err
	}
	if !cli2 {
		return top, nil
	}
	var rules yaml.MapSlice
	for _, it := range top {
		if k, _ := it.Key.(string); k == "config" {
			rules, _ = it.Value.(yaml.MapSlice)
		}
	}
	return rules, nil
}

// build applies a configuration's keys to the rules flai implements.
func build(top yaml.MapSlice, hash string) *Config {
	c := &Config{enabled: map[string]bool{}, options: map[string]map[string]any{}, hash: hash}
	def := true
	for _, it := range top {
		if k, _ := it.Key.(string); strings.EqualFold(k, "default") {
			if b, ok := it.Value.(bool); ok {
				def = b
			}
		}
	}
	for _, r := range rules {
		c.enabled[r.id] = def
	}
	for _, it := range top {
		key, _ := it.Key.(string)
		if strings.EqualFold(key, "default") || strings.EqualFold(key, "extends") || strings.HasPrefix(key, "$") {
			continue
		}
		on, opts := true, map[string]any(nil)
		switch v := it.Value.(type) {
		case bool:
			on = v
		case yaml.MapSlice:
			opts = map[string]any{}
			for _, o := range v {
				if k, ok := o.Key.(string); ok {
					opts[k] = o.Value
				}
			}
		case nil:
			on = false
		}
		for _, id := range resolve(key) {
			// A later key replaces an earlier one's options too, with the
			// defaults when it gives none.
			c.enabled[id], c.options[id] = on, opts
		}
	}
	return c
}

// Enabled reports whether a rule, by ID, is on.
func (c *Config) Enabled(id string) bool { return c != nil && c.enabled[id] }

func (c *Config) intOpt(id, name string, def int) int {
	switch v := c.options[id][name].(type) {
	case uint64:
		return int(v)
	case int64:
		return int(v)
	case int:
		return v
	case float64:
		return int(v)
	}
	return def
}

func (c *Config) boolOpt(id, name string, def bool) bool {
	if v, ok := c.options[id][name].(bool); ok {
		return v
	}
	return def
}

// strOpt returns the option, present reporting whether the file set it at
// all: an empty string is not the same as no value for front_matter_title.
func (c *Config) strOpt(id, name, def string) (string, bool) {
	v, ok := c.options[id][name]
	if !ok || v == nil {
		return def, false
	}
	return fmt.Sprint(v), true
}

func (c *Config) listOpt(id, name string) []string {
	l, _ := c.options[id][name].([]any)
	var out []string
	for _, v := range l {
		out = append(out, fmt.Sprint(v))
	}
	return out
}

// resolve turns a configuration key, a rule ID, alias, or tag, into the IDs
// of the rules flai implements that it names.
func resolve(key string) []string {
	k := strings.ToLower(key)
	var out []string
	for _, r := range rules {
		if strings.ToLower(r.id) == k || contains(r.aliases, k) || contains(r.tags, k) {
			out = append(out, r.id)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// stripComments removes JSONC comments outside strings so the YAML parser,
// which reads JSON, reads the file.
func stripComments(data []byte) []byte {
	s := string(data)
	if !strings.Contains(s, "//") && !strings.Contains(s, "/*") {
		return data
	}
	var b strings.Builder
	inStr, esc := false, false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case inStr:
			b.WriteByte(ch)
			switch {
			case esc:
				esc = false
			case ch == '\\':
				esc = true
			case ch == '"':
				inStr = false
			}
		case ch == '"':
			inStr = true
			b.WriteByte(ch)
		case ch == '/' && i+1 < len(s) && s[i+1] == '/':
			for i < len(s) && s[i] != '\n' {
				i++
			}
			if i < len(s) {
				b.WriteByte('\n')
			}
		case ch == '/' && i+1 < len(s) && s[i+1] == '*':
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				return []byte(b.String())
			}
			b.WriteString(strings.Repeat("\n", strings.Count(s[i:i+2+end+2], "\n")))
			i += 2 + end + 1
		default:
			b.WriteByte(ch)
		}
	}
	return []byte(b.String())
}
