package harness

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// The checks a harness's probe makes, in the order its result lists them
// (S-0946).
const (
	CheckProgram     = "program"
	CheckVersion     = "version"
	CheckArgs        = "args"
	CheckGuard       = "guard"
	CheckImage       = "image"
	CheckProviderKey = "provider_key"
	CheckBaseURL     = "base_url"
	// CheckType is the one check of a probe whose harness has a type flai
	// has no adapter for, in place of the others.
	CheckType = "type"
)

// The states a check answers.
const (
	CheckPassed  = "passed"
	CheckFailed  = "failed"
	CheckSkipped = "skipped"
)

// Check is one thing a probe checked: its name, its state, what passed, what
// is wrong, or why it was skipped, and, when it failed, the setting or
// command that fixes it.
type Check struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

// ProbeResult is a harness's probe: the harness, its type, whether no check
// failed, and every check in order.
type ProbeResult struct {
	Harness string  `json:"harness"`
	Type    string  `json:"type"`
	Passed  bool    `json:"passed"`
	Checks  []Check `json:"checks"`
}

// ProbeInput is what a probe checks a harness's settings with: the harness,
// its resolved settings, and the host it is checked on.
type ProbeInput struct {
	// Name is the harness's name, as the operator gave it; it may hold
	// spaces.
	Name string
	// Type is the harness's adapter, one of Adapters.
	Type string
	// Host is the harness's settings, the adapter's defaults where the
	// operator set none, its provider included.
	Host Host
	// Command is the host's command, program first, for a harness of type
	// command; empty when none is set.
	Command []string
	// Guard is the harness entry's guard: "none" when the operator runs its
	// sub-agents unguarded (ADR-0131), else empty.
	Guard string
	// Root is the project's main checkout, which holds the guard's hooks or
	// plugin and where the program is run.
	Root string
	// Runner runs the program and docker; execx.System when nil.
	Runner execx.Runner
	// Getenv reads the environment the provider's key is read from;
	// os.Getenv when nil.
	Getenv func(string) string
	// ReadFile reads the project's .claude/settings.json; os.ReadFile when
	// nil.
	ReadFile func(string) ([]byte, error)
	// Stat finds the guard's script or plugin; os.Stat when nil.
	Stat func(string) (fs.FileInfo, error)
}

// ProbeHarness checks a harness's settings without starting an agent or
// making a model call: its program, version, arguments, guard, image, and
// provider, each passed, failed with its fix, or skipped with why. A type
// flai has no adapter for answers the single failed check CheckType.
func ProbeHarness(in ProbeInput) ProbeResult {
	p := newProber(in)
	res := ProbeResult{Harness: in.Name, Type: in.Type}
	ad, ok := Adapters[in.Type]
	if !ok {
		res.Checks = []Check{failed(CheckType,
			fmt.Sprintf("flai has no harness type %q; it has %s", in.Type, strings.Join(Names(), ", ")),
			fmt.Sprintf("remove it with %s --remove, then add it again with --add --type <type>", p.harnessCmd()))}
		return res
	}
	program := p.program(ad)
	res.Checks = []Check{
		program.check,
		p.version(program),
		p.args(program),
		p.guard(ad),
		p.image(program),
		p.providerKey(),
		p.baseURL(),
	}
	res.Passed = !slices.ContainsFunc(res.Checks, func(c Check) bool { return c.State == CheckFailed })
	return res
}

// prober holds a probe's input, with its defaults filled in.
type prober struct {
	in ProbeInput
}

func newProber(in ProbeInput) prober {
	if in.Runner == nil {
		in.Runner = execx.System{}
	}
	if in.Getenv == nil {
		in.Getenv = os.Getenv
	}
	if in.ReadFile == nil {
		in.ReadFile = os.ReadFile
	}
	if in.Stat == nil {
		in.Stat = os.Stat
	}
	return prober{in: in}
}

func passed(name, detail string) Check { return Check{Name: name, State: CheckPassed, Detail: detail} }

func skipped(name, why string) Check { return Check{Name: name, State: CheckSkipped, Detail: why} }

