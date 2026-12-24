package hostapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// The host's settings, changed from the dashboard (S-0105). Until then every
// one of them was the operator's to change in a shell on the host (ADR-0029);
// now each is a flai command a method builds, as the dashboard's other writes
// are, gated by the settings host action, which only a shell turns on and
// off. What the host's configuration keeps for every project (the agent's
// command and harnesses, kept per project since ADR-0261 over a host-wide
// fallback, each with the provider it carries since ADR-0369, the checks,
// kept per project since ADR-0341, the
// import folders, the dashboard token and accepted hosts) needs it on for
// every project; what belongs to one project (its host actions, its default
// agent, its shared paths, its MCP token) needs it on for that project.

var (
	agentName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	// itemLike is an entry flai shared check reads as a work item's ID, not
	// a path.
	itemLike     = regexp.MustCompile(`^[EeSsTt]-\d+$`)
	settingsDone = func(what string) func(any, *channel.Error) (string, string) {
		return func(_ any, err *channel.Error) (string, string) {
			if err != nil {
				return "failed", err.Message
			}
			return "done", what
		}
	}
)

// projectScope is the flag that makes flai serve agent set, clear, or
// harness write every project's settings, the host-wide fallback, when
// everywhere is true; none otherwise, so that the command, run in the
// project's directory, writes the project's own (ADR-0261).
func projectScope(everywhere bool) []string {
	if everywhere {
		return []string{"--all-projects"}
	}
	return nil
}

// checksProject is the flag that makes flai serve checks act on the entry of
// the project the request arrives through (ADR-0341 §1), by its main
// checkout; none when the project is not named, as when a write's journal
// line is read from its params alone.
func checksProject(p channel.Project) []string {
	if p.Root == "" {
		return nil
	}
	return []string{"--project=" + p.Root}
}

// EnableEverywhere is what the operator runs for a host-wide setting.
func EnableEverywhere(action string) string { return EnableCommand(action) + " --all-projects" }

// argList checks a command given as a list: a program, then its arguments,
// each one line with no NUL. It is run as it stands, never through a shell.
func argList(what string, list []string, needProgram bool) *channel.Error {
	if needProgram && (len(list) == 0 || strings.TrimSpace(list[0]) == "") {
		return bad("%s needs a program", what)
	}
	for _, a := range list {
		if strings.ContainsAny(a, "\x00\n\r") {
			return bad("%s: an argument holds a line break or NUL", what)
		}
	}
	return nil
}

// servedProject is what settings.serve and settings.unserve are asked about:
// the project's folder, and its key when it has one, for the journal.
type servedProject struct {
	Root string `json:"root"`
	Key  string `json:"key"`
}

// served is settings.serve (flai serve project add) or settings.unserve
// (flai serve project remove), about the project in the folder given.
func served(what, verb string) spec {
	build := func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
		in, e := decode[servedProject](raw)
		if e != nil {
			return nil, "", e
		}
		if !filepath.IsAbs(in.Root) || filepath.Clean(in.Root) != in.Root || strings.ContainsAny(in.Root, "\x00\n\r") {
			return nil, "", bad("%q is not an absolute, clean path", in.Root)
		}
		if in.Key != "" && !config.CheckName.MatchString(in.Key) {
			return nil, "", bad("%q is not a project key", in.Key)
		}
		return []string{"serve", "project", verb, "--", in.Root}, "", nil
	}
	return spec{action: ActionSettings, describe: settingsDone(what), say: sayArgs(build), build: build,
		about: func(raw json.RawMessage) (string, string) {
			in, _ := decode[servedProject](raw)
			return in.Key, in.Root
		}}
}

// sharedEdit is settings.shared's command line: flai shared add or remove
// with the one pattern given.
func sharedEdit(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[struct {
		Action  string `json:"action"`
		Pattern string `json:"pattern"`
	}](raw)
	if e != nil {
		return nil, "", e
	}
	if in.Action != "add" && in.Action != "remove" {
		return nil, "", bad("action is add or remove, not %q", in.Action)
	}
	pattern := strings.TrimSpace(in.Pattern)
	if pattern == "" {
		return nil, "", bad("give the pattern to %s, a path relative to the repository root, such as design/adrs", in.Action)
	}
	if e := argList("the pattern", []string{pattern}, false); e != nil {
		return nil, "", e
	}
	return []string{"shared", in.Action, "--autocommit", "--trailer=" + Trailer, "--", pattern}, "", nil
}

// sharedCheck is settings.shared_check's command line: flai shared check
// with each path given, then the story.
func sharedCheck(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[struct {
		Paths []string `json:"paths"`
		Story string   `json:"story"`
	}](raw)
	if e != nil {
		return nil, "", e
	}
	if len(in.Paths) == 0 && in.Story == "" {
		return nil, "", bad("give paths, the paths or touches entries to check, story, a story's ID whose claim to check, or both")
	}
	args := []string{"shared", "check", "--"}
	for _, p := range in.Paths {
		p = strings.TrimSpace(p)
		switch {
		case p == "":
			return nil, "", bad("an empty entry in paths names no path; give a path or a touches entry, such as docs/users/flai.md")
		case strings.ContainsAny(p, "\x00\n\r"):
			return nil, "", bad("%q in paths holds a line break or NUL", p)
		case itemLike.MatchString(p):
			return nil, "", bad("%q in paths is a work item's ID, not a path; give a story's ID as story", p)
		}
		args = append(args, p)
	}
	if in.Story != "" {
		if e := needStory(in.Story); e != nil {
			return nil, "", e
		}
		args = append(args, in.Story)
	}
	return args, "", nil
}

