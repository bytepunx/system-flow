package manifest

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/cron"
)

// Permissions are what the orchestrator may do without the operator, each
// off when unset (S-0218). flai guard holds an orchestrator session to them.
type Permissions struct {
	// PlanBacklogEpics lets it ask the planner to draft stories for an epic
	// in the backlog.
	PlanBacklogEpics bool `yaml:"plan_backlog_epics,omitempty" json:"plan_backlog_epics,omitempty"`
	// PlanBacklogStories lets it ask the planner to plan a story in the
	// backlog that lacks a plan, settle what that planner asks on its
	// threads, and give a backlog story without any its cost of delay
	// inputs (S-0328, ADR-0119).
	PlanBacklogStories bool `yaml:"plan_backlog_stories,omitempty" json:"plan_backlog_stories,omitempty"`
	// SetCostOfDelay lets it add or change the cost of delay inputs of an
	// epic or a story neither done, cancelled, nor archived, whether or not
	// it or its epic has inputs already, and nothing else (S-0523,
	// ADR-0224).
	SetCostOfDelay bool `yaml:"set_cost_of_delay,omitempty" json:"set_cost_of_delay,omitempty"`
	// FinalizeDrafts lets it finalize a draft story.
	FinalizeDrafts bool `yaml:"finalize_drafts,omitempty" json:"finalize_drafts,omitempty"`
	// PromoteToReady lets it move a story to ready.
	PromoteToReady bool `yaml:"promote_to_ready,omitempty" json:"promote_to_ready,omitempty"`
	// OrderReady lets it write the order of the ready column.
	OrderReady bool `yaml:"order_ready,omitempty" json:"order_ready,omitempty"`
	// AnswerThreads is how it answers threads: one of AnswerModes; empty
	// means AnswerOff.
	AnswerThreads string `yaml:"answer_threads,omitempty" json:"answer_threads,omitempty"`
	// ConfirmAfter is how long a recommendation of the orchestrator's may
	// await the operator before flai serve confirms it (ADR-0206), a Go
	// duration such as 48h; empty, or 0, means it never does. It is the one
	// permission that is a duration.
	ConfirmAfter string `yaml:"confirm_after,omitempty" json:"confirm_after,omitempty"`
	// AcceptReviews lets it accept a story in review.
	AcceptReviews bool `yaml:"accept_reviews,omitempty" json:"accept_reviews,omitempty"`
	// Publish lets it release and push accepted work.
	Publish bool `yaml:"publish,omitempty" json:"publish,omitempty"`
	// EditSubprojects lets it add, change, and remove the manifest's
	// sub-projects, as flai subproject does (S-0491).
	EditSubprojects bool `yaml:"edit_subprojects,omitempty" json:"edit_subprojects,omitempty"`
	// UseKluster lets the assistant bring the project's kluster up and down
	// and run commands against its namespaces (S-0970). It and those below
	// are the assistant's alone, under roles.assistant.permissions.
	UseKluster bool `yaml:"use_kluster,omitempty" json:"use_kluster,omitempty"`
	// ManageDeployments lets the assistant deploy a story or main, run the
	// checks against a deployment, and tear one down.
	ManageDeployments bool `yaml:"manage_deployments,omitempty" json:"manage_deployments,omitempty"`
	// RunScripts lets the assistant run a shell script from a file.
	RunScripts bool `yaml:"run_scripts,omitempty" json:"run_scripts,omitempty"`
	// RunCommands lets the assistant run shell commands that write files
	// outside the temporary folder, in any folder on the host (S-0972).
	RunCommands bool `yaml:"run_commands,omitempty" json:"run_commands,omitempty"`
	// ImportProjects lets the assistant clone a repository into a folder
	// below one of the host's import folders, and import one there as a flai
	// project (S-0973).
	ImportProjects bool `yaml:"import_projects,omitempty" json:"import_projects,omitempty"`
	// PublishRepos lets the assistant publish this project's accepted work, as
	// flai release --pending and release_publish do, and push another
	// repository on the host and name its remotes (S-0974).
	PublishRepos bool `yaml:"publish_repos,omitempty" json:"publish_repos,omitempty"`
	// CommitRepos lets the assistant stage, commit, and tag with git in
	// another repository on the host than this project's (S-0976).
	CommitRepos bool `yaml:"commit_repos,omitempty" json:"commit_repos,omitempty"`
	// PublishPackages lets the assistant publish the npm package in a folder
	// outside this project, with npm, pnpm, or yarn (S-0976).
	PublishPackages bool `yaml:"publish_packages,omitempty" json:"publish_packages,omitempty"`
	// EditDocuments lets the assistant write documents under the design and
	// docs folders, and record decisions, with flai doc save, flai file save,
	// and flai adr, on the main checkout (S-1131).
	EditDocuments bool `yaml:"edit_documents,omitempty" json:"edit_documents,omitempty"`

	// unknown are the keys under orchestration.permissions that name no
	// permission, for Errors.
	unknown []string
}