func failed(name, detail, fix string) Check {
	return Check{Name: name, State: CheckFailed, Detail: detail, Fix: fix}
}

// harnessCmd is the command that sets the probed harness, its name in
// double quotes as a shell reads them.
func (p prober) harnessCmd() string {
	return "flai serve agent harness " + quoteName(p.in.Name)
}

// quoteName is s in double quotes, with what a shell expands inside them
// escaped.
func quoteName(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`")
	return `"` + r.Replace(s) + `"`
}

// found is the program check's outcome: the program as set, where it was
// found, and whether it was.
type found struct {
	check Check
	name  string
	path  string
	ok    bool
}

// setCommand is how the operator sets the host's command.
const setCommand = "flai serve agent set -- <program> [args...]"

func (p prober) program(ad Adapter) found {
	if p.in.Type == Command {
		if len(p.in.Command) == 0 || p.in.Command[0] == "" {
			return found{check: failed(CheckProgram,
				"the harness runs the host's command, and none is set for this project",
				fmt.Sprintf("set it with %s, or on the dashboard's Harnesses page, %s", setCommand, HarnessesPage))}
		}
		return p.look(p.in.Command[0], "set the host's command to one that is, with "+setCommand)
	}
	name := p.in.Host.Program
	if name == "" {
		name = ad.DefaultHost().Program
	}
	return p.look(name, fmt.Sprintf("install it, or point the harness at it with %s --program <path>", p.harnessCmd()))
}

func (p prober) look(name, fix string) found {
	path, err := p.in.Runner.LookPath(name)
	if err != nil {
		return found{name: name, check: failed(CheckProgram,
			fmt.Sprintf("%s is not found on PATH: %s", name, short(err.Error())), fix)}
	}
	return found{name: name, path: path, ok: true, check: passed(CheckProgram, fmt.Sprintf("%s is %s", name, path))}
}

func (p prober) version(prog found) Check {
	switch {
	case p.in.Type == Command:
		return skipped(CheckVersion, "flai does not know how a command's program says its version")
	case !prog.ok:
		return skipped(CheckVersion, "the program was not found")
	}
	out, err := p.in.Runner.Run(p.in.Root, prog.path, "--version")
	if err != nil {
		return failed(CheckVersion,
			fmt.Sprintf("%s --version failed: %s", prog.name, short(out+"\n"+err.Error())),
			fmt.Sprintf("repair or reinstall %s, or point the harness at a working one with %s --program <path>", prog.name, p.harnessCmd()))
	}
	line := short(out)
	if line == "" {
		line = "(no output)"
	}
	return passed(CheckVersion, fmt.Sprintf("%s --version answers %s", prog.name, line))
}

// helpArgs are the arguments that ask each type's program for the help of
// the command its operator's arguments go to: claude's own, and opencode
// run's (opencode.go starts opencode run with them).
var helpArgs = map[string][]string{
	ClaudeCode: {"--help"},
	OpenCode:   {"run", "--help"},
}

func (p prober) args(prog found) Check {
	help, ok := helpArgs[p.in.Type]
	switch {
	case !ok && p.in.Type == Command:
		return skipped(CheckArgs, "flai does not know how a command's program lists the arguments it takes")
	case !ok:
		return skipped(CheckArgs, fmt.Sprintf("%s cannot say which arguments the harness takes without starting an agent", p.in.Type))
	case !prog.ok:
		return skipped(CheckArgs, "the program was not found")
	}
	flags := argFlags(p.in.Host.Args)
	if len(flags) == 0 {
		return passed(CheckArgs, "the harness passes no flags of its own")
	}
	asked := prog.name + " " + strings.Join(help, " ")
	out, err := p.in.Runner.Run(p.in.Root, prog.path, help...)
	known := helpFlags(out)
	if len(known) == 0 {
		why := short(out)
		if err != nil {
			why = short(out + "\n" + err.Error())
		}
		if why == "" {
			why = "it printed nothing"
		}
		return skipped(CheckArgs, fmt.Sprintf("%s lists no flags to check the arguments against: %s", asked, why))
	}
	var unknown []string
	for _, f := range flags {
		if !known[f] {
			unknown = append(unknown, f)
		}
	}
	if len(unknown) > 0 {
		return failed(CheckArgs,
			fmt.Sprintf("%s lists no flag %s", asked, strings.Join(unknown, ", ")),
			fmt.Sprintf("replace the arguments with %s -- <args...>, or go back to the adapter's with %s --reset, which clears the provider too", p.harnessCmd(), p.harnessCmd()))
	}
	return passed(CheckArgs, fmt.Sprintf("%s lists each flag the harness passes: %s", asked, strings.Join(flags, ", ")))
}

// argFlags are the flag names among args, each without the value an =
// joins to it, once each in order.
func argFlags(args []string) []string {
	var out []string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") || a == "-" || a == "--" {
			continue
		}
		name, _, _ := strings.Cut(a, "=")
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// helpFlag is a flag in a program's help: a - or -- and a name, standing
// alone as a token.
var helpFlag = regexp.MustCompile(`(?:^|[\s,\[(|/])(--?[A-Za-z0-9][A-Za-z0-9_.-]*)`)

// helpFlags are the flags a program's help lists.
func helpFlags(help string) map[string]bool {
	out := map[string]bool{}
	for _, m := range helpFlag.FindAllStringSubmatch(help, -1) {
		out[strings.TrimRight(m[1], ".-")] = true
	}
	return out
}

// upgradeFix brings the template's guard hooks and plugin into a project.
const upgradeFix = "bring the template's in with flai upgrade"

// installFlai puts flai where a guard hook finds it.
const installFlai = "install flai on flai serve's PATH (install.sh, or flai self-upgrade)"

func (p prober) guard(ad Adapter) Check {
	switch {
	case p.in.Type == Container:
		return skipped(CheckGuard, "in a container the guard is the image's own flai (ADR-0235)")
	case !ad.Capabilities().Guard:
		return skipped(CheckGuard, fmt.Sprintf("%s cannot run flai guard as a hook (ADR-0130)", p.in.Type))
	case p.in.Guard == "none":
		return skipped(CheckGuard, "the harness runs its sub-agents unguarded, as its guard none says (ADR-0131)")
	case p.in.Type == OpenCode:
		return p.openCodeGuard()
	}
	return p.claudeGuard()
}

// settingsFile is where claude-code reads the project's hooks.
var settingsFile = filepath.Join(".claude", "settings.json")

// claudeSettings is the part of .claude/settings.json the guard check
// reads: each event's hooks and their commands.
type claudeSettings struct {
	Hooks map[string][]struct {
		Hooks []struct {
			Command string `json:"command"`
		} `json:"hooks"`
	} `json:"hooks"`
}

func (p prober) claudeGuard() Check {
	path := filepath.Join(p.in.Root, settingsFile)
	data, err := p.in.ReadFile(path)
	if err != nil {
		return failed(CheckGuard, fmt.Sprintf("cannot read %s, which holds the hooks that run flai guard: %s", path, short(err.Error())),
			"the project has no guard hooks: "+upgradeFix)
	}
	var s claudeSettings
	if err := json.Unmarshal(data, &s); err != nil {
		return failed(CheckGuard, fmt.Sprintf("%s is not valid JSON: %s", path, short(err.Error())),
			fmt.Sprintf("correct %s, or %s", path, upgradeFix))
	}
	var programs []string
	for _, event := range slices.Sorted(maps.Keys(s.Hooks)) {
		for _, group := range s.Hooks[event] {
			for _, h := range group.Hooks {
				for _, prog := range guardPrograms(h.Command) {
					if !slices.Contains(programs, prog) {
						programs = append(programs, prog)
					}
				}
			}
		}
	}
	if len(programs) == 0 {
		return failed(CheckGuard, fmt.Sprintf("no hook in %s runs flai guard", settingsFile), upgradeFix)
	}
	var problems, fixes, reached []string
	for _, prog := range programs {
		where, problem, fix := p.reach(prog)
		if problem != "" {
			problems, fixes = append(problems, problem), appendNew(fixes, fix)
			continue
		}
		reached = append(reached, fmt.Sprintf("%s guard (%s)", prog, where))
	}
	if len(problems) > 0 {
		return failed(CheckGuard, strings.Join(problems, "; "), strings.Join(fixes, "; "))
	}
	return passed(CheckGuard, fmt.Sprintf("the hooks in %s run %s", settingsFile, strings.Join(reached, ", ")))
}

// guardCall is a program a hook's command runs with guard as its first
// argument: a word of quoted and unquoted parts, after the start of the
// command or a shell's separator.
var guardCall = regexp.MustCompile(`(?:^|[\s;(&|=])((?:"[^"]*"|'[^']*'|[^\s;()&|="'])+)\s+guard\b`)

// guardPrograms are the programs a hook's command runs flai guard with, as
// written, quotes and all: those whose file's name holds flai.
func guardPrograms(command string) []string {
	var out []string
	for _, m := range guardCall.FindAllStringSubmatch(command, -1) {
		if strings.Contains(filepath.Base(unquote(m[1])), "flai") {
			out = append(out, m[1])
		}
	}
	return out
}

// unquote is a shell word with its quotes taken out.
func unquote(word string) string {
	return strings.NewReplacer(`"`, "", `'`, "").Replace(word)
}

// reach finds the program a guard hook runs: a bare name on PATH, or a path,
// its variables expanded and CLAUDE_PROJECT_DIR the project's root, under
// the root when relative, which must be an executable file. It answers where
// it is, or what is wrong and its fix.
func (p prober) reach(prog string) (where, problem, fix string) {
	word := unquote(prog)
	if !strings.Contains(word, "/") {
		path, err := p.in.Runner.LookPath(word)
		if err != nil {
			return "", fmt.Sprintf("the guard hook runs %s guard, and %s is not found on PATH", word, word), installFlai
		}
		return path, "", ""
	}
	path := os.Expand(word, func(v string) string {
		if v == "CLAUDE_PROJECT_DIR" {
			return p.in.Root
		}
		return p.in.Getenv(v)
	})
	if !filepath.IsAbs(path) {
		path = filepath.Join(p.in.Root, path)
	}
	info, err := p.in.Stat(path)
	switch {
	case err != nil:
		return "", fmt.Sprintf("the guard hook runs %s guard, and %s does not exist", prog, path),
			fmt.Sprintf("restore %s, or %s", path, upgradeFix)
	case info.IsDir() || info.Mode().Perm()&0o111 == 0:
		return "", fmt.Sprintf("the guard hook runs %s guard, and %s is not an executable file", prog, path),
			"make it executable with chmod +x " + manifest.ShellWord(path)
	}
	return path, "", ""
}

func (p prober) openCodeGuard() Check {
	var problems, fixes []string
	plugin := filepath.Join(p.in.Root, OpenCodeGuardPlugin)
	if _, err := p.in.Stat(plugin); err != nil {
		problems = append(problems, fmt.Sprintf("%s is not in the project, so nothing runs flai guard on OpenCode's calls", OpenCodeGuardPlugin))
		fixes = append(fixes, upgradeFix)
	}
	flai, err := p.in.Runner.LookPath("flai")
	if err != nil {
		problems = append(problems, fmt.Sprintf("the plugin runs flai guard --harness opencode, and flai is not found on PATH: %s", short(err.Error())))
		fixes = append(fixes, installFlai)
	}
	if len(problems) > 0 {
		return failed(CheckGuard, strings.Join(problems, "; "), strings.Join(fixes, "; "))
	}
	return passed(CheckGuard, fmt.Sprintf("%s runs flai guard --harness opencode, and flai is %s", OpenCodeGuardPlugin, flai))
}

// imageFix builds the images flai's container harness runs by default.
const imageFix = "flai image ensure"

func (p prober) image(prog found) Check {
	switch {
	case p.in.Type != Container:
		return skipped(CheckImage, "only a container harness runs an image")
	case !prog.ok:
		return skipped(CheckImage, "the program was not found")
	}
	images := maps.Clone(DefaultImages)
	for inner, image := range p.in.Host.Images {
		if image != "" {
			images[inner] = image
		}
	}
	var missing, fixes, present []string
	for _, inner := range slices.Sorted(maps.Keys(images)) {
		image := images[inner]
		out, err := p.in.Runner.Run(p.in.Root, prog.path, "image", "inspect", "--format", "{{.Id}}", image)
		if err != nil {
			missing = append(missing, fmt.Sprintf("%s's image %s is not on this host: %s", inner, image, short(out+"\n"+err.Error())))
			fix := fmt.Sprintf("name one that is with %s --image %s=<image>", p.harnessCmd(), inner)
			if image == DefaultImages[inner] {
				fix = fmt.Sprintf("build flai's agent images with %s, or %s", imageFix, fix)
			} else {
				fix = fmt.Sprintf("pull or build %s, or %s", image, fix)
			}
			fixes = append(fixes, fix)
			continue
		}
		present = append(present, fmt.Sprintf("%s's %s", inner, image))
	}
	if len(missing) > 0 {
		return failed(CheckImage, strings.Join(missing, "; "), strings.Join(fixes, "; "))
	}
	return passed(CheckImage, "each image is on this host: "+strings.Join(present, ", "))
}

// noProvider is why the provider's checks are skipped for a harness that
// carries none.
const noProvider = "the harness carries no provider, so its program calls its own default"

func (p prober) providerKey() Check {
	pr := p.in.Host.Provider
	if pr == nil {
		return skipped(CheckProviderKey, noProvider)
	}
	keyFix := fmt.Sprintf("name the variable that holds the key with %s --key-env <variable>", p.harnessCmd())
	switch {
	case pr.KeyEnv == "":
		return failed(CheckProviderKey, "the provider names no variable for its key", keyFix)
	case !manifest.IsEnvName(pr.KeyEnv):
		// The value is not quoted: one that is not a variable's name may be
		// the key itself, pasted in its place.
		return failed(CheckProviderKey, "the provider's key_env is not the name of an environment variable", keyFix+", never the key")
	case p.in.Getenv(pr.KeyEnv) == "":
		return failed(CheckProviderKey, fmt.Sprintf("%s is not set in flai serve's environment", pr.KeyEnv),
			fmt.Sprintf("set %s in flai serve's environment and start flai serve again, or name another variable with %s --key-env <variable>", pr.KeyEnv, p.harnessCmd()))
	}
	return passed(CheckProviderKey, fmt.Sprintf("%s is set in flai serve's environment", pr.KeyEnv))
}

func (p prober) baseURL() Check {
	pr := p.in.Host.Provider
	if pr == nil {
		return skipped(CheckBaseURL, noProvider)
	}
	fix := fmt.Sprintf("set it with %s --base-url <url>, an absolute http or https URL such as https://litellm.example.com, with no user or password in it", p.harnessCmd())
	if pr.BaseURL == "" {
		return failed(CheckBaseURL, "the provider has no base_url", fix)
	}
	u, err := url.Parse(pr.BaseURL)
	switch {
	case err == nil && u.User != nil:
		// The URL is not quoted: its user info may hold a password.
		return failed(CheckBaseURL, "the provider's base_url carries a user or password", fix+"; put the key in the variable key_env names")
	case err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https":
		return failed(CheckBaseURL, fmt.Sprintf("the provider's base_url %q is not an absolute http or https URL", pr.BaseURL), fix)
	}
	return passed(CheckBaseURL, fmt.Sprintf("%s is an absolute %s URL", pr.BaseURL, u.Scheme))
}

// appendNew appends s to list unless list holds it.
func appendNew(list []string, s string) []string {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// shortMax is the most runes short keeps of a line.
const shortMax = 200

// short is the first non-empty line of s, trimmed, and cut to shortMax
// runes.
func short(s string) string {
	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if r := []rune(line); len(r) > shortMax {
			return string(r[:shortMax]) + "..."
		}
		return line
	}
	return ""
}