// harnessTest is settings.harness_test's command line: flai serve agent
// harness test with the harness's name, which config.CheckHarnessName takes
// only without a leading "-", so it cannot read as a flag. Params are
// {"name": ...} alone: any other field is refused, so that a dashboard that
// means more than a probe is told so rather than answered as if it had.
func harnessTest(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	var in struct {
		Name string `json:"name"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) || dec.Decode(&in) != nil {
		return nil, "", bad(`give name alone, the harness of the project to test, such as {"name":"claude-code"}`)
	}
	if in.Name == "" {
		return nil, "", bad(`give name, the harness of the project to test, such as {"name":"claude-code"}`)
	}
	if err := config.CheckHarnessName(in.Name); err != nil {
		return nil, "", bad("%q is not a harness to test: %s", in.Name, err)
	}
	return []string{"serve", "agent", "harness", "test", in.Name}, "", nil
}

// harnessProvider is the provider fields settings.harness is given (ADR-0369
// § 1): each one absent leaves it, and an empty string or, for models, an
// empty object clears it.
type harnessProvider struct {
	API         *string            `json:"api"`
	BaseURL     *string            `json:"base_url"`
	KeyEnv      *string            `json:"key_env"`
	SpendKeyEnv *string            `json:"spend_key_env"`
	Models      *map[string]string `json:"models"`
}

// given reports whether any field is.
func (p harnessProvider) given() bool {
	return p.API != nil || p.BaseURL != nil || p.KeyEnv != nil || p.SpendKeyEnv != nil || p.Models != nil
}

// flags are flai serve agent harness's provider flags for p, --api,
// --base-url, --key-env, --spend-key-env, and a --model for each alias in
// order, or --model= alone to clear them, for the harness name. Each value
// set is checked for its shape first, since it becomes an argument; whether
// the provider is whole is flai's to say.
func (p harnessProvider) flags(name string) ([]string, *channel.Error) {
	value := func(v *string) string {
		if v == nil {
			return ""
		}
		return *v
	}
	var models map[string]string
	if p.Models != nil {
		models = *p.Models
	}
	shape := manifest.Provider{API: value(p.API), BaseURL: value(p.BaseURL), KeyEnv: value(p.KeyEnv), SpendKeyEnv: value(p.SpendKeyEnv), Models: models}
	if problems := shape.Problems("agent.harnesses." + name); len(problems) > 0 {
		return nil, bad("%s", strings.Join(problems, "; "))
	}
	var args []string
	for _, f := range []struct {
		flag string
		v    *string
	}{{"--api", p.API}, {"--base-url", p.BaseURL}, {"--key-env", p.KeyEnv}, {"--spend-key-env", p.SpendKeyEnv}} {
		if f.v != nil {
			args = append(args, f.flag+"="+*f.v)
		}
	}
	if p.Models == nil {
		return args, nil
	}
	if len(models) == 0 {
		return append(args, "--model="), nil
	}
	aliases := make([]string, 0, len(models))
	for alias := range models {
		aliases = append(aliases, alias)
	}
	sort.Strings(aliases)
	for _, alias := range aliases {
		args = append(args, "--model="+alias+"="+models[alias])
	}
	return args, nil
}

// manifestChange is what settings.manifest is asked: the strategic agents'
// settings to write, each key's value as JSON, and the keys to remove so
// that their defaults apply (S-0229).
type manifestChange struct {
	Set   map[string]json.RawMessage `json:"set"`
	Unset []string                   `json:"unset"`
}

// manifestEdit is settings.manifest's command line: flai manifest set with
// --unset for each key to remove and key=value for each to write, committed
// with the dashboard's trailer. Each key must be one flai manifest set writes
// and each value a boolean, a number, or a line of text, or for an agent an
// agent object; whether the value suits its key is flai's to say. A refusal
// here names each field and why in Data, as flai's own refusal does.
func manifestEdit(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[manifestChange](raw)
	if e != nil {
		return nil, "", e
	}
	if len(in.Set) == 0 && len(in.Unset) == 0 {
		return nil, "", bad("nothing to change: give set, the keys to write with their values, unset, the keys to remove, or both")
	}
	var problems []manifest.Problem
	refuse := func(key, reason string) { problems = append(problems, manifest.Problem{Field: key, Reason: reason}) }
	inCatalog := func(key string) (manifest.Setting, bool) {
		s, ok := manifest.SettingFor(key)
		if !ok {
			refuse(key, "is not a setting the dashboard writes; give one of the keys settings.get lists under strategic")
		}
		return s, ok
	}
	args := []string{"manifest", "set", "--autocommit", "--trailer=" + Trailer}
	for _, key := range in.Unset {
		if _, ok := inCatalog(key); ok {
			args = append(args, "--unset="+key)
		}
	}
	keys := make([]string, 0, len(in.Set))
	for k := range in.Set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var assignments []string
	for _, key := range keys {
		s, ok := inCatalog(key)
		if !ok {
			continue
		}
		v, reason := settingArg(s, in.Set[key])
		if reason != "" {
			refuse(key, reason)
			continue
		}
		assignments = append(assignments, key+"="+v)
	}
	if len(problems) > 0 {
		return nil, "", &channel.Error{Code: channel.CodeInvalidParams,
			Message: (&manifest.RefusedError{Problems: problems}).Error(),
			Data:    map[string]any{"refused": problems}}
	}
	if len(assignments) > 0 {
		args = append(append(args, "--"), assignments...)
	}
	return args, "", nil
}

// RoleSettings are one defined role's settings, for its panel on its role
// page (S-0420): the role's name, its file's title, path, description, and
// host action, and each key flai manifest set writes for it, which
// settings.manifest writes while the settings host action is on.
type RoleSettings struct {
	Name        string        `json:"name"`
	Title       string        `json:"title"`
	Path        string        `json:"path"`
	Description string        `json:"description"`
	Action      string        `json:"action"`
	Settings    []RoleSetting `json:"settings"`
}

// RoleSetting is a setting of a role's with its value in the manifest, and,
// for a permission, allows: the calls the role's file lists under it, each
// tool and command as the file names it, one under a condition as
// "<call> when <condition>".
type RoleSetting struct {
	manifest.SettingValue
	Allows []string `json:"allows,omitempty"`
}

// DefinedRoleSettings are the settings of each role the project at root runs
// that is not built-in, by name (S-0420): roles.<name>.agent, the setting
// each of its file's schedule triggers names, and
// roles.<name>.permissions.<p> for each permission its file declares, with
// their values in m. The built-in roles' settings are their own blocks',
// which the manifest's SettingValues lists.
func DefinedRoleSettings(root string, m manifest.Manifest) []RoleSettings {
	out := []RoleSettings{}
	for _, f := range ProjectRoles(root) {
		if manifest.BuiltinRole(f.Name) {
			continue
		}
		var schedules, perms []string
		for _, t := range f.Trigger {
			if t.Kind == roles.TriggerSchedule {
				schedules = append(schedules, t.Schedule)
			}
		}
		allows := map[string][]string{}
		for _, p := range f.Permissions {
			perm, owner, ok := roles.ParseSetting(p.Setting)
			if !ok || owner != f.Name {
				continue // not the role's own switch, as flai check reports
			}
			if _, seen := allows[perm]; !seen {
				perms = append(perms, perm)
			}
			for _, c := range slices.Concat(p.Tools, p.Commands) {
				call := c.Call
				if c.When != "" {
					call += " when " + c.WhenText()
				}
				allows[perm] = append(allows[perm], call)
			}
		}
		settings := []RoleSetting{}
		for _, v := range m.RoleSettingValues(f.Name, schedules, perms) {
			s := RoleSetting{SettingValue: v}
			if perm, owner, ok := roles.ParseSetting(v.Key); ok && owner == f.Name {
				s.Allows = allows[perm]
			}
			settings = append(settings, s)
		}
		out = append(out, RoleSettings{Name: f.Name, Title: f.Title, Path: f.Path, Description: f.Definition.Description,
			Action: f.Action, Settings: settings})
	}
	return out
}

// subprojectChange is what settings.subproject is asked (S-0491): the edit of
// the manifest's projects, op, the sub-project it is of, name, and for add
// and set its path, kind, tags, and for set its new_name. tags absent keeps
// a set entry's tags and an empty list removes them.
type subprojectChange struct {
	Op      string    `json:"op"`
	Name    string    `json:"name"`
	NewName string    `json:"new_name"`
	Path    string    `json:"path"`
	Kind    string    `json:"kind"`
	Tags    *[]string `json:"tags"`
}

// subprojectEdit is settings.subproject's command line: flai subproject add,
// set, or remove with a flag for each field given and the name last,
// committed with the dashboard's trailer, so that flai creates a missing
// folder and commits it with system-flow.yaml. Each value is checked for its
// shape, since it becomes an argument; whether the manifest takes it is
// flai's to say. A refusal here names each field and why in Data, as flai's
// own refusal does.
func subprojectEdit(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[subprojectChange](raw)
	if e != nil {
		return nil, "", e
	}
	var problems []manifest.Problem
	refuse := func(key, reason string) { problems = append(problems, manifest.Problem{Field: key, Reason: reason}) }
	line := func(key, v string) string {
		v = strings.TrimSpace(v)
		if strings.ContainsAny(v, "\x00\n\r") {
			refuse(key, "holds a line break or NUL; give one line")
		}
		return v
	}
	name, newName, path, kind := line("name", in.Name), line("new_name", in.NewName), line("path", in.Path), line("kind", in.Kind)
	if name == "" {
		refuse("name", "is missing; give the sub-project's name, such as web")
	}
	var tags []string
	if in.Tags != nil {
		for _, t := range *in.Tags {
			if t = strings.TrimSpace(t); !listValue.MatchString(t) {
				refuse("tags", fmt.Sprintf("%q is not a tag: each is a single word without commas, such as ui", t))
			}
			tags = append(tags, t)
		}
	}
	switch in.Op {
	case "add":
		if kind == "" {
			refuse("kind", "is missing; give what the sub-project is, such as go, node, python, rust, sveltekit, svelte, or template")
		}
		if newName != "" {
			refuse("new_name", "renames a sub-project with op set; add takes name")
		}
	case "set":
		if newName == "" && path == "" && kind == "" && in.Tags == nil {
			refuse("op", "set changes nothing without new_name, path, kind, or tags")
		}
	case "remove":
		for key, given := range map[string]bool{"new_name": newName != "", "path": path != "", "kind": kind != "", "tags": in.Tags != nil} {
			if given {
				refuse(key, "is not taken by remove, which removes the entry whole")
			}
		}
	default:
		refuse("op", fmt.Sprintf("is add, set, or remove, not %q", in.Op))
	}
	if len(problems) > 0 {
		sort.SliceStable(problems, func(i, j int) bool { return problems[i].Field < problems[j].Field })
		return nil, "", &channel.Error{Code: channel.CodeInvalidParams,
			Message: (&manifest.RefusedError{Problems: problems}).Error(),
			Data:    map[string]any{"refused": problems}}
	}
	args := []string{"subproject", in.Op}
	if newName != "" {
		args = append(args, "--name="+newName)
	}
	if path != "" {
		args = append(args, "--path="+path)
	}
	if kind != "" {
		args = append(args, "--kind="+kind)
	}
	if in.Tags != nil {
		args = append(args, "--tags="+strings.Join(tags, ","))
	}
	return append(args, "--autocommit", "--trailer="+Trailer, "--", name), "", nil
}

// settingArg is a setting's value as flai manifest set reads it from its
// command line: true or false, a number written out in digits, a line of
// text as it stands, an agent as compact JSON, or a command as a JSON
// argument list; or why the value is not one of these.
func settingArg(s manifest.Setting, raw json.RawMessage) (string, string) {
	if s.Kind == manifest.KindAgent {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		var a manifest.Agent
		if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) || dec.Decode(&a) != nil {
			return "", `is an agent, an object such as {"harness":"claude-code","model":"claude-sonnet-5"} with harness, model, config, and roles only; {} unsets it`
		}
		if err := a.Validate(); err != nil {
			return "", err.Error()
		}
		out, err := json.Marshal(a)
		if err != nil {
			return "", err.Error()
		}
		return string(out), ""
	}
	if s.Kind == manifest.KindCommand {
		var args []string
		if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) || json.Unmarshal(raw, &args) != nil {
			return "", `is a command, an argument list such as ["scripts/kluster-deploy.sh","--wait"], the program first; [] unsets it`
		}
		if args == nil {
			args = []string{}
		}
		out, err := json.Marshal(args)
		if err != nil {
			return "", err.Error()
		}
		return string(out), ""
	}
	if s.Kind == manifest.KindComponents {
		var list []manifest.KlusterComponent
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) || dec.Decode(&list) != nil {
			return "", `is a list of components, such as [{"name":"api","build":["scripts/build.sh","api"]}], each with a name and its build command; [] unsets it`
		}
		if list == nil {
			list = []manifest.KlusterComponent{}
		}
		out, err := json.Marshal(list)
		if err != nil {
			return "", err.Error()
		}
		return string(out), ""
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return "", "is not a value"
	}
	switch v := v.(type) {
	case bool:
		return strconv.FormatBool(v), ""
	case json.Number:
		f, err := v.Float64()
		if err != nil {
			return "", fmt.Sprintf("%s is not a number flai can write", v)
		}
		return strconv.FormatFloat(f, 'f', -1, 64), ""
	case string:
		if strings.ContainsAny(v, "\x00\n\r") {
			return "", "holds a line break or NUL; give one line"
		}
		return v, ""
	case nil:
		return "", "is null; give a value, or name the key in unset so that its default applies"
	}
	return "", fmt.Sprintf("is a %s setting, given as a boolean, a number, or text, not a list or an object", s.Kind)
}

// harnessLifecycle is the flags settings.harness's add with typ, clone,
// enabled, and remove give flai serve agent harness, --add --type=<typ>,
// --clone=<name>, --enable or --disable, and --remove (ADR-0367), and the
// param that gave them; none for none. It refuses more than one, a type
// without add, add without a type or with one no adapter has, and a clone
// name config.CheckHarnessName refuses.
func harnessLifecycle(add bool, typ string, clone *string, enabled *bool, remove bool) ([]string, string, *channel.Error) {
	var given []string
	var flags []string
	if add {
		given = append(given, "add")
		types := config.HarnessTypes()
		if typ == "" {
			return nil, "", bad("add needs type, the adapter the harness runs: one of %s", strings.Join(types, ", "))
		}
		if !slices.Contains(types, typ) {
			return nil, "", bad("type %q is no adapter's: give one of %s", typ, strings.Join(types, ", "))
		}
		flags = append(flags, "--add", "--type="+typ)
	} else if typ != "" {
		return nil, "", bad("type is the type of the harness add adds, and a harness's type does not change once added: give add with it, or leave it out")
	}
	if clone != nil {
		given = append(given, "clone")
		if err := config.CheckHarnessName(*clone); err != nil {
			return nil, "", bad("clone: %s", err)
		}
		flags = append(flags, "--clone="+*clone)
	}
	if enabled != nil {
		given = append(given, "enabled")
		if *enabled {
			flags = append(flags, "--enable")
		} else {
			flags = append(flags, "--disable")
		}
	}
	if remove {
		given = append(given, "remove")
		flags = append(flags, "--remove")
	}
	if len(given) > 1 {
		return nil, "", bad("%s exclude each other: give one at a time", strings.Join(given, " and "))
	}
	if len(given) == 0 {
		return nil, "", nil
	}
	return flags, given[0], nil
}

// asRule is sp with flai's exit 1, its refusal of what it was asked,
// answered as a rule with flai's reason.
func asRule(sp spec) spec {
	sp.exits = map[int]int{1: Rule}
	return sp
}

func settingsSpecs() map[string]spec {
	project := func(what string, b func(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error)) spec {
		return spec{action: ActionSettings, describe: settingsDone(what), say: sayArgs(b), build: b}
	}
	hostwide := func(what string, b func(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error)) spec {
		return spec{action: ActionSettings, hostwide: true, describe: settingsDone(what), say: sayArgs(b), build: b}
	}
	return map[string]spec{
		// settings.action: another host action on or off for this project,
		// one the roles the project defines name among them (S-0417). Its
		// journal line is the command it ran, read from what was asked, since
		// whether the action is one is the project's to say.
		"settings.action": {action: ActionSettings, describe: settingsDone("a host action turned on or off"), say: sayToggle, build: toggleAction},

		// settings.default_agent: the project's default agent, replaced whole,
		// or removed with null; committed as the dashboard's writes are.
		"settings.default_agent": project("the project's default agent changed", func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				Agent *manifest.Agent `json:"agent"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if in.Agent.IsZero() {
				return []string{"agent", "clear", "--autocommit", "--trailer=" + Trailer}, "", nil
			}
			if err := in.Agent.Validate(); err != nil {
				return nil, "", bad("%s", err)
			}
			if err := manifest.RetiredProvider("agent.provider", in.Agent.Harness, in.Agent.Provider); err != nil {
				return nil, "", bad("%s", err)
			}
			args := []string{"agent", "set", "--replace", "--autocommit", "--trailer=" + Trailer}
			if in.Agent.Harness != "" {
				args = append(args, "--harness="+in.Agent.Harness)
			}
			if in.Agent.Model != "" {
				args = append(args, "--model="+in.Agent.Model)
			}
			for _, k := range in.Agent.ConfigKeys() {
				if strings.TrimSpace(in.Agent.Config[k]) == "" {
					return nil, "", bad("agent config %s has no value", k)
				}
				args = append(args, "--config="+k+"="+in.Agent.Config[k])
			}
			roles, e := roleArgs(in.Agent)
			return append(args, roles...), "", e
		}),

		// settings.shared: one pattern added to or removed from the project's
		// shared paths, claims.shared in its manifest (S-0295, ADR-0096), by
		// flai shared add or remove with --autocommit, which commits
		// system-flow.yaml on its own. flai exits 1 refusing a pattern that is not valid, one to add that is
		// listed already, or one to remove that is not, and with a manifest it
		// cannot read or write: each is answered as a rule, with its reason.
		"settings.shared": {action: ActionSettings, exits: map[int]int{1: Rule}, describe: settingsDone("the project's shared paths changed"),
			say: sayArgs(sharedEdit), build: sharedEdit},

		// settings.shared_check: whether paths or touches entries, and the
		// entries of a story's claim, lie inside the shared paths, as flai
		// shared check --json answers. It changes nothing, so like
		// settings.get it needs no host action.
		"settings.shared_check": {reads: true, build: sharedCheck},

		// settings.harness_test: whether a harness of the project would run
		// on this host, as flai serve agent harness test --json answers it
		// (S-0946): {harness, type, passed, checks}. It changes nothing, so
		// like settings.get it needs no host action, and it spends no model
		// call: the probe asks programs for their version and help and
		// docker for images, never a model. flai exits 1 when a check
		// failed, with the same object on standard output, which is
		// answered as the result; an exit 1 with no object is its refusal,
		// such as a harness the project does not list, answered as a rule
		// with flai's reason.
		"settings.harness_test": {reads: true, answers: []int{1}, exits: map[int]int{1: Rule}, build: harnessTest},

		// settings.manifest: the strategic agents' settings in the project's
		// system-flow.yaml (S-0229), and the defined roles' agents,
		// schedules, and permissions (S-0420), written by flai manifest set with
		// --autocommit, which checks the manifest as it would be as flai check
		// does. flai exits 1 refusing a value, with {"refused": [{field,
		// reason}]} on standard output: it is answered as Refused, with that
		// in Data, so that the panel can say what is wrong beside each field.
		"settings.manifest": {action: ActionSettings, exits: map[int]int{1: Refused}, describe: settingsDone("the project's strategic agents' settings changed"),
			say: sayArgs(manifestEdit), build: manifestEdit},

		// settings.subproject: a sub-project added to, changed in, or removed
		// from projects in the project's system-flow.yaml (S-0491), by flai
		// subproject add, set, or remove with --autocommit, which creates a
		// missing folder with its README.md and commits it with the manifest.
		// flai exits 1 refusing the edit, with {"refused": [{field, reason}]}
		// on standard output for a field the manifest check refuses, and with
		// its reason alone for a name it has already or does not have: either
		// is answered as Refused, so that the panel can say what is wrong.
		"settings.subproject": {action: ActionSettings, exits: map[int]int{1: Refused}, describe: settingsDone("the project's sub-projects changed"),
			say: sayArgs(subprojectEdit), build: subprojectEdit},

		// settings.agent: the agent's name and command, the project's own
		// (ADR-0261), run in the project's directory, or with everywhere true
		// every project's, the host-wide fallback a project that sets none
		// reads. command null removes the command (and with it the name, as
		// flai serve agent clear does). attended_minutes is retired (S-0116,
		// ADR-0043): a dashboard that still sends it is not refused, and it
		// changes nothing. Built as host-wide here, its gate is set in specs()
		// (writes_spec.go) to the settings action on for this project, and on for
		// every project only for a write with everywhere true (ADR-0261); so
		// is settings.harness's.
		"settings.agent": hostwide("the agent's name or command changed", func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			var in struct {
				Name       string          `json:"name"`
				Attended   int             `json:"attended_minutes"`
				Command    json.RawMessage `json:"command"`
				Everywhere bool            `json:"everywhere"`
			}
			if e := params(raw, &in); e != nil {
				return nil, "", e
			}
			scope := projectScope(in.Everywhere)
			if string(in.Command) == "null" {
				return append([]string{"serve", "agent", "clear"}, scope...), "", nil
			}
			args := append([]string{"serve", "agent", "set"}, scope...)
			if in.Name != "" {
				if !agentName.MatchString(in.Name) {
					return nil, "", bad("%q is not an agent's name: lower-case letters, digits, and -", in.Name)
				}
				args = append(args, "--name="+in.Name)
			}
			if len(in.Command) > 0 {
				var cmd []string
				if err := json.Unmarshal(in.Command, &cmd); err != nil {
					return nil, "", bad("command is a list of strings, the program first")
				}
				if e := argList("the command", cmd, true); e != nil {
					return nil, "", e
				}
				args = append(append(args, "--"), cmd...)
			}
			if len(args) == 3+len(scope) {
				return nil, "", bad("nothing to set: give name or command")
			}
			return args, "", nil
		}),

		// settings.harness: a harness of the project's list (ADR-0367), named
		// as config.CheckHarnessName takes it, such as "Claude Code (fast)",
		// or by its adapter's type: what it is on this host, and the
		// arguments that say what its agent may do; args null leaves them, []
		// means none. guard ("none" or "") and deny_protected are what the
		// operator lifts on it (ADR-0131); absent leaves them. api, base_url,
		// key_env, spend_key_env, and models are the provider it carries
		// (ADR-0369), flai serve agent harness's --api, --base-url,
		// --key-env, --spend-key-env, and --model: absent leaves each, ""
		// clears it, and models replaces the aliases, {} clearing them. The
		// command takes only those and reset: its program and arguments are
		// settings.agent's. add with type adds the harness to the project,
		// with the settings above if given; clone copies it under a new name;
		// enabled true or false turns it on or off; remove deletes the
		// project's entry. Those four are flai serve agent harness's --add
		// --type, --clone, --enable or --disable, and --remove: one at a
		// time, never with reset or everywhere, since each is the project's
		// own, and only add takes settings. The entry is the project's own
		// (ADR-0261), or with everywhere true every project's, the host-wide
		// fallback, as settings.agent's scope is. flai exits 1 refusing a
		// value or a provider that is not whole, and refusing remove of a
		// harness any of the project's agents uses, a disabled one too,
		// naming each by its key, such as planning.agent, as settings.get's
		// used_by lists them (ADR-0372 § 5), with nothing written: either
		// is answered as a rule, with flai's reason.
		"settings.harness": asRule(hostwide("a harness added, cloned, turned on or off, or removed, or its program, arguments, guard, deny_protected, or provider changed", func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			var in struct {
				harnessProvider
				Name          string          `json:"name"`
				Program       string          `json:"program"`
				Args          json.RawMessage `json:"args"`
				Reset         bool            `json:"reset"`
				Guard         *string         `json:"guard"`
				DenyProtected *bool           `json:"deny_protected"`
				Everywhere    bool            `json:"everywhere"`
				Add           bool            `json:"add"`
				Type          string          `json:"type"`
				Clone         *string         `json:"clone"`
				Enabled       *bool           `json:"enabled"`
				Remove        bool            `json:"remove"`
			}
			if e := params(raw, &in); e != nil {
				return nil, "", e
			}
			if err := config.CheckHarnessName(in.Name); err != nil {
				return nil, "", bad("%q is not a harness to set: %s", in.Name, err)
			}
			hasArgs := len(in.Args) > 0 && string(in.Args) != "null"
			if (in.Name == "command" || (in.Add && in.Type == "command")) && (in.Program != "" || hasArgs) {
				return nil, "", bad("the command's program and arguments are set with settings.agent; a harness of type command takes only guard, deny_protected, the provider's fields, and reset")
			}
			life, which, e := harnessLifecycle(in.Add, in.Type, in.Clone, in.Enabled, in.Remove)
			if e != nil {
				return nil, "", e
			}
			if len(life) > 0 {
				settings := in.Program != "" || hasArgs || in.Guard != nil || in.DenyProtected != nil || in.given()
				switch {
				case in.Reset:
					return nil, "", bad("%s and reset exclude each other: give one at a time", which)
				case in.Everywhere:
					return nil, "", bad("%s is the project's own, so everywhere is refused with it (ADR-0367)", which)
				case settings && !in.Add:
					return nil, "", bad("%s takes no program, args, guard, deny_protected, or provider field: send it alone, then set them", which)
				}
			}
			args := append([]string{"serve", "agent", "harness", in.Name}, projectScope(in.Everywhere)...)
			args = append(args, life...)
			fixed := len(args)
			if in.Reset {
				if in.given() {
					return nil, "", bad("reset clears the provider with the rest: give it alone, or the fields to set without it")
				}
				return append(args, "--reset"), "", nil
			}
			if in.Program != "" {
				if e := argList("the program", []string{in.Program}, true); e != nil {
					return nil, "", e
				}
				args = append(args, "--program="+in.Program)
			}
			if in.Guard != nil {
				if *in.Guard != "" && *in.Guard != config.GuardNone {
					return nil, "", bad("guard %q is not taken: give %q to let the harness's story sub-agents run without flai guard, or \"\" for the default", *in.Guard, config.GuardNone)
				}
				args = append(args, "--guard="+*in.Guard)
			}
			if in.DenyProtected != nil {
				args = append(args, "--deny-protected="+strconv.FormatBool(*in.DenyProtected))
			}
			provider, e := in.flags(in.Name)
			if e != nil {
				return nil, "", e
			}
			args = append(args, provider...)
			if hasArgs {
				var list []string
				if err := json.Unmarshal(in.Args, &list); err != nil {
					return nil, "", bad("args is a list of strings")
				}
				if e := argList("the arguments", list, false); e != nil {
					return nil, "", e
				}
				args = append(append(args, "--"), list...)
			}
			if len(args) == fixed && len(life) == 0 {
				return nil, "", bad("nothing to set: give program, args, guard, deny_protected, api, base_url, key_env, spend_key_env, models, or reset, or add with type, clone, enabled, or remove")
			}
			return args, "", nil
		})),

		// settings.check: one of the project's own named check commands on
		// this host, or null to remove it (ADR-0341 §1). It changes the
		// entry of the project the request arrives through alone, but a check
		// is a program run on the host, so like settings.agent's command it
		// needs the settings action on for every project.
		"settings.check": hostwide("a check command changed", func(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			var in struct {
				Name    string          `json:"name"`
				Command json.RawMessage `json:"command"`
			}
			if e := params(raw, &in); e != nil {
				return nil, "", e
			}
			if !config.CheckName.MatchString(in.Name) {
				return nil, "", bad("%q is not a check's name", in.Name)
			}
			if len(in.Command) == 0 || string(in.Command) == "null" {
				return append(append([]string{"serve", "checks", "clear"}, checksProject(p)...), in.Name), "", nil
			}
			var cmd []string
			if err := json.Unmarshal(in.Command, &cmd); err != nil {
				return nil, "", bad("command is a list of strings, the program first")
			}
			if e := argList("the check", cmd, true); e != nil {
				return nil, "", e
			}
			args := append([]string{"serve", "checks", "set", "--name=" + in.Name}, checksProject(p)...)
			return append(append(args, "--"), cmd...), "", nil
		}),

		// settings.checks_timeout: the time one run of the project's checks
		// may take, its own on this host (ADR-0341 §2), under the settings
		// action on for every project, as settings.check is.
		"settings.checks_timeout": hostwide("the checks' time limit changed", func(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				Minutes int `json:"minutes"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if in.Minutes < 1 || in.Minutes > 1440 {
				return nil, "", bad("the time limit is 1 to 1440 minutes")
			}
			return append(append([]string{"serve", "checks", "timeout"}, checksProject(p)...), strconv.Itoa(in.Minutes)), "", nil
		}),

		// settings.import: a folder whose repositories the board offers to
		// import, named or no longer.
		"settings.import": hostwide("an import folder added or removed", func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				Folder string `json:"folder"`
				Add    *bool  `json:"add"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if !filepath.IsAbs(in.Folder) || filepath.Clean(in.Folder) != in.Folder || strings.ContainsAny(in.Folder, "\x00\n\r") {
				return nil, "", bad("%q is not an absolute, clean path", in.Folder)
			}
			if in.Add == nil {
				return nil, "", bad("say add: true or add: false")
			}
			if *in.Add {
				return []string{"serve", "import", "add", "--", in.Folder}, "", nil
			}
			return []string{"serve", "import", "remove", "--", in.Folder}, "", nil
		}),

		// settings.serve and settings.unserve: a project flai serve serves on
		// the dashboard, registered or no longer (S-0122), as flai serve
		// project add and remove do in a shell. Gated by the settings action
		// of the project served or removed, not of the one the request
		// arrives through: a project to serve has no connection yet, and
		// one to remove may have lost its own.
		"settings.serve":   served("a project served", "add"),
		"settings.unserve": served("a project no longer served", "remove"),

		// settings.mcp_token: a new token for this project's HTTP MCP server,
		// which is restarted with it; every agent connected over HTTP must be
		// given it again.
		"settings.mcp_token": project("the project's MCP token rotated", func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"mcp", "token", "--rotate"}, "", nil
		}),

		// settings.dashboard_token: a new login token for the dashboard, for
		// every project it serves. The dashboard is not restarted: it takes
		// the new token from the answer and keeps the asking session.
		"settings.dashboard_token": hostwide("the dashboard token rotated", func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"dashboard", "token", "--rotate", "--no-restart"}, "", nil
		}),

		// settings.dashboard_hosts: the hosts the dashboard accepts in a
		// browser's Origin besides its own address (S-0489, ADR-0193), set
		// for every project with flai config set dashboard.allowed_hosts. The
		// running container keeps its list until it is started again. flai
		// exits 1 refusing the value: it is answered as a rule, with flai's
		// reason.
		"settings.dashboard_hosts": {action: ActionSettings, hostwide: true, exits: map[int]int{1: Rule},
			describe: settingsDone("the dashboard's accepted hosts changed"), say: sayArgs(dashboardHosts), build: dashboardHosts},

		// settings.notify: the host's reminder channel (S-1041), the webhook,
		// the shell command, or both, set as flai serve notify set sets them,
		// each given and the other left, or removed with clear true as flai
		// serve notify clear removes it. The channel serves every project, so
		// it needs the settings action on for every project. Either value may
		// hold a secret, so the journal names each as redactedValue and the
		// answer is the channel as ShowNotify shows it (notify.go). flai exits
		// 1 refusing the channel or the configuration: it is answered as a
		// rule, with flai's reason.
		"settings.notify": {action: ActionSettings, hostwide: true, exits: map[int]int{1: Rule}, asked: notifyAsked, build: notifyEdit},
	}
}