// The permissions, as orchestration.permissions keys them.
const (
	PermitPlanBacklogEpics   = "plan_backlog_epics"
	PermitPlanBacklogStories = "plan_backlog_stories"
	PermitSetCostOfDelay     = "set_cost_of_delay"
	PermitFinalizeDrafts     = "finalize_drafts"
	PermitPromoteToReady     = "promote_to_ready"
	PermitOrderReady         = "order_ready"
	PermitAnswerThreads      = "answer_threads"
	PermitConfirmAfter       = "confirm_after"
	PermitAcceptReviews      = "accept_reviews"
	PermitPublish            = "publish"
	PermitEditSubprojects    = "edit_subprojects"
)

// The assistant's own permissions, as roles.assistant.permissions keys them
// (S-0970).
const (
	PermitUseKluster        = "use_kluster"
	PermitManageDeployments = "manage_deployments"
	PermitRunScripts        = "run_scripts"
	PermitRunCommands       = "run_commands"
	PermitImportProjects    = "import_projects"
	PermitPublishRepos      = "publish_repos"
	PermitCommitRepos       = "commit_repos"
	PermitPublishPackages   = "publish_packages"
	PermitEditDocuments     = "edit_documents"
)

// AssistantOnly are the permissions only the assistant has: no key of
// orchestration.permissions, nor of another role's, names one.
var AssistantOnly = []string{PermitUseKluster, PermitManageDeployments, PermitRunScripts, PermitRunCommands, PermitImportProjects, PermitPublishRepos, PermitCommitRepos, PermitPublishPackages, PermitEditDocuments}

// AssistantPermissions are the permissions of the operator's assistant, the
// <p> of roles.assistant.permissions.<p>, in the order they are listed to
// the operator: its own, then the planning ones its role file declares.
var AssistantPermissions = append(slices.Clone(AssistantOnly), PermitPlanBacklogEpics, PermitPlanBacklogStories, PermitSetCostOfDelay, PermitFinalizeDrafts, PermitPromoteToReady, PermitOrderReady)

// assistantPermissionsKey is the manifest key of the assistant's permissions.
const assistantPermissionsKey = "roles.assistant.permissions"

// AssistantPermissionKey is the manifest key of the assistant's permission p.
func AssistantPermissionKey(p string) string { return assistantPermissionsKey + "." + p }

// CheckAllowed is the permissions allow names, each once in the order of
// AssistantPermissions, as the operator allows them to the assistant for one
// message (S-0970), or an error naming the first that is none of them.
func CheckAllowed(allow []string) ([]string, error) {
	for _, p := range allow {
		if !slices.Contains(AssistantPermissions, p) {
			return nil, fmt.Errorf("%q is not a permission of the assistant's, so it cannot be allowed for a message; give one of %s", p, strings.Join(AssistantPermissions, ", "))
		}
	}
	var out []string
	for _, p := range AssistantPermissions {
		if slices.Contains(allow, p) {
			out = append(out, p)
		}
	}
	return out, nil
}

// AssistantPermitted is the assistant's permissions on in its settings,
// roles.assistant.permissions, in the order of AssistantPermissions.
func (m Manifest) AssistantPermitted() []string {
	r, ok := m.Roles["assistant"]
	if !ok {
		return nil
	}
	var out []string
	for _, p := range AssistantPermissions {
		if r.Permissions.Allows(p) {
			out = append(out, p)
		}
	}
	return out
}

// PermissionNames are the keys of orchestration.permissions, in the order
// they are listed to the operator.
var PermissionNames = []string{PermitPlanBacklogEpics, PermitPlanBacklogStories, PermitSetCostOfDelay, PermitFinalizeDrafts, PermitPromoteToReady, PermitOrderReady, PermitAnswerThreads, PermitConfirmAfter, PermitAcceptReviews, PermitPublish, PermitEditSubprojects}

// retiredPermissions are keys of orchestration.permissions that once named a
// permission and now grant nothing: a manifest that still sets one reads
// without an error, as no unknown key. keep_removals was retired by S-0868.
var retiredPermissions = []string{"keep_removals"}

// The values of orchestration.permissions.answer_threads.
const (
	// AnswerOff leaves threads to the operator. It is the default.
	AnswerOff = "off"
	// AnswerRecommend replies with a recommendation for the operator.
	AnswerRecommend = "recommend"
	// AnswerAutonomous answers threads itself.
	AnswerAutonomous = "autonomous"
)

// AnswerModes are the values of orchestration.permissions.answer_threads.
var AnswerModes = []string{AnswerOff, AnswerRecommend, AnswerAutonomous}

// UnmarshalYAML reads the permissions and keeps the keys that name none, so
// that Errors can name a misspelt one rather than leave it silently off; a
// retired key is not one of them.
func (p *Permissions) UnmarshalYAML(unmarshal func(any) error) error {
	type plain Permissions
	if err := unmarshal((*plain)(p)); err != nil {
		return err
	}
	var keys map[string]any
	if err := unmarshal(&keys); err != nil {
		return err
	}
	p.unknown = nil
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		if !slices.Contains(PermissionNames, k) && !slices.Contains(AssistantOnly, k) && !slices.Contains(retiredPermissions, k) {
			p.unknown = append(p.unknown, k)
		}
	}
	return nil
}

// AnswerMode is answer_threads, or AnswerOff when it is empty. It does not
// say whether the value is one of AnswerModes; Errors does.
func (p Permissions) AnswerMode() string {
	if s := strings.TrimSpace(p.AnswerThreads); s != "" {
		return s
	}
	return AnswerOff
}

// ConfirmAfterDuration is orchestration.permissions.confirm_after as a
// duration: zero when it is empty or 0, and zero means flai serve confirms no
// recommendation.
func (p Permissions) ConfirmAfterDuration() (time.Duration, error) {
	s := strings.TrimSpace(p.ConfirmAfter)
	if s == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("orchestration.permissions.confirm_after %q is not a duration; write one such as 48h or 90m, or unset it for none confirmed", p.ConfirmAfter)
	}
	if d < 0 {
		return 0, fmt.Errorf("orchestration.permissions.confirm_after %q is negative; write a duration such as 48h or 90m, or unset it for none confirmed", p.ConfirmAfter)
	}
	return d, nil
}

// Allows reports whether the permission name, one of PermissionNames, is on:
// a boolean set true, answer_threads set to recommend or autonomous
// (AnswerMode tells them apart), or confirm_after set to a duration of more
// than zero (ConfirmAfterDuration says how long). A name that is no
// permission is off.
func (p Permissions) Allows(name string) bool {
	switch name {
	case PermitPlanBacklogEpics:
		return p.PlanBacklogEpics
	case PermitPlanBacklogStories:
		return p.PlanBacklogStories
	case PermitSetCostOfDelay:
		return p.SetCostOfDelay
	case PermitFinalizeDrafts:
		return p.FinalizeDrafts
	case PermitPromoteToReady:
		return p.PromoteToReady
	case PermitOrderReady:
		return p.OrderReady
	case PermitAnswerThreads:
		m := p.AnswerMode()
		return m == AnswerRecommend || m == AnswerAutonomous
	case PermitConfirmAfter:
		d, err := p.ConfirmAfterDuration()
		return err == nil && d > 0
	case PermitAcceptReviews:
		return p.AcceptReviews
	case PermitPublish:
		return p.Publish
	case PermitEditSubprojects:
		return p.EditSubprojects
	case PermitUseKluster:
		return p.UseKluster
	case PermitManageDeployments:
		return p.ManageDeployments
	case PermitRunScripts:
		return p.RunScripts
	case PermitRunCommands:
		return p.RunCommands
	case PermitImportProjects:
		return p.ImportProjects
	case PermitPublishRepos:
		return p.PublishRepos
	case PermitCommitRepos:
		return p.CommitRepos
	case PermitPublishPackages:
		return p.PublishPackages
	case PermitEditDocuments:
		return p.EditDocuments
	}
	return false
}