// dashboardHosts is settings.dashboard_hosts' command line: flai config set
// dashboard.allowed_hosts with the list given, normalized; an empty list
// clears it. An entry that is not a host name with an optional port is
// refused before flai runs, by the rule config.Parse applies, so that the
// rule lives in one place.
func dashboardHosts(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[struct {
		Hosts *string `json:"hosts"`
	}](raw)
	if e != nil {
		return nil, "", e
	}
	if in.Hosts == nil {
		return nil, "", bad(`give hosts, host names separated by commas, such as "flow.example.com, board.example.net:8443", or "" for none`)
	}
	if strings.ContainsAny(*in.Hosts, "\x00\n\r") {
		return nil, "", bad("hosts holds a line break or NUL; give one line")
	}
	probe, err := json.Marshal(map[string]map[string]string{"dashboard": {"allowed_hosts": *in.Hosts}})
	if err != nil {
		return nil, "", failed(err)
	}
	if _, err := config.Parse(probe); err != nil {
		return nil, "", bad("%s", err)
	}
	return []string{"config", "set", "--", "dashboard.allowed_hosts", config.NormalizeAllowedHosts(*in.Hosts)}, "", nil
}

// enabledEverywhere says whether an action is on for every project.
func (h Host) enabledEverywhere(action string) bool { return h.enabled(action, config.AllProjects) }