// errors are what is wrong with the permissions under the manifest key key,
// such as orchestration.permissions, one sentence each.
func (p Permissions) errors(key string) []string {
	var errs []string
	for _, k := range p.unknown {
		if isDelegateClass(k) {
			errs = append(errs, fmt.Sprintf("%s.%s %s, or remove it", key, k, classElsewhere(k)))
			continue
		}
		errs = append(errs, fmt.Sprintf("%s has no permission %q; write one of %s, or remove it", key, k, strings.Join(PermissionNames, ", ")))
	}
	for _, k := range AssistantOnly {
		if key != assistantPermissionsKey && p.Allows(k) {
			errs = append(errs, fmt.Sprintf("%s.%s is not read: only the assistant has that permission; set %s instead, or remove it", key, k, AssistantPermissionKey(k)))
		}
	}
	if m := p.AnswerMode(); !slices.Contains(AnswerModes, m) {
		errs = append(errs, fmt.Sprintf("%s.answer_threads %q is not a way of answering threads; write off (leave them to the operator), recommend (reply with a recommendation), or autonomous (answer them), or remove it for off", key, p.AnswerThreads))
	}
	return errs
}

// RoleSettings are the operator's settings for one role a role file defines,
// roles.<name> in the manifest (ADR-0207 §5).
type RoleSettings struct {
	// Permissions are what the role may do without the operator, each off
	// when unset, as its role file's permissions entries name them under
	// roles.<name>.permissions.<p>. The delegate's are its classes, each on
	// when unset (DelegateClasses, Manifest.DelegateDecides).
	Permissions Permissions `yaml:"permissions,omitempty" json:"permissions,omitzero"`
	// Agent is the role's agent over the project's, roles.<name>.agent: what
	// it sets wins, and what it leaves out is the project's agent's (S-0417).
	Agent *Agent `yaml:"agent,omitempty" json:"agent,omitempty"`
	// Schedule is when flai serve starts the role, roles.<name>.schedule,
	// for a role file whose trigger names it: a five-field cron expression
	// in UTC or daily; empty means no schedule (S-0418), and for the delegate
	// DefaultDelegateSchedule (ADR-0433).
	Schedule string `yaml:"schedule,omitempty" json:"schedule,omitempty"`
	// After is how long a thread waits for a recommendation before the
	// delegate takes it, roles.delegate.after, a Go duration such as 30m;
	// empty means DefaultDelegateAfter, and 0 no wait. It is the delegate's
	// alone (ADR-0433).
	After string `yaml:"after,omitempty" json:"after,omitempty"`

	// permissions are the keys under permissions with their values as the
	// manifest writes them: what tells a class of the delegate's that is
	// absent from one set false, and one whose value is not a boolean from
	// both (ADR-0433 §4).
	permissions map[string]any
}

// UnmarshalYAML reads the settings and keeps the permissions as written, for
// the delegate's classes.
func (r *RoleSettings) UnmarshalYAML(unmarshal func(any) error) error {
	type plain RoleSettings
	if err := unmarshal((*plain)(r)); err != nil {
		return err
	}
	var written struct {
		Permissions map[string]any `yaml:"permissions"`
	}
	if err := unmarshal(&written); err != nil {
		return err
	}
	r.permissions = written.Permissions
	return nil
}

// DelegateRole is the name of the role that decides for the operator on the
// threads that await them (ADR-0433).
const DelegateRole = "delegate"

// DefaultDelegateAfter is how long a thread waits for a recommendation before
// the delegate takes it when roles.delegate.after is not set: 30 minutes.
const DefaultDelegateAfter = 30 * time.Minute

// DefaultDelegateSchedule is the delegate's schedule when
// roles.delegate.schedule is not set: every hour, on the hour.
const DefaultDelegateSchedule = "0 * * * *"

// delegateAfterKey is the manifest key of the delegate's wait.
const delegateAfterKey = "roles." + DelegateRole + ".after"

// DelegateClass is one class of decision the delegate makes, a setting of its
// own, roles.delegate.permissions.<Name> (ADR-0433 §4).
type DelegateClass struct {
	// Name is the class as its setting keys it.
	Name string
	// Covers is what a decision of the class is about.
	Covers string
}

// DelegateClasses are the classes of decision the delegate makes, in the
// order ADR-0433 §4 lists them. Each is on unless the operator turns it off,
// for the delegate alone: Manifest.DelegateDecides says whether one is, and
// Permissions.Allows, which reads an absent permission as off, knows none.
var DelegateClasses = []DelegateClass{
	{"design", "a choice in an ADR, a plan, or a design document"},
	{"scope", "what a story covers, and what is left to another"},
	{"waivers", "a criterion that goes to review unticked"},
	{"protected_paths", "a permission prompt for a path Claude Code protects, and the acceptance of a story that changes one"},
	{"figures", "a cost of delay input, an estimate, or a limit"},
	{"spend", "money: a paid service, a price, or a budget"},
	{"host", "software or configuration on your machine, and your settings"},
	{"outside", "an act outside the repository: a message, a publish, or a change in another service"},
	{"routine", "anything else, such as an order of steps, a retry, or a sync"},
}

// delegatePermissionsKey is the manifest key of the delegate's classes.
const delegatePermissionsKey = "roles." + DelegateRole + ".permissions"

// DelegateClassKey is the manifest key of the delegate's class name.
func DelegateClassKey(name string) string { return delegatePermissionsKey + "." + name }

// DelegateClassNames are the names of DelegateClasses, in their order.
func DelegateClassNames() []string {
	names := make([]string, len(DelegateClasses))
	for i, c := range DelegateClasses {
		names[i] = c.Name
	}
	return names
}

func isDelegateClass(name string) bool {
	return slices.ContainsFunc(DelegateClasses, func(c DelegateClass) bool { return c.Name == name })
}

// classElsewhere is what is wrong with the class name as a permission of
// another role or of the orchestrator's.
func classElsewhere(name string) string {
	return "is not read: only the delegate has that class of decision; set " + DelegateClassKey(name) + " instead"
}

// DelegateDecides reports whether the delegate decides threads of the class
// name, one of DelegateClasses: on when the manifest does not write its
// setting, and off when it is false. A value that is neither true nor false,
// an empty one among them, is off too, and RoleErrors reports it, so that a
// switch flai cannot read never lets the delegate decide. A name that is no
// class is off.
func (m Manifest) DelegateDecides(name string) bool {
	if !isDelegateClass(name) {
		return false
	}
	v, ok := m.Roles[DelegateRole].permissions[name]
	return !ok || v == true
}

// classErrors are what is wrong with the delegate's permissions, one
// sentence each: its keys are its classes, each true or false, and no other
// role's permission is one.
func (r RoleSettings) classErrors() []string {
	var errs []string
	for _, k := range slices.Sorted(maps.Keys(r.permissions)) {
		v := r.permissions[k]
		_, boolean := v.(bool)
		switch {
		case !isDelegateClass(k):
			errs = append(errs, fmt.Sprintf("%s %s, or remove it", DelegateClassKey(k), noDelegateClass()))
		case v == nil:
			errs = append(errs, fmt.Sprintf("%s is empty, so the delegate does not decide that class; write true or false, or remove it for true", DelegateClassKey(k))+delegateClassesAre())
		case !boolean:
			errs = append(errs, fmt.Sprintf("%s %q is neither true nor false, so the delegate does not decide that class; write one of the two, or remove it for true", DelegateClassKey(k), fmt.Sprint(v))+delegateClassesAre())
		}
	}
	return errs
}

// delegateClassesAre ends what is wrong with a class's value with the classes
// there are.
func delegateClassesAre() string {
	return "; the classes are " + strings.Join(DelegateClassNames(), ", ")
}

// noDelegateClass is what is wrong with a permission of the delegate's that
// is none of its classes.
func noDelegateClass() string {
	return "is no class of decision the delegate makes; write one of " + strings.Join(DelegateClassNames(), ", ")
}

// builtinAgent is where a built-in role's agent and schedule are set
// instead of roles.<name>.agent and roles.<name>.schedule: the manifest
// keys, and the agent the first gives.
type builtinAgent struct {
	key      string
	agent    func(Manifest) *Agent
	schedule string
}

// builtinAgents are the built-in roles' agents and schedules, by role name.
// The assistant has no schedule (ADR-0373).
var builtinAgents = map[string]builtinAgent{
	"planner":      {"planning.agent", Manifest.PlanningAgent, "planning.schedule"},
	"orchestrator": {"orchestration.agent", Manifest.OrchestrationAgent, "orchestration.schedule"},
	"analyzer":     {"analysis.agent", Manifest.AnalysisAgent, "analysis.schedule"},
	"curator":      {"digest.agent", Manifest.DigestAgent, "digest.schedule"},
	"assistant":    {"assistant.agent", Manifest.AssistantAgent, ""},
}