// toggleAction is settings.action's command line: flai serve enable or
// disable a host action the dashboard sees, of Actions or of those the
// roles the project defines name (S-0417).
func toggleAction(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[struct {
		Action string `json:"action"`
		On     *bool  `json:"on"`
	}](raw)
	if e != nil {
		return nil, "", e
	}
	if _, ok := Actions[in.Action]; !ok && DefinedActions(p.Root)[in.Action] == "" {
		return nil, "", bad("%q is not a host action", in.Action)
	}
	if in.Action == ActionSettings {
		return nil, "", bad("the settings action is turned on and off in a shell on the host, and nowhere else")
	}
	if shellOnly[in.Action] {
		return nil, "", bad("the %s action is the operator's shell tool, outside the workflow (ADR-0067), and no dashboard turns it on or off: run %s or flai serve disable %s in a shell on the host", in.Action, EnableCommand(in.Action), in.Action)
	}
	if in.On == nil {
		return nil, "", bad("say on: true or on: false")
	}
	if *in.On {
		// enabling kluster writes and commits a kluster: block for a project
		// with none (S-0586), so its commit carries the dashboard's trailer
		if in.Action == ActionKluster {
			return []string{"serve", "enable", in.Action, "--trailer=" + Trailer}, "", nil
		}
		return []string{"serve", "enable", in.Action}, "", nil
	}
	return []string{"serve", "disable", in.Action}, "", nil
}

// sayToggle journals settings.action as the command it ran, flai serve
// enable or disable the action asked for, once toggleAction accepted it.
func sayToggle(raw json.RawMessage) string {
	in, _ := decode[struct {
		Action string `json:"action"`
		On     *bool  `json:"on"`
	}](raw)
	verb := "disable"
	if in.On != nil && *in.On {
		verb = "enable"
	}
	return "flai serve " + verb + " " + in.Action
}

// sayArgs journals a settings change as the flai command it ran, which says
// exactly what became what: "flai serve enable push", "flai serve import add
// -- /home/me/git". The trailer and --json are left out; a token never is in
// a command, only in its answer.
func sayArgs(b func(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error)) func(json.RawMessage) string {
	return func(raw json.RawMessage) string {
		args, _, e := b(channel.Project{}, raw)
		if e != nil {
			return ""
		}
		out := []string{"flai"}
		for _, a := range args {
			if strings.HasPrefix(a, "--trailer=") {
				continue
			}
			out = append(out, a)
		}
		return strings.Join(out, " ")
	}
}