// roleName is a role's name as its role file writes it: kebab-case.
var roleName = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)

// RoleErrors are what is wrong with the roles' settings, one sentence each,
// by role name; none when they are valid.
func (m Manifest) RoleErrors() []string {
	var errs []string
	for _, name := range slices.Sorted(maps.Keys(m.Roles)) {
		key := "roles." + name
		if !roleName.MatchString(name) {
			errs = append(errs, fmt.Sprintf("%s is not a role's name such as reviewer (lower case letters and digits, joined by single hyphens); write the name its role file gives", key))
			continue
		}
		r := m.Roles[name]
		if name == DelegateRole {
			errs = append(errs, r.classErrors()...)
			if _, err := m.DelegateAfter(); err != nil {
				errs = append(errs, err.Error())
			}
		} else {
			errs = append(errs, r.Permissions.errors(key+".permissions")...)
			if strings.TrimSpace(r.After) != "" {
				errs = append(errs, fmt.Sprintf("%s.after is not read: it is for the delegate alone, as %s; remove this", key, delegateAfterKey))
			}
		}
		b, builtin := builtinAgents[name]
		if builtin && r.Agent != nil {
			errs = append(errs, fmt.Sprintf("%s.agent is not read: the %s's agent is %s; set that instead, and remove this", key, name, b.key))
		} else {
			errs = append(errs, r.Agent.problems(key+".agent")...)
		}
		switch {
		case builtin && strings.TrimSpace(r.Schedule) != "" && b.schedule == "":
			errs = append(errs, fmt.Sprintf("%s.schedule is not read: the %s has no schedule, since only the operator starts it; remove this", key, name))
		case builtin && strings.TrimSpace(r.Schedule) != "":
			errs = append(errs, fmt.Sprintf("%s.schedule is not read: the %s's schedule is %s; set that instead, and remove this", key, name, b.schedule))
		default:
			if _, err := m.RoleSchedule(name); err != nil {
				errs = append(errs, err.Error())
			}
		}
	}
	return errs
}

// DelegateAfter is roles.delegate.after as a duration: DefaultDelegateAfter
// when it is empty, and zero when the delegate waits for no recommendation.
func (m Manifest) DelegateAfter() (time.Duration, error) {
	after := m.Roles[DelegateRole].After
	s := strings.TrimSpace(after)
	if s == "" {
		return DefaultDelegateAfter, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("%s %q is not a duration; write one such as 30m or 2h, 0 for no wait, or unset it for 30m", delegateAfterKey, after)
	}
	if d < 0 {
		return 0, fmt.Errorf("%s %q is negative; write a duration such as 30m or 2h, 0 for no wait, or unset it for 30m", delegateAfterKey, after)
	}
	return d, nil
}

// roleScheduleText is roles.<name>.schedule as written, or for the delegate
// DefaultDelegateSchedule when it is empty.
func (m Manifest) roleScheduleText(name string) string {
	s := m.Roles[name].Schedule
	if name == DelegateRole && strings.TrimSpace(s) == "" {
		return DefaultDelegateSchedule
	}
	return s
}

// RoleSchedule is roles.<name>.schedule parsed: nil when it is empty, and for
// the delegate DefaultDelegateSchedule then. It is read for a role a role
// file defines, not for a built-in role, whose schedule is its own block's
// (RoleErrors).
func (m Manifest) RoleSchedule(name string) (*cron.Schedule, error) {
	return parseSchedule("roles."+name, m.roleScheduleText(name))
}

// ScheduleSetting is the schedule the manifest setting named holds, as a
// role file's {schedule: <setting>} trigger names it: the value as written
// and parsed, nil when it is empty; the delegate's, empty, is
// DefaultDelegateSchedule in both. The setting is roles.<name>.schedule or
// one of planning.schedule, analysis.schedule, digest.schedule, and
// orchestration.schedule; any other is an error.
func (m Manifest) ScheduleSetting(setting string) (string, *cron.Schedule, error) {
	switch setting {
	case "planning.schedule":
		s, err := m.Planning.PlanSchedule()
		return m.Planning.Schedule, s, err
	case "analysis.schedule":
		s, err := m.Analysis.AnalysisSchedule()
		return m.Analysis.Schedule, s, err
	case "digest.schedule":
		s, err := m.Digest.DigestSchedule()
		return m.Digest.Schedule, s, err
	case "orchestration.schedule":
		s, err := m.Orchestration.OrchestrationSchedule()
		return m.Orchestration.Schedule, s, err
	}
	rest, ok := strings.CutPrefix(setting, "roles.")
	name, isRole := strings.CutSuffix(rest, ".schedule")
	if !ok || !isRole || !roleName.MatchString(name) {
		return "", nil, fmt.Errorf("%s is no manifest setting that holds a schedule; name roles.<name>.schedule, planning.schedule, analysis.schedule, digest.schedule, or orchestration.schedule", setting)
	}
	s, err := m.RoleSchedule(name)
	return m.roleScheduleText(name), s, err
}

// KeyedAgent is one agent block the manifest configures, by its key, such as
// planning.agent or roles.reviewer.agent.
type KeyedAgent struct {
	Key   string
	Agent *Agent
}

// KeyedAgents are the agent blocks the manifest sets, each with its enabled
// as written (ADR-0372 § 4): agent, planning.agent, orchestration.agent,
// analysis.agent, digest.agent, assistant.agent, then each
// roles.<name>.agent by name, in that order. A built-in role's roles.<name>.agent, which nothing reads
// (RoleErrors), is left out, and so is a block that is not there.
func (m Manifest) KeyedAgents() []KeyedAgent {
	all := []KeyedAgent{
		{"agent", m.Agent},
		{"planning.agent", m.Planning.Agent},
		{"orchestration.agent", m.Orchestration.Agent},
		{"analysis.agent", m.Analysis.Agent},
		{"digest.agent", m.Digest.Agent},
		{"assistant.agent", m.Assistant.Agent},
	}
	for _, name := range sortedKeys(m.Roles) {
		if !BuiltinRole(name) {
			all = append(all, KeyedAgent{"roles." + name + ".agent", m.Roles[name].Agent})
		}
	}
	out := all[:0]
	for _, k := range all {
		if k.Agent != nil {
			out = append(out, k)
		}
	}
	return out
}

// RoleAgent is the agent the role name is started with: roles.<name>.agent
// merged over the project's agent, as PlanningAgent is; for a built-in role,
// the agent its own block gives, such as PlanningAgent for the planner. Nil
// when neither sets anything.
func (m Manifest) RoleAgent(name string) *Agent {
	if b, builtin := builtinAgents[name]; builtin {
		return b.agent(m)
	}
	return m.Agent.With(m.Roles[name].Agent)
}

// UndeclaredRoleSettings are the roles' settings that nothing reads, one
// sentence each, by role name: a role no role file defines, a permission of
// the orchestrator's turned on here rather than under
// orchestration.permissions, and a permission turned on that its role file
// declares no permissions entry for. The delegate's classes need no entry, and
// RoleErrors reports any other permission of its. declared
// holds, by the name of each role a role file defines, the permissions its
// file's entries name as roles.<name>.permissions.<p>.
func (m Manifest) UndeclaredRoleSettings(declared map[string][]string) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(m.Roles)) {
		key := "roles." + name
		perms, defined := declared[name]
		switch {
		case !roleName.MatchString(name):
			continue // RoleErrors reports it
		case !defined:
			out = append(out, fmt.Sprintf("%s names no role a role file defines, so nothing reads it; give the role a file under workflows/roles in the design folder, or remove it", key))
			continue
		case name == DelegateRole:
			continue
		}
		p := m.Roles[name].Permissions
		for _, perm := range slices.Concat(PermissionNames, AssistantOnly) {
			switch {
			case !p.Allows(perm):
			case name != "assistant" && slices.Contains(AssistantOnly, perm):
				continue // RoleErrors reports it
			case name == "orchestrator":
				out = append(out, fmt.Sprintf("%s.permissions.%s is not read: the orchestrator's permissions are orchestration.permissions; set orchestration.permissions.%s instead, and remove this", key, perm, perm))
			case !slices.Contains(perms, perm):
				out = append(out, fmt.Sprintf("%s.permissions.%s is on, but the role's file has no permissions entry for it, so it allows nothing; add one with setting %s.permissions.%s to the file, or remove it", key, perm, key, perm))
			}
		}
	}
	return out
}

// OrchestrationAgent is the agent the orchestrator is started with:
// orchestration.agent merged over the project's agent, as PlanningAgent is.
// Nil when neither sets anything.
func (m Manifest) OrchestrationAgent() *Agent {
	return m.Agent.With(m.Orchestration.Agent)
}
