package hostapi

// The project's kluster (S-0580, ADR-0254): kluster.status, a read, reports
// the cluster the manifest's kluster: block names and the up or down flai
// serve runs for it; kluster.up and kluster.down, writes under the kluster
// host action, start kluster up or kluster down in flai serve's own process
// and answer at once, since either takes minutes. Host.Kluster runs them, one
// per project at a time, and keeps the last one's outcome and log for
// kluster.status, as Host.Components keeps its dev servers' state.
//
// Setup (S-0586): kluster.status also says what setup still lacks, the
// block's keys, the config file's profile, flai check's findings, whether a
// deploy is set, and the host's tools; kluster.workloads, a read, lists the
// cluster's nodes and pods.
//
// Deployments (S-0581): kluster.deployments, a read, lists the namespaces'
// deployment records, main's first, with each story's title and head, each
// step's log, and how to reach the namespace for a demo; kluster.deploy,
// kluster.teardown, and kluster.promote, writes under the same host action,
// run what flai kluster deploy, teardown, and promote run, in the background
// under kluster's own lock, and answer the job at once.
//
// Story namespaces (S-0663): kluster.deployments answers each namespace as
// kluster.List lists it, with its story's column, whether its commit is its
// branch's head, and its last checks run and who asked for each; the stories
// in progress or in review with no record; and the stories in progress that
// hold a namespace against kluster.agent_namespaces, with the deploy
// requests refused for it. kluster.deploy of a story in progress, and
// kluster.checks, a write under the kluster host action, do not run the job
// here: each asks flai serve's kluster pass for it as a story's agent does
// (S-0660, S-0661), with a kluster request written on the operator's behalf,
// so that the job waits in the pass's one queue, a deploy counts against
// kluster.agent_namespaces and is refused over it, and the record names the
// operator as who asked. A deploy of a story in review runs here as before.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/goccy/go-yaml"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The jobs Host.Kluster runs: kluster up and kluster down of the cluster
// (S-0580), and a story's deploy and teardown and main's promotion into the
// default namespace (S-0581).
const (
	KlusterUp       = "up"
	KlusterDown     = "down"
	KlusterDeploy   = "deploy"
	KlusterTeardown = "teardown"
	KlusterPromote  = "promote"
)

// deploysTo says whether action is one of the jobs that deploy into a
// namespace, which kluster.deployments reports, rather than an up or a down,
// which kluster.status reports.
func deploysTo(action string) bool {
	return action == KlusterDeploy || action == KlusterTeardown || action == KlusterPromote
}

// klusterLogTail is the most of a job's log kluster.status answers, its end.
const klusterLogTail = 4096

// KlusterCluster is a project's cluster as the kluster methods run it: what
// its config names, and kluster up, down, and status. kluster.Cluster is the
// real one; tests give their own.
type KlusterCluster interface {
	// Named is the cluster as its config names it: name, profile, provider,
	// and kube context, with nothing read from kluster.
	Named() kluster.Status
	// Up brings the cluster up, its output written to out.
	Up(ctx context.Context, out io.Writer) error
	// Down takes the cluster down, its output written to out.
	Down(ctx context.Context, out io.Writer) error
	// Status reads the cluster's status from kluster status.
	Status(ctx context.Context) (kluster.Status, error)
	// Ready says why a deploy (deploy true), a teardown, or a promotion
	// cannot start: no block, no deploy command, or no kubeconfig.
	Ready(m manifest.Manifest, deploy bool) error
	// Deploy, Teardown, and Promote run what flai kluster deploy, teardown,
	// and promote run, under kluster's lock, their progress written to out.
	Deploy(ctx context.Context, m manifest.Manifest, story, status, dir, commit string, out io.Writer) (kluster.Record, error)
	Teardown(ctx context.Context, m manifest.Manifest, story, dir string, out io.Writer) (kluster.Record, error)
	Promote(ctx context.Context, m manifest.Manifest, branch string, out io.Writer) (kluster.Record, error)
	// Services lists the services of every namespace of the cluster, as
	// kubectl get services reports them.
	Services(ctx context.Context) ([]KlusterService, error)
	// Workloads lists the cluster's nodes and each namespace's pods, as
	// kubectl get nodes and kubectl get pods report them (S-0586).
	Workloads(ctx context.Context) ([]KlusterNode, []KlusterNamespace, error)
}

// systemCluster is kluster.Cluster as a KlusterCluster.
type systemCluster struct{ kluster.Cluster }

// Named is the cluster as its config names it.
func (c systemCluster) Named() kluster.Status {
	return kluster.Status{Name: c.Name, Profile: c.Profile, Provider: c.Provider, Context: c.Context()}
}

// Services runs kubectl get services across the cluster's namespaces with
// flai's kubeconfig and the cluster's context, and reads its JSON.
func (c systemCluster) Services(ctx context.Context) ([]KlusterService, error) {
	if _, err := c.Exec.LookPath("kubectl"); err != nil {
		return nil, errors.New("kubectl is not on the host's PATH, and flai lists a namespace's services with it; install kubectl to see them")
	}
	var out strings.Builder
	if err := c.Exec.Run(ctx, c.Root, &out, "kubectl", "--kubeconfig", kluster.KubeconfigPath(c.Root), "--context", c.Context(), "get", "services", "--all-namespaces", "--output", "json"); err != nil {
		return nil, fmt.Errorf("kubectl get services of the cluster %s failed: %w", c.Name, err)
	}
	return parseServices([]byte(out.String()))
}

// Workloads runs kubectl get nodes and kubectl get pods across the cluster's
// namespaces with flai's kubeconfig and the cluster's context, and reads
// their JSON.
func (c systemCluster) Workloads(ctx context.Context) ([]KlusterNode, []KlusterNamespace, error) {
	if _, err := c.Exec.LookPath("kubectl"); err != nil {
		return nil, nil, errors.New("kubectl is not on the host's PATH, and flai lists the cluster's nodes and pods with it; install it with kluster setup, then look again")
	}
	get := func(what string, args ...string) ([]byte, error) {
		var out strings.Builder
		all := append([]string{"--kubeconfig", kluster.KubeconfigPath(c.Root), "--context", c.Context(), "get", what}, args...)
		if err := c.Exec.Run(ctx, c.Root, &out, "kubectl", append(all, "--output", "json")...); err != nil {
			return nil, fmt.Errorf("kubectl get %s of the cluster %s failed: %w", what, c.Name, err)
		}
		return []byte(out.String()), nil
	}
	data, err := get("nodes")
	if err != nil {
		return nil, nil, err
	}
	nodes, err := parseNodes(data)
	if err != nil {
		return nil, nil, err
	}
	if data, err = get("pods", "--all-namespaces"); err != nil {
		return nil, nil, err
	}
	namespaces, err := parsePods(data)
	if err != nil {
		return nil, nil, err
	}
	return nodes, namespaces, nil
}

// KlusterNode is one node of the cluster, as kubectl get nodes reports it.
type KlusterNode struct {
	Name string `json:"name"`
	// Ready is whether its Ready condition is True.
	Ready bool `json:"ready"`
	// Roles are its node-role.kubernetes.io labels, such as control-plane.
	Roles []string `json:"roles"`
	// Version is its kubelet's version.
	Version string `json:"version,omitempty"`
}

// KlusterPod is one pod of a namespace, as kubectl get pods reports it.
type KlusterPod struct {
	Name string `json:"name"`
	// Phase is its phase: Pending, Running, Succeeded, Failed, or Unknown.
	Phase string `json:"phase"`
	// Ready and Containers are how many of its containers are ready, of how
	// many.
	Ready      int `json:"ready"`
	Containers int `json:"containers"`
	// Restarts is its containers' restarts, summed.
	Restarts int `json:"restarts"`
}

// KlusterNamespace is one namespace's pods, by name.
type KlusterNamespace struct {
	Namespace string       `json:"namespace"`
	Pods      []KlusterPod `json:"pods"`
}

// parseNodes reads kubectl get nodes --output json.
func parseNodes(data []byte) ([]KlusterNode, error) {
	var list struct {
		Items []struct {
			Metadata struct {
				Name   string            `json:"name"`
				Labels map[string]string `json:"labels"`
			} `json:"metadata"`
			Status struct {
				Conditions []struct {
					Type   string `json:"type"`
					Status string `json:"status"`
				} `json:"conditions"`
				NodeInfo struct {
					KubeletVersion string `json:"kubeletVersion"`
				} `json:"nodeInfo"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("read kubectl get nodes' JSON: %w", err)
	}
	out := make([]KlusterNode, 0, len(list.Items))
	for _, it := range list.Items {
		n := KlusterNode{Name: it.Metadata.Name, Roles: []string{}, Version: it.Status.NodeInfo.KubeletVersion}
		for _, c := range it.Status.Conditions {
			if c.Type == "Ready" {
				n.Ready = c.Status == "True"
			}
		}
		for label := range it.Metadata.Labels {
			if role, ok := strings.CutPrefix(label, "node-role.kubernetes.io/"); ok && role != "" {
				n.Roles = append(n.Roles, role)
			}
		}
		sort.Strings(n.Roles)
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// parsePods reads kubectl get pods --all-namespaces --output json into each
// namespace's pods, namespaces and pods by name.
func parsePods(data []byte) ([]KlusterNamespace, error) {
	var list struct {
		Items []struct {
			Metadata struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
			} `json:"metadata"`
			Spec struct {
				Containers []json.RawMessage `json:"containers"`
			} `json:"spec"`
			Status struct {
				Phase             string `json:"phase"`
				ContainerStatuses []struct {
					Ready        bool `json:"ready"`
					RestartCount int  `json:"restartCount"`
				} `json:"containerStatuses"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("read kubectl get pods' JSON: %w", err)
	}
	byNS := map[string][]KlusterPod{}
	for _, it := range list.Items {
		pod := KlusterPod{Name: it.Metadata.Name, Phase: it.Status.Phase, Containers: len(it.Spec.Containers)}
		for _, c := range it.Status.ContainerStatuses {
			if c.Ready {
				pod.Ready++
			}
			pod.Restarts += c.RestartCount
		}
		byNS[it.Metadata.Namespace] = append(byNS[it.Metadata.Namespace], pod)
	}
	out := make([]KlusterNamespace, 0, len(byNS))
	for ns, pods := range byNS {
		sort.Slice(pods, func(i, j int) bool { return pods[i].Name < pods[j].Name })
		out = append(out, KlusterNamespace{Namespace: ns, Pods: pods})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Namespace < out[j].Namespace })
	return out, nil
}

// parseServices reads kubectl get services --output json: each service's
// namespace, name, and ports.
func parseServices(data []byte) ([]KlusterService, error) {
	var list struct {
		Items []struct {
			Metadata struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
			} `json:"metadata"`
			Spec struct {
				Ports []KlusterPort `json:"ports"`
			} `json:"spec"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("read kubectl get services' JSON: %w", err)
	}
	out := make([]KlusterService, 0, len(list.Items))
	for _, it := range list.Items {
		ports := it.Spec.Ports
		if ports == nil {
			ports = []KlusterPort{}
		}
		out = append(out, KlusterService{Namespace: it.Metadata.Namespace, Name: it.Metadata.Name, Ports: ports})
	}
	return out, nil
}

// OpenKluster is the cluster m's kluster: block names, run from root, the
// project's main checkout, with this host's kluster; kluster.ErrNoBlock when
// m has no block.
func OpenKluster(root string, m manifest.Manifest) (KlusterCluster, error) {
	c, err := kluster.New(root, m, kluster.System{})
	if err != nil {
		return nil, err
	}
	return systemCluster{c}, nil
}

// openKluster opens a project's cluster for the kluster methods; tests
// replace it.
var openKluster = OpenKluster

// KlusterJob is one kluster up or down flai serve ran, or runs, for a
// project, as kluster.status, kluster.up, and kluster.down answer it.
type KlusterJob struct {
	// Action is up or down, or deploy, teardown, or promote.
	Action string `json:"action"`
	// Cluster is the cluster's name.
	Cluster string `json:"cluster"`
	// Story is the story a deploy or a teardown is of; absent otherwise.
	Story string `json:"story,omitempty"`
	// Namespace is the namespace a deploy, a teardown, or a promotion acts
	// on; absent for an up or a down.
	Namespace string `json:"namespace,omitempty"`
	// StartedAt is when it started, in RFC 3339, UTC.
	StartedAt string `json:"started_at"`
	// EndedAt is when it ended; absent while it runs.
	EndedAt string `json:"ended_at,omitempty"`
	// Outcome is done or failed once it ended; absent while it runs.
	Outcome string `json:"outcome,omitempty"`
	// Error is why it failed, kluster's or flai's own sentence.
	Error string `json:"error,omitempty"`
	// Log is the file kluster's output goes to, from the project's root: for
	// a deploy, a teardown, or a promotion, its progress lines.
	Log string `json:"log"`
	// Logs is the folder each step's own log goes to, from the project's
	// root, for a deploy, a teardown, or a promotion.
	Logs string `json:"logs,omitempty"`
	// LogTail is the end of that file, at most 4 KB, as kluster.status reads
	// it; absent from the writes' answers.
	LogTail string `json:"log_tail,omitempty"`
}

// KlusterStatus is what kluster.status answers.
type KlusterStatus struct {
	// Enabled is whether the kluster host action is on for the project.
	Enabled bool `json:"enabled"`
	// Enable is what the operator runs on the host to turn it on.
	Enable string `json:"enable"`
	// Block is whether the project's manifest has a kluster: block.
	Block bool `json:"block"`
	// NoBlock is flai's sentence naming the block to add, when Block is false.
	NoBlock string `json:"no_block,omitempty"`
	// Cluster is the cluster: what its config names and, when kluster status
	// answered, whether it exists, whether it runs, and its age. Absent when
	// there is no block or its config cannot be read.
	Cluster *kluster.Status `json:"cluster,omitempty"`
	// StatusError is why the cluster could not be read: its config, or
	// kluster status, or kluster missing from PATH.
	StatusError string `json:"status_error,omitempty"`
	// Running is the up or down that runs now; absent when none runs.
	Running *KlusterJob `json:"running,omitempty"`
	// Last is the last up or down that ended since flai serve started.
	Last *KlusterJob `json:"last,omitempty"`

	// What setup still lacks (S-0586), so the Klusters page can lead the
	// operator through it.

	// Settings are the kluster: block's keys, as flai manifest set writes
	// them, each with its value in the manifest and its default; listed with
	// no block too, since setting kluster.config adds one.
	Settings []manifest.SettingValue `json:"settings"`
	// SettingsOn is whether the settings host action is on for the project:
	// the block's writes and the config file's go through it.
	SettingsOn bool `json:"settings_on"`
	// SettingsEnable is what the operator runs on the host to turn it on.
	SettingsEnable string `json:"settings_enable"`
	// Config is the config file the block names, from the repository root;
	// absent with no block.
	Config string `json:"config,omitempty"`
	// ConfigFile is what that file names, as kluster reads it; absent with no
	// block or no config named.
	ConfigFile *KlusterConfigFile `json:"config_file,omitempty"`
	// Findings are what flai check finds wrong with the block, one sentence
	// each beginning with its key.
	Findings []string `json:"findings"`
	// Deployable is whether the block names a deploy command: without one the
	// cluster comes up and goes down, and flai deploys nothing.
	Deployable bool `json:"deployable"`
	// Tools are the programs the project's kluster needs on the host, kluster,
	// docker, and kubectl, each found on PATH or not, with how to install it.
	Tools []KlusterTool `json:"tools"`
}

// KlusterConfigFile is what the kluster config file names, read as kluster
// reads it: the cluster's name, its provider, its profile, and its addons.
type KlusterConfigFile struct {
	// Exists is whether the file is there.
	Exists   bool   `json:"exists"`
	Name     string `json:"name,omitempty"`
	Provider string `json:"provider,omitempty"`
	// Profile is the profile the file names; empty when it names none, and
	// kluster then installs DefaultProfile.
	Profile string `json:"profile,omitempty"`
	// DefaultProfile is the profile kluster up installs when the file names
	// none.
	DefaultProfile string `json:"default_profile"`
	// Profiles are the profiles kluster v1.3.1 offers.
	Profiles []string `json:"profiles"`
	// Addons are the opt-in addons the file names.
	Addons []string `json:"addons"`
	// Error is why the file could not be read.
	Error string `json:"error,omitempty"`
}

// klusterProfiles are the profiles kluster v1.3.1 offers, its default first;
// none installs nothing.
var klusterProfiles = []string{"spire", "signet", "authstar"}

// KlusterTool is one program the project's kluster needs on the host.
type KlusterTool struct {
	Name string `json:"name"`
	// Found is whether it is on the host's PATH, and Path where.
	Found bool   `json:"found"`
	Path  string `json:"path,omitempty"`
	// Need says what flai needs it for.
	Need string `json:"need"`
	// Install is the command the operator runs on the host to install it;
	// absent when only its documentation says how.
	Install string `json:"install,omitempty"`
	// Docs is where its installation is described.
	Docs string `json:"docs"`
}

// klusterTools are the programs a project's kluster needs, with how to
// install each. flai installs none: each needs the operator on the host,
// Docker a daemon and root, kubectl sudo through kluster setup on Linux.
var klusterTools = []KlusterTool{
	{Name: kluster.Binary, Need: "brings the cluster up and down", Install: "curl -fsSL https://raw.githubusercontent.com/bytepunx/kluster/main/install.sh | bash", Docs: "https://github.com/bytepunx/kluster#install"},
	{Name: "docker", Need: "runs the cluster's nodes and builds and loads the project's images", Docs: "https://docs.docker.com/engine/install/"},
	{Name: "kubectl", Need: "lists the cluster's services, nodes, and pods, and deletes a story's namespace", Install: "kluster setup", Docs: "https://kubernetes.io/docs/tasks/tools/"},
}

// klusterLookPath finds a program on the host's PATH; tests replace it.
var klusterLookPath = kluster.System{}.LookPath

// hostTools is each of klusterTools, found on PATH or not.
func hostTools() []KlusterTool {
	out := make([]KlusterTool, 0, len(klusterTools))
	for _, t := range klusterTools {
		if path, err := klusterLookPath(t.Name); err == nil {
			t.Found, t.Path = true, path
		}
		out = append(out, t)
	}
	return out
}

// readKlusterConfigFile reads the kluster config file cfg names in root.
func readKlusterConfigFile(root, cfg string) *KlusterConfigFile {
	out := &KlusterConfigFile{DefaultProfile: klusterProfiles[0], Profiles: klusterProfiles, Addons: []string{}}
	clean := filepath.Clean(filepath.FromSlash(strings.TrimSpace(cfg)))
	if !filepath.IsLocal(clean) {
		out.Error = fmt.Sprintf("kluster.config %q is not a path inside the repository", cfg)
		return out
	}
	data, err := os.ReadFile(filepath.Join(root, clean))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return out
	case err != nil:
		out.Error = klusterRelative(root, err.Error())
		return out
	}
	out.Exists = true
	var f struct {
		Name     string   `yaml:"name"`
		Provider string   `yaml:"provider"`
		Profile  string   `yaml:"profile"`
		Addons   []string `yaml:"addons"`
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		out.Error = fmt.Sprintf("read the kluster config %s: %s", filepath.ToSlash(clean), strings.SplitN(err.Error(), "\n", 2)[0])
		return out
	}
	out.Name, out.Provider, out.Profile = strings.TrimSpace(f.Name), strings.TrimSpace(f.Provider), strings.TrimSpace(f.Profile)
	if out.Provider == "" {
		out.Provider = manifest.DefaultKlusterProvider
	}
	if f.Addons != nil {
		out.Addons = f.Addons
	}
	return out
}

// klusterDeployable is whether m's kluster: block names a deploy command,
// as flai serve's kluster pass reads it.
func klusterDeployable(m manifest.Manifest) bool {
	return m.Kluster != nil && len(m.Kluster.Deploy) > 0 && strings.TrimSpace(m.Kluster.Deploy[0]) != ""
}

// klusterSettings are the kluster: block's keys of m's setting values.
func klusterSettings(m manifest.Manifest) []manifest.SettingValue {
	out := []manifest.SettingValue{}
	for _, v := range m.SettingValues() {
		if strings.HasPrefix(v.Key, "kluster.") {
			out = append(out, v)
		}
	}
	return out
}

// KlusterJobsOptions configure NewKlusterJobs.
type KlusterJobsOptions struct {
	// Now is the clock; nil is time.Now.
	Now func() time.Time
	// Logger takes a line as each job ends; nil logs nothing.
	Logger *slog.Logger
}

// KlusterJobs runs each project's kluster up and kluster down in the
// background, one per project at a time, and keeps the running one and the
// last one to end. The zero value is not usable: make one with
// NewKlusterJobs.
type KlusterJobs struct {
	ctx     context.Context
	now     func() time.Time
	logger  *slog.Logger
	mu      sync.Mutex
	running map[string]KlusterJob // by project root
	last    map[string]KlusterJob // the last up or down
	// lastDeploy is the last deploy, teardown, or promotion.
	lastDeploy map[string]KlusterJob
	// forwards are the port-forwards flai serve runs (S-0586).
	forwards klusterForwards
	wg       sync.WaitGroup
}

// NewKlusterJobs is a KlusterJobs whose jobs end, failed, when ctx ends.
func NewKlusterJobs(ctx context.Context, o KlusterJobsOptions) *KlusterJobs {
	if o.Now == nil {
		o.Now = time.Now
	}
	return &KlusterJobs{ctx: ctx, now: o.Now, logger: o.Logger, running: map[string]KlusterJob{}, last: map[string]KlusterJob{}, lastDeploy: map[string]KlusterJob{}}
}

// KlusterRunningError is Start's refusal of a job while Job runs for the
// project.
type KlusterRunningError struct{ Job KlusterJob }

// Error says which job runs, since when, and what to do.
func (e *KlusterRunningError) Error() string {
	return fmt.Sprintf("kluster %s of the cluster %s runs since %s; wait for it to end, as kluster.status says, then ask again", e.Job.Action, e.Job.Cluster, e.Job.StartedAt)
}

// klusterLog is the file a job's output goes to, from the project's root.
func klusterLog(action string) string {
	return filepath.ToSlash(filepath.Join(".flai-cache", "kluster", action+".log"))
}

// Start starts action, up or down, of c for the project at root in the
// background, within timeout, kluster's output written to the job's log, and
// answers the job at once. While another job runs for the project it is
// refused with a *KlusterRunningError.
func (k *KlusterJobs) Start(root, action string, c KlusterCluster, timeout time.Duration) (KlusterJob, error) {
	return k.StartJob(root, KlusterJob{Action: action, Cluster: c.Named().Name}, func(ctx context.Context, out io.Writer) error {
		if action == KlusterDown {
			return c.Down(ctx, out)
		}
		return c.Up(ctx, out)
	}, timeout)
}

// StartJob starts job, whose Action, Cluster, and for a deploy, a teardown,
// or a promotion Story and Namespace are set, for the project at root in the
// background: run runs within timeout with its output to the job's log, and
// the job, its start and log filled in, is answered at once. While another
// job runs for the project it is refused with a *KlusterRunningError.
func (k *KlusterJobs) StartJob(root string, job KlusterJob, run func(ctx context.Context, out io.Writer) error, timeout time.Duration) (KlusterJob, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if r, ok := k.running[root]; ok {
		return KlusterJob{}, &KlusterRunningError{Job: r}
	}
	job.StartedAt, job.Log = k.now().UTC().Format(time.RFC3339), klusterLog(job.Action)
	if job.Namespace != "" {
		job.Logs = klusterRel(root, kluster.LogDir(root, job.Namespace))
	}
	path := filepath.Join(root, filepath.FromSlash(job.Log))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return KlusterJob{}, fmt.Errorf("make the folder for kluster %s's log of the cluster %s: %w", job.Action, job.Cluster, err)
	}
	f, err := os.Create(path)
	if err != nil {
		return KlusterJob{}, fmt.Errorf("open kluster %s's log of the cluster %s: %w", job.Action, job.Cluster, err)
	}
	k.running[root] = job
	k.wg.Add(1)
	go k.run(root, job, run, f, timeout)
	return job, nil
}

// run runs job with run, its output to f, and records how it ended.
func (k *KlusterJobs) run(root string, job KlusterJob, run func(context.Context, io.Writer) error, f *os.File, timeout time.Duration) {
	defer k.wg.Done()
	ctx, cancel := context.WithTimeout(k.ctx, timeout)
	defer cancel()
	err := run(ctx, f)
	if cerr := f.Close(); err == nil && cerr != nil {
		err = fmt.Errorf("close kluster %s's log of the cluster %s: %w", job.Action, job.Cluster, cerr)
	}
	job.EndedAt, job.Outcome = k.now().UTC().Format(time.RFC3339), "done"
	if err != nil {
		job.Outcome, job.Error = "failed", klusterRelative(root, err.Error())
	}
	k.mu.Lock()
	delete(k.running, root)
	if deploysTo(job.Action) {
		k.lastDeploy[root] = job
	} else {
		k.last[root] = job
	}
	k.mu.Unlock()
	if k.logger != nil {
		k.logger.Info("kluster job ended", "component", "hostapi", "action", job.Action, "cluster", job.Cluster, "namespace", job.Namespace, "outcome", job.Outcome, "root", root)
	}
}

// State is the job that runs for the project at root, if any, whichever it
// is, and the last up or down to end there, if any.
func (k *KlusterJobs) State(root string) (running, last *KlusterJob) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if r, ok := k.running[root]; ok {
		running = &r
	}
	if l, ok := k.last[root]; ok {
		last = &l
	}
	return running, last
}

// DeployState is the deploy, teardown, or promotion that runs for the
// project at root, if any, and the last of them to end there, if any.
func (k *KlusterJobs) DeployState(root string) (running, last *KlusterJob) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if r, ok := k.running[root]; ok && deploysTo(r.Action) {
		running = &r
	}
	if l, ok := k.lastDeploy[root]; ok {
		last = &l
	}
	return running, last
}

// Wait waits until every job has ended.
func (k *KlusterJobs) Wait() { k.wg.Wait() }

// withTail is job with the end of its log, read from root; nil stays nil.
func withTail(root string, job *KlusterJob) *KlusterJob {
	if job == nil {
		return nil
	}
	job.LogTail = tail(filepath.Join(root, filepath.FromSlash(job.Log)), klusterLogTail)
	return job
}

// tail is the last n bytes of the file at path, from the first line that
// starts within them; "" when it cannot be read.
func tail(path string, n int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return ""
	}
	from := max(st.Size()-n, 0)
	buf := make([]byte, st.Size()-from)
	if _, err := f.ReadAt(buf, from); err != nil && !errors.Is(err, io.EOF) {
		return ""
	}
	s := string(buf)
	if from > 0 {
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		}
	}
	return s
}

// klusterRelative is msg with the project's root left out of the paths it
// names, as hostRelative does, and the root itself, which kluster's errors
// name as where it ran, said as the project's main checkout.
func klusterRelative(root, msg string) string {
	return strings.ReplaceAll(hostRelative(root, msg), root, "the project's main checkout")
}

// noKlusterJobs refuses an up or a down asked of a flai that runs no kluster
// jobs.
func noKlusterJobs() *channel.Error {
	return &channel.Error{Code: Rule, Message: "this flai runs no kluster jobs: " + notServe + " and runs them"}
}

// projectManifest is the project's manifest, or the failure to read it.
func projectManifest(p channel.Project) (manifest.Manifest, *channel.Error) {
	m, err := manifest.Load(filepath.Join(p.Root, manifest.File))
	if err != nil {
		return manifest.Manifest{}, failed(fmt.Errorf("cannot read the project's manifest to find its kluster: block: %s", hostRelative(p.Root, err.Error())))
	}
	return m, nil
}

// klusterStatus answers kluster.status: the host action, the block, the
// cluster as kluster status reports it, and the running and last jobs.
func klusterStatus(ctx context.Context, host Host, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
	out := KlusterStatus{Enabled: host.enabled(ActionKluster, p.Root), Enable: EnableCommand(ActionKluster),
		SettingsOn: host.enabled(ActionSettings, p.Root), SettingsEnable: EnableCommand(ActionSettings), Findings: []string{}, Tools: hostTools()}
	if host.Kluster != nil {
		running, last := host.Kluster.State(p.Root)
		out.Running, out.Last = withTail(p.Root, running), withTail(p.Root, last)
	}
	m, e := projectManifest(p)
	if e != nil {
		return nil, e
	}
	out.Settings = klusterSettings(m)
	if m.Kluster == nil {
		out.NoBlock = kluster.ErrNoBlock.Error()
		return out, nil
	}
	out.Block = true
	out.Deployable = klusterDeployable(m)
	if errs := m.KlusterErrors(os.DirFS(p.Root)); len(errs) > 0 {
		out.Findings = errs
	}
	if cfg := strings.TrimSpace(m.Kluster.Config); cfg != "" {
		out.Config = filepath.ToSlash(filepath.Clean(cfg))
		out.ConfigFile = readKlusterConfigFile(p.Root, cfg)
	}
	c, err := openKluster(p.Root, m)
	if err != nil {
		out.StatusError = klusterRelative(p.Root, err.Error())
		return out, nil
	}
	named := c.Named()
	out.Cluster = &named
	s, err := c.Status(ctx)
	if err != nil {
		out.StatusError = klusterRelative(p.Root, err.Error())
		return out, nil
	}
	out.Cluster = &s
	return out, nil
}

// KlusterWorkloads is what kluster.workloads answers: the cluster's nodes
// and each namespace's pods, or why they could not be read.
type KlusterWorkloads struct {
	// Block and NoBlock are as kluster.status answers them.
	Block   bool   `json:"block"`
	NoBlock string `json:"no_block,omitempty"`
	// Cluster and Context are the cluster's name and kube context.
	Cluster string `json:"cluster,omitempty"`
	Context string `json:"context,omitempty"`
	// Nodes are its nodes, by name.
	Nodes []KlusterNode `json:"nodes"`
	// Namespaces are its namespaces' pods, namespaces and pods by name.
	Namespaces []KlusterNamespace `json:"namespaces"`
	// WorkloadsError says why they could not be read: the config, no
	// kubeconfig yet, kubectl missing, or kubectl's failure.
	WorkloadsError string `json:"workloads_error,omitempty"`
}

// klusterWorkloadsTimeout bounds the kubectl calls kluster.workloads makes.
const klusterWorkloadsTimeout = 10 * time.Second

// klusterWorkloads answers kluster.workloads: the cluster's nodes and pods,
// read with kubectl only once flai has written the cluster's kubeconfig.
func klusterWorkloads(ctx context.Context, _ Host, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
	out := KlusterWorkloads{Nodes: []KlusterNode{}, Namespaces: []KlusterNamespace{}}
	m, e := projectManifest(p)
	if e != nil {
		return nil, e
	}
	if m.Kluster == nil {
		out.NoBlock = kluster.ErrNoBlock.Error()
		return out, nil
	}
	out.Block = true
	c, err := openKluster(p.Root, m)
	if err != nil {
		out.WorkloadsError = klusterRelative(p.Root, err.Error())
		return out, nil
	}
	named := c.Named()
	out.Cluster, out.Context = named.Name, named.Context
	if _, err := os.Stat(kluster.KubeconfigPath(p.Root)); err != nil {
		out.WorkloadsError = fmt.Sprintf("the cluster %s has no kubeconfig at .flai-cache/kluster/kubeconfig yet; bring it up on this page", named.Name)
		return out, nil
	}
	wctx, cancel := context.WithTimeout(ctx, klusterWorkloadsTimeout)
	defer cancel()
	nodes, namespaces, err := c.Workloads(wctx)
	if err != nil {
		out.WorkloadsError = klusterRelative(p.Root, err.Error())
		return out, nil
	}
	if nodes != nil {
		out.Nodes = nodes
	}
	if namespaces != nil {
		out.Namespaces = namespaces
	}
	return out, nil
}

// klusterStart is the do of kluster.up and kluster.down: the project's
// cluster, then its job started, refused when the block is missing, its
// config cannot be read, or a job runs.
func klusterStart(action string) func(context.Context, Host, channel.Project, json.RawMessage) (any, *channel.Error) {
	return func(_ context.Context, host Host, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
		if host.Kluster == nil {
			return nil, noKlusterJobs()
		}
		m, e := projectManifest(p)
		if e != nil {
			return nil, e
		}
		if m.Kluster == nil {
			return nil, &channel.Error{Code: Rule, Message: kluster.ErrNoBlock.Error()}
		}
		// a config that cannot be read is the operator's to fix, as flai
		// kluster up says
		c, err := openKluster(p.Root, m)
		if err != nil {
			return nil, &channel.Error{Code: Rule, Message: klusterRelative(p.Root, err.Error())}
		}
		job, err := host.Kluster.Start(p.Root, action, c, m.KlusterTimeout())
		var running *KlusterRunningError
		switch {
		case errors.As(err, &running):
			return nil, &channel.Error{Code: Rule, Message: running.Error()}
		case err != nil:
			return nil, failed(errors.New(klusterRelative(p.Root, err.Error())))
		}
		return written(job)
	}
}

// describeKlusterJob says for the journal which job was started, and where
// its output goes.
func describeKlusterJob(res any, err *channel.Error) (outcome, detail string) {
	if err != nil {
		return "failed", err.Message
	}
	w, _ := res.(Written)
	var j KlusterJob
	_ = json.Unmarshal(w.Data, &j)
	if j.Namespace != "" {
		what := "the namespace " + j.Namespace
		if j.Story != "" {
			what = j.Story + " in the namespace " + j.Namespace
		}
		return "done", fmt.Sprintf("started kluster %s of %s in the cluster %s, its progress in %s and its steps' logs in %s", j.Action, what, j.Cluster, j.Log, j.Logs)
	}
	return "done", fmt.Sprintf("started kluster %s of the cluster %s, its output in %s", j.Action, j.Cluster, j.Log)
}

// KlusterPort is one port of a service, as kubectl reports it.
type KlusterPort struct {
	Name     string `json:"name,omitempty"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol,omitempty"`
}

// KlusterService is one service of a namespace: its name, the host it
// answers on inside the cluster, its ports, and the command that forwards
// them to the host for a demo.
type KlusterService struct {
	// Namespace is the service's namespace; left out of kluster.deployments,
	// which lists services under their namespace.
	Namespace string `json:"namespace,omitempty"`
	Name      string `json:"name"`
	// Host is the name the service answers on inside the cluster,
	// <name>.<namespace>.svc.cluster.local.
	Host  string        `json:"host,omitempty"`
	Ports []KlusterPort `json:"ports"`
	// PortForward is the command, run in the project's main checkout, that
	// forwards each of its ports to the same port on the host.
	PortForward string `json:"port_forward,omitempty"`
}

// KlusterAccess is how to reach a namespace for a demo: through a
// port-forward, as ADR-0254 decides until a project gives each namespace a
// host of its own. Its commands are run in the project's main checkout,
// where kubeconfig is.
type KlusterAccess struct {
	// Kubeconfig is flai's kubeconfig of the cluster, from the project's root.
	Kubeconfig string `json:"kubeconfig"`
	// Context is the cluster's kube context.
	Context string `json:"context"`
	// Namespace is the namespace to reach.
	Namespace string `json:"namespace"`
	// List is the command that lists the namespace's services.
	List string `json:"list"`
	// Services are the namespace's services, each with its port-forward.
	Services []KlusterService `json:"services"`
	// ServicesError says why the services could not be read.
	ServicesError string `json:"services_error,omitempty"`
	// ServicesActions are the steps ServicesError names, served for the
	// project (ADR-0402 § 1): Start the cluster, kluster.up, while the
	// cluster has no kubeconfig (S-1035, inventory row B30); none otherwise.
	ServicesActions []ServedAction `json:"services_actions,omitempty"`
	// Forwards are the port-forwards flai serve runs, or ran, into the
	// namespace, each on a port of the host bound to 0.0.0.0 (S-0586).
	Forwards []KlusterForward `json:"forwards"`
}

// KlusterStep is one step of a deployment, its log from the project's root
// with the end of it.
type KlusterStep struct {
	kluster.Step
	// LogTail is the end of the step's log, at most 4 KB, cut to whole lines.
	LogTail string `json:"log_tail,omitempty"`
}

// KlusterDeployment is one namespace's deployment as kluster.deployments
// answers it: its record, with its paths from the project's root, and what
// the dashboard needs beside it.
type KlusterDeployment struct {
	kluster.Deployment
	// Checkout, Error, and Steps stand in for the record's, with the project's
	// root left out of their paths.
	Checkout string        `json:"checkout"`
	Error    string        `json:"error,omitempty"`
	Steps    []KlusterStep `json:"steps"`
	// ChecksLogTail is the end of the last checks run's log, at most 4 KB,
	// cut to whole lines; empty with no run or no log to read.
	ChecksLogTail string `json:"checks_log_tail,omitempty"`
	// Title and Status are the story's, for a story's namespace.
	Title  string `json:"title,omitempty"`
	Status string `json:"status,omitempty"`
	// Access is how to reach the namespace for a demo.
	Access KlusterAccess `json:"access"`
}

// KlusterReview is a story in review with no deployment recorded.
type KlusterReview struct {
	Story     string `json:"story"`
	Title     string `json:"title"`
	Head      string `json:"head,omitempty"`
	HeadError string `json:"head_error,omitempty"`
}

// KlusterUndeployed is a story in progress or in review with no deployment
// recorded, with its column (S-0663).
type KlusterUndeployed struct {
	KlusterReview
	Column string `json:"column"`
}

// KlusterDeployments is what kluster.deployments answers.
type KlusterDeployments struct {
	// Enabled, Enable, Block, and NoBlock are as kluster.status answers them.
	Enabled bool   `json:"enabled"`
	Enable  string `json:"enable"`
	Block   bool   `json:"block"`
	NoBlock string `json:"no_block,omitempty"`
	// StatusError is why the block's config could not be read.
	StatusError string `json:"status_error,omitempty"`
	// Cluster is the cluster's name, and DefaultNamespace the namespace
	// main is promoted into.
	Cluster          string `json:"cluster,omitempty"`
	DefaultNamespace string `json:"default_namespace,omitempty"`
	// Deployments are the namespaces' records, the default namespace's first,
	// then the stories' by number, as kluster.List lists them. Head is the
	// story branch's head now, or main's for the default namespace, and
	// AtHead whether the record's commit is it.
	Deployments []KlusterDeployment `json:"deployments"`
	// Review are the stories in review with no deployment recorded, as an
	// older dashboard reads them.
	Review []KlusterReview `json:"review"`
	// Undeployed are the stories in progress or in review with no deployment
	// recorded, in ID order (S-0663).
	Undeployed []KlusterUndeployed `json:"undeployed"`
	// Live is how many stories in progress hold a namespace that counts,
	// Holding which, against Limit, kluster.agent_namespaces (0 with no
	// block), judged by the project's workflow (ADR-0349 §3); Refusals are
	// the deploy requests refused for the limit, newest first (S-0663).
	Live    int      `json:"live"`
	Holding []string `json:"holding"`
	// Kept are the stories in progress whose namespace is kept from review
	// and does not count against Limit, by their number: each last entered
	// its active state from a waiting one after its namespace was first
	// deployed (ADR-0349 §3). None is an empty list.
	Kept     []string          `json:"kept"`
	Limit    int               `json:"limit"`
	Refusals []kluster.Refusal `json:"refusals"`
	// Running is the deploy, teardown, or promotion that runs now, whoever
	// started it; its log only when this flai serve did.
	Running *KlusterJob `json:"running,omitempty"`
	// Last is the last deploy, teardown, or promotion this flai serve ran.
	Last *KlusterJob `json:"last,omitempty"`
}

// klusterGit is the git the kluster methods resolve heads with; tests
// replace it.
var klusterGit = func() execx.Runner { return execx.System{} }

// klusterBound is m with the kluster.timeout a story's deploy or teardown at
// commit in dir runs within: that of system-flow.yaml at commit, whose
// kluster: block the job runs with whole (S-0890, TH-1382), so that the
// job's bound is never shorter than its own. It is m when that manifest
// cannot be read, as the job then runs with main's block or refuses.
func klusterBound(ctx context.Context, m manifest.Manifest, dir, commit string) manifest.Manifest {
	out, err := execx.Timed(ctx, klusterGit()).Run(dir, "git", "show", commit+":system-flow.yaml")
	if err != nil {
		return m
	}
	bm, _, err := manifest.ReadKluster([]byte(out))
	if err != nil || bm.Kluster == nil {
		return m
	}
	return bm
}

// klusterHead resolves rev to a commit in dir with git.
func klusterHead(ctx context.Context, dir, rev string) (string, error) {
	out, err := execx.Timed(ctx, klusterGit()).Run(dir, "git", "rev-parse", "--verify", "--quiet", rev+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("git rev-parse %s: %w", rev, err)
	}
	return strings.TrimSpace(out), nil
}

// klusterMainBranch is the project's main branch; tests replace it.
var klusterMainBranch = func(ctx context.Context, root string) (string, error) {
	return storygit.MainBranch(execx.Timed(ctx, execx.System{}), root)
}

// klusterServicesTimeout bounds the kubectl call kluster.deployments makes.
const klusterServicesTimeout = 10 * time.Second

// klusterRel is path from root, in slashes, or path with root left out
// when it is not under root.
func klusterRel(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return klusterRelative(root, path)
}

// accessCommands are the kubectl arguments every command of a namespace's
// access starts with, from the project's main checkout.
func accessCommands(context, ns string) string {
	return fmt.Sprintf("kubectl --kubeconfig %s --context %s --namespace %s", filepath.ToSlash(filepath.Join(".flai-cache", "kluster", "kubeconfig")), context, ns)
}

// klusterAccess is how to reach ns for a demo, with the services listed
// in services, or servicesErr.
func klusterAccess(context, ns string, services []KlusterService, servicesErr string) KlusterAccess {
	base := accessCommands(context, ns)
	a := KlusterAccess{Kubeconfig: filepath.ToSlash(filepath.Join(".flai-cache", "kluster", "kubeconfig")), Context: context, Namespace: ns, List: base + " get services", Services: []KlusterService{}, ServicesError: servicesErr, Forwards: []KlusterForward{}}
	for _, s := range services {
		if s.Namespace != ns {
			continue
		}
		s.Namespace = ""
		s.Host = s.Name + "." + ns + ".svc.cluster.local"
		if len(s.Ports) > 0 {
			pairs := make([]string, 0, len(s.Ports))
			for _, p := range s.Ports {
				pairs = append(pairs, fmt.Sprintf("%d:%d", p.Port, p.Port))
			}
			s.PortForward = base + " port-forward service/" + s.Name + " " + strings.Join(pairs, " ")
		}
		a.Services = append(a.Services, s)
	}
	return a
}

// klusterDeployments answers kluster.deployments: each namespace's record,
// the stories in progress or in review with none, the count against
// kluster.agent_namespaces, the stories kept from review and not counted
// (ADR-0349), and the deploy that runs.
func klusterDeployments(ctx context.Context, host Host, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
	out := KlusterDeployments{Enabled: host.enabled(ActionKluster, p.Root), Enable: EnableCommand(ActionKluster), Deployments: []KlusterDeployment{}, Review: []KlusterReview{},
		Undeployed: []KlusterUndeployed{}, Holding: []string{}, Kept: []string{}, Refusals: []kluster.Refusal{}}
	if host.Kluster != nil {
		running, last := host.Kluster.DeployState(p.Root)
		out.Running, out.Last = withTail(p.Root, running), withTail(p.Root, last)
	}
	m, e := projectManifest(p)
	if e != nil {
		return nil, e
	}
	out.Limit = m.KlusterAgentNamespaces()
	repo, err := openRepo(p.Root)
	if err != nil {
		return nil, failed(fmt.Errorf("cannot read the project's work items to list its deployments: %s", hostRelative(p.Root, err.Error())))
	}
	open, err := openStories(repo)
	if err != nil {
		return nil, failed(fmt.Errorf("cannot list the stories in progress and in review: %s", hostRelative(p.Root, err.Error())))
	}
	if m.Kluster == nil {
		out.NoBlock = kluster.ErrNoBlock.Error()
		out.Review, out.Undeployed = undeployedRows(ctx, p.Root, repo.Flow(), open, nil)
		return out, nil
	}
	out.Block = true
	out.DefaultNamespace = m.KlusterNamespace()
	c, err := openKluster(p.Root, m)
	if err != nil {
		out.StatusError = klusterRelative(p.Root, err.Error())
		out.Review, out.Undeployed = undeployedRows(ctx, p.Root, repo.Flow(), open, nil)
		return out, nil
	}
	named := c.Named()
	out.Cluster = named.Name
	if out.Running == nil {
		if j, ok := kluster.Running(p.Root); ok {
			out.Running = &KlusterJob{Action: j.Kind, Cluster: named.Name, Story: j.Story, Namespace: j.Namespace, StartedAt: j.StartedAt.UTC().Format(time.RFC3339)}
		}
	}
	flow := repo.Flow()
	listing, err := kluster.List(p.Root, kluster.ListOptions{DefaultNamespace: out.DefaultNamespace, Limit: out.Limit, Column: storyColumn(repo),
		Transitions: storyTransitions(repo), Workflow: &flow, Git: execx.Timed(ctx, klusterGit())})
	if err != nil {
		return nil, failed(errors.New(klusterRelative(p.Root, err.Error())))
	}
	list := listing.Deployments
	out.Live, out.Limit = listing.Live, listing.Limit
	if listing.Holding != nil {
		out.Holding = listing.Holding
	}
	if listing.Kept != nil {
		out.Kept = listing.Kept
	}
	if listing.Refusals != nil {
		out.Refusals = listing.Refusals
	}
	var services []KlusterService
	servicesErr := ""
	var servicesActs []ServedAction
	if len(list) > 0 {
		if _, err := os.Stat(kluster.KubeconfigPath(p.Root)); err != nil {
			servicesErr = fmt.Sprintf("the cluster %s has no kubeconfig at .flai-cache/kluster/kubeconfig; bring it up on the Klusters page or with Start the cluster", named.Name)
			servicesActs = serveActions(host, p.Root, []actions.Action{actions.StartCluster()})
		} else {
			sctx, cancel := context.WithTimeout(ctx, klusterServicesTimeout)
			services, err = c.Services(sctx)
			cancel()
			if err != nil {
				servicesErr = klusterRelative(p.Root, err.Error())
			}
		}
	}
	deployed := map[string]bool{}
	mainHead, mainErr := "", ""
	for _, d := range list {
		checksTail := ""
		if d.ChecksLog != "" {
			checksTail = tail(d.ChecksLog, klusterLogTail)
			d.ChecksLog = klusterRel(p.Root, d.ChecksLog)
		}
		if d.Log != "" {
			d.Log = klusterRel(p.Root, d.Log)
		}
		d.HeadError = klusterRelative(p.Root, d.HeadError)
		if d.Default {
			if mainHead == "" && mainErr == "" {
				mainHead, mainErr = defaultHead(ctx, p.Root)
			}
			d.Head, d.HeadError, d.AtHead = mainHead, mainErr, mainHead != "" && mainHead == d.Commit
		}
		row := KlusterDeployment{Deployment: d, Checkout: klusterRel(p.Root, d.Checkout), Error: klusterRelative(p.Root, d.Error), Steps: make([]KlusterStep, 0, len(d.Steps)), ChecksLogTail: checksTail}
		for _, st := range d.Steps {
			step := KlusterStep{Step: st}
			if st.Log != "" {
				step.LogTail = tail(st.Log, klusterLogTail)
				step.Log = klusterRel(p.Root, st.Log)
			}
			row.Steps = append(row.Steps, step)
		}
		if d.Story != "" {
			deployed[workitem.CanonicalID(d.Story)] = true
			if it, err := repo.Get(d.Story); err == nil {
				row.Title, row.Status = it.Title, it.Status
			}
		}
		row.Access = klusterAccess(named.Context, d.Namespace, services, servicesErr)
		row.Access.ServicesActions = servicesActs
		if host.Kluster != nil {
			row.Access.Forwards = host.Kluster.Forwards(p.Root, d.Namespace)
		}
		out.Deployments = append(out.Deployments, row)
	}
	out.Review, out.Undeployed = undeployedRows(ctx, p.Root, repo.Flow(), open, deployed)
	return out, nil
}

// storyColumn is the column of a story repo holds, as kluster.List asks it;
// empty for one it does not.
func storyColumn(repo *workitem.Repo) func(story string) string {
	return func(story string) string {
		if it, err := repo.Get(story); err == nil {
			return it.Status
		}
		return ""
	}
}

// storyTransitions are a story's moves in repo, oldest first, nil for one
// repo does not hold, by which kluster.List judges whether its namespace is
// kept from review (ADR-0349 §1).
func storyTransitions(repo *workitem.Repo) func(story string) []workitem.Transition {
	return func(story string) []workitem.Transition {
		if it, err := repo.Get(story); err == nil {
			return it.Transitions
		}
		return nil
	}
}

// klusterLogRead is the most of a step's log one kluster.log answers.
const klusterLogRead = kluster.LogChunk

// KlusterLog is kluster.log's answer: a part of a step's log, read from
// Offset, with where to read from next (ADR-0263 §4), as kluster.ReadLog
// reads it.
type KlusterLog = kluster.LogPart

// klusterLogParams are kluster.log's params.
type klusterLogParams struct {
	Namespace string `json:"namespace"`
	Step      string `json:"step"`
	Offset    int64  `json:"offset"`
}

// klusterLogIn reads and checks kluster.log's params.
func klusterLogIn(raw json.RawMessage) (klusterLogParams, *channel.Error) {
	in, e := decode[klusterLogParams](raw)
	if e != nil {
		return in, e
	}
	switch {
	case !dnsLabel.MatchString(in.Namespace):
		return in, bad("%q is not a namespace; give one kluster.deployments lists, such as s-0586", in.Namespace)
	case !kluster.IsStep(in.Step):
		return in, bad("%q is not a step; give one kluster.deployments lists under its namespace, such as build, build-api, load, deploy, or teardown", in.Step)
	case in.Offset < 0:
		return in, bad("%d is not an offset; give 0 to read from the start, or the next of the last read", in.Offset)
	}
	return in, nil
}

// klusterLogDo answers kluster.log: at most 64 KB of a step's log from an
// offset, whatever the host action says.
func klusterLogDo(_ context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	in, e := klusterLogIn(raw)
	if e != nil {
		return nil, e
	}
	out, err := kluster.ReadLog(p.Root, in.Namespace, in.Step, in.Offset)
	if err != nil {
		return nil, failed(errors.New(klusterRelative(p.Root, err.Error())))
	}
	return out, nil
}

// openStories are the project's stories in progress or in review, in a
// state of kind active or waiting (ADR-0301 §2), in ID order.
func openStories(repo *workitem.Repo) ([]*workitem.Item, error) {
	all, err := repo.List(false)
	if err != nil {
		return nil, err
	}
	var out []*workitem.Item
	for _, it := range all {
		if it.Type == workitem.Story && activeOrWaiting(repo.Flow(), it.Status) {
			out = append(out, it)
		}
	}
	return out, nil
}

// undeployedRows are the stories deployed does not name, each with its
// branch's head: review those in review, in a state of wf of kind waiting,
// as an older dashboard reads them, and undeployed every one, with its
// column.
func undeployedRows(ctx context.Context, root string, wf workflow.Workflow, stories []*workitem.Item, deployed map[string]bool) (review []KlusterReview, undeployed []KlusterUndeployed) {
	review, undeployed = []KlusterReview{}, []KlusterUndeployed{}
	for _, it := range stories {
		if deployed[it.ID] {
			continue
		}
		head, headErr := storyHead(ctx, root, it.ID)
		row := KlusterReview{Story: it.ID, Title: it.Title, Head: head, HeadError: headErr}
		if wf.Kind(it.Status) == workflow.KindWaiting {
			review = append(review, row)
		}
		undeployed = append(undeployed, KlusterUndeployed{KlusterReview: row, Column: it.Status})
	}
	return review, undeployed
}

// storyHead is the head of story's branch in the project's main checkout,
// or why it could not be read.
func storyHead(ctx context.Context, root, story string) (string, string) {
	head, err := klusterHead(ctx, root, "refs/heads/story/"+story)
	if err != nil {
		return "", klusterRelative(root, err.Error())
	}
	return head, ""
}

// defaultHead is the head of the project's main branch, or why it could not
// be read.
func defaultHead(ctx context.Context, root string) (string, string) {
	branch, err := klusterMainBranch(ctx, root)
	if err != nil {
		return "", klusterRelative(root, err.Error())
	}
	head, err := klusterHead(ctx, root, "refs/heads/"+branch)
	if err != nil {
		return "", klusterRelative(root, err.Error())
	}
	return head, ""
}

// noDeployJobs refuses a deploy, a teardown, or a promotion asked of a flai
// that runs no kluster jobs.
func noDeployJobs() *channel.Error {
	return &channel.Error{Code: Rule, Message: "this flai runs no kluster jobs: " + notServe + " and runs them"}
}

// klusterStory reads the story params of kluster.deploy, kluster.checks,
// and kluster.teardown.
func klusterStory(raw json.RawMessage) (string, *channel.Error) {
	in, e := decode[struct {
		Story string `json:"story"`
	}](raw)
	if e != nil {
		return "", e
	}
	story := workitem.CanonicalID(in.Story)
	if !storyID.MatchString(story) {
		return "", bad("%q is not a story's ID; give one such as S-0578", in.Story)
	}
	return story, nil
}

// deployJob is a write's cluster and manifest, refused as a rule when the
// project has no block, its config cannot be read, a deploy cannot start,
// or kluster's lock is held by a job flai serve did not start here.
func deployJob(host Host, p channel.Project, deploy bool) (KlusterCluster, manifest.Manifest, *channel.Error) {
	c, m, e := deployReady(host, p, deploy)
	if e != nil {
		return nil, m, e
	}
	if e := lockFree(p); e != nil {
		return nil, m, e
	}
	return c, m, nil
}

// lockFree refuses a job as a rule while another holds kluster's lock.
func lockFree(p channel.Project) *channel.Error {
	j, ok := kluster.Running(p.Root)
	if !ok {
		return nil
	}
	what := "the namespace " + j.Namespace
	if j.Story != "" {
		what = j.Story + " in the namespace " + j.Namespace
	}
	return &channel.Error{Code: Rule, Message: fmt.Sprintf("kluster %s of %s runs since %s; wait for it to end, as kluster.deployments says, then ask again", j.Kind, what, j.StartedAt.UTC().Format(time.RFC3339))}
}

// deployReady is deployJob before kluster's lock is looked at: a job flai
// serve's kluster pass queues waits for the lock in its queue.
func deployReady(host Host, p channel.Project, deploy bool) (KlusterCluster, manifest.Manifest, *channel.Error) {
	if host.Kluster == nil {
		return nil, manifest.Manifest{}, noDeployJobs()
	}
	m, e := projectManifest(p)
	if e != nil {
		return nil, m, e
	}
	if m.Kluster == nil {
		return nil, m, &channel.Error{Code: Rule, Message: kluster.ErrNoBlock.Error()}
	}
	c, err := openKluster(p.Root, m)
	if err != nil {
		return nil, m, &channel.Error{Code: Rule, Message: klusterRelative(p.Root, err.Error())}
	}
	if err := c.Ready(m, deploy); err != nil {
		return nil, m, &channel.Error{Code: Rule, Message: klusterRelative(p.Root, err.Error())}
	}
	return c, m, nil
}

// startDeployJob starts job on Host.Kluster, its run given the job's own
// context, and answers it, refused as a rule while another job runs.
func startDeployJob(host Host, p channel.Project, m manifest.Manifest, job KlusterJob, run func(context.Context, io.Writer) error) (any, *channel.Error) {
	started, err := host.Kluster.StartJob(p.Root, job, run, m.KlusterTimeout())
	var running *KlusterRunningError
	switch {
	case errors.As(err, &running):
		return nil, &channel.Error{Code: Rule, Message: running.Error()}
	case err != nil:
		return nil, failed(errors.New(klusterRelative(p.Root, err.Error())))
	}
	return written(started)
}

// klusterDeployDo answers kluster.deploy: the story's deploy from its
// worktree at its head, started, refused as flai kluster deploy refuses it.
// A story in progress's deploy is asked of flai serve's kluster pass on the
// operator's behalf instead (S-0663), so that it counts against
// kluster.agent_namespaces as a story's agent's request does (S-0660): it
// waits in the pass's queue rather than being refused while kluster's lock
// is held.
func klusterDeployDo(ctx context.Context, host Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	story, e := klusterStory(raw)
	if e != nil {
		return nil, e
	}
	c, m, e := deployReady(host, p, true)
	if e != nil {
		return nil, e
	}
	repo, err := openRepo(p.Root)
	if err != nil {
		return nil, failed(fmt.Errorf("cannot read the project's work items to deploy %s: %s", story, hostRelative(p.Root, err.Error())))
	}
	it, err := repo.Get(story)
	queued := err == nil && repo.Flow().Kind(it.Status) == workflow.KindActive
	if !queued {
		if e := lockFree(p); e != nil {
			return nil, e
		}
	}
	if err != nil {
		return nil, &channel.Error{Code: Rule, Message: hostRelative(p.Root, err.Error())}
	}
	if !activeOrWaiting(repo.Flow(), it.Status) {
		return nil, &channel.Error{Code: Rule, Message: fmt.Sprintf("%s is %s, and flai deploys only a story in progress or in review into its namespace; move it to in-progress or review first", it.ID, it.Status)}
	}
	wt := repo.WorktreePath(it.ID)
	if info, err := os.Stat(wt); err != nil || !info.IsDir() {
		// opening the narrative is the dashboard's step too (B31, ADR-0402)
		return nil, refusalWith(&channel.Error{Code: Rule, Message: fmt.Sprintf("%s has no worktree at %s to build and deploy from; open it with flai stream open %s, then deploy again", it.ID, klusterRel(p.Root, wt), it.ID)},
			host, p.Root, actions.OpenNarrative(it.ID))
	}
	if queued {
		return askServe(ctx, host, p, c, kluster.KindDeploy, it.ID)
	}
	commit, err := klusterHead(ctx, wt, "HEAD")
	if err != nil {
		return nil, failed(fmt.Errorf("read the head of %s's worktree %s: %s", it.ID, klusterRel(p.Root, wt), klusterRelative(p.Root, err.Error())))
	}
	ns, _ := kluster.StoryNamespace(it.ID)
	id, status := it.ID, it.Status
	return startDeployJob(host, p, klusterBound(ctx, m, wt, commit), KlusterJob{Action: KlusterDeploy, Cluster: c.Named().Name, Story: id, Namespace: ns}, func(ctx context.Context, out io.Writer) error {
		_, err := c.Deploy(ctx, m, id, status, wt, commit, out)
		return err
	})
}

// klusterTeardownDo answers kluster.teardown: the story's namespace torn
// down, started, refused when no deployment of it is recorded.
func klusterTeardownDo(ctx context.Context, host Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	story, e := klusterStory(raw)
	if e != nil {
		return nil, e
	}
	c, m, e := deployJob(host, p, false)
	if e != nil {
		return nil, e
	}
	ns, err := kluster.StoryNamespace(story)
	if err != nil {
		return nil, bad("%s", err.Error())
	}
	rec, ok, err := kluster.ReadRecord(p.Root, ns)
	if err != nil {
		return nil, failed(errors.New(klusterRelative(p.Root, err.Error())))
	} else if !ok {
		return nil, &channel.Error{Code: Rule, Message: fmt.Sprintf("%s has no deployment recorded; nothing to tear down", story)}
	}
	repo, err := openRepo(p.Root)
	if err != nil {
		return nil, failed(fmt.Errorf("cannot read the project's work items to tear down %s: %s", story, hostRelative(p.Root, err.Error())))
	}
	dir := ""
	if wt := repo.WorktreePath(story); dirIsThere(wt) {
		dir = wt
	}
	jobs := host.Kluster
	bound := m
	if at := dir; rec.Commit != "" {
		if at == "" {
			at = p.Root
		}
		bound = klusterBound(ctx, m, at, rec.Commit)
	}
	return startDeployJob(host, p, bound, KlusterJob{Action: KlusterTeardown, Cluster: c.Named().Name, Story: story, Namespace: ns}, func(ctx context.Context, out io.Writer) error {
		// a forward into a namespace being torn down has nothing left to reach
		jobs.StopForwards(p.Root, ns)
		_, err := c.Teardown(ctx, m, story, dir, out)
		return err
	})
}

// klusterPromoteDo answers kluster.promote: main's head deployed into the
// default namespace, started.
func klusterPromoteDo(ctx context.Context, host Host, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
	c, m, e := deployJob(host, p, true)
	if e != nil {
		return nil, e
	}
	if _, err := kluster.DefaultTarget(m, "", ""); err != nil {
		return nil, &channel.Error{Code: Rule, Message: err.Error()}
	}
	branch, err := klusterMainBranch(ctx, p.Root)
	if err != nil {
		return nil, failed(fmt.Errorf("find the main branch of the project's main checkout to promote: %s", klusterRelative(p.Root, err.Error())))
	}
	return startDeployJob(host, p, m, KlusterJob{Action: KlusterPromote, Cluster: c.Named().Name, Namespace: m.KlusterNamespace()}, func(ctx context.Context, out io.Writer) error {
		_, err := c.Promote(ctx, m, branch, out)
		return err
	})
}

// klusterAsk asks flai serve's kluster pass for a story's job and waits for
// its answer; tests replace it.
var klusterAsk = kluster.Ask

// KlusterAsked is what kluster.deploy of a story in progress and
// kluster.checks answer (S-0663): the job flai serve's kluster pass queued
// for the operator's request, or the story's job it found waiting or
// running, or, for a story in review, the namespace's record, or, while flai
// serve waits to upgrade flai until the jobs and assistant turns it runs
// end, that it holds the request until it has restarted (ADR-0335 §4). Its KlusterJob
// fields are a job's as the other writes answer them: StartedAt is when the
// operator asked, Log where the job's output goes (the namespace's log
// folder for a deploy, the checks runs' log folder for a checks run), and
// Logs the namespace's log folder.
type KlusterAsked struct {
	KlusterJob
	// Job is the job's id, such as S-0663-deploy-20261113T073353Z; absent
	// for an answer from the record.
	Job string `json:"job,omitempty"`
	// JobKind is the kind of the job Job names, deploy, checks, or teardown:
	// a checks request answered with the story's deploy that waits or runs,
	// whose checks run as its tail, names deploy; absent when no job
	// answers.
	JobKind string `json:"job_kind,omitempty"`
	// Ahead is how many jobs of the queue wait or run before it.
	Ahead int `json:"ahead"`
	// Queued is whether this request queued the job; false when the story's
	// job that waits or runs, or the record, is answered.
	Queued bool `json:"queued"`
	// Recorded is an answer from the namespace's record for a story in
	// review whose deploy, or checks run, passed at its head: Commit and
	// Outcome are the record's, and nothing is queued.
	Recorded bool   `json:"recorded,omitempty"`
	Commit   string `json:"commit,omitempty"`
	Outcome  string `json:"outcome,omitempty"`
	// Held is a request flai serve keeps, queuing nothing yet, until it has
	// restarted on the newer flai release an upgrade waits for its jobs and
	// assistant turns to end to install, and Reason says so and until when.
	Held   bool   `json:"held,omitempty"`
	Reason string `json:"reason,omitempty"`
	// AskedBy is who the request names as asking: the operator, as the
	// journal names who the dashboard acts for.
	AskedBy string `json:"asked_by"`
}

// askServe asks flai serve's kluster pass for kind, deploy or checks, of
// story on the operator's behalf, as a story's agent asks for its own
// (S-0660, S-0661), and answers the job, refused as the pass refuses it, or
// held with its reason as the pass holds it.
func askServe(ctx context.Context, host Host, p channel.Project, c KlusterCluster, kind, story string) (any, *channel.Error) {
	by, at := owner(p), host.Kluster.now().UTC()
	a, err := klusterAsk(ctx, p.Root, kluster.Request{Story: story, Kind: kind, By: by, At: at}, kluster.Wait{})
	switch {
	case errors.Is(err, kluster.ErrServeNotTaking):
		return nil, &channel.Error{Code: Rule, Message: fmt.Sprintf("flai serve's kluster pass did not take the request for %s's %s in time, so nothing is queued: flai serve's log says why; ask again once it looks at this project", story, kind)}
	case err != nil:
		return nil, failed(errors.New(klusterRelative(p.Root, err.Error())))
	case a.Refused():
		// the steps flai serve's refusal names reach the dashboard as its
		// actions (I-0531, ADR-0402 § 2)
		return nil, refusalWith(&channel.Error{Code: Rule, Message: klusterRelative(p.Root, a.Reason)}, host, p.Root, a.Actions...)
	}
	ns, _ := kluster.StoryNamespace(story)
	log := ""
	if a.Log != "" {
		log = klusterRel(p.Root, a.Log)
	}
	return written(KlusterAsked{
		KlusterJob: KlusterJob{Action: kind, Cluster: c.Named().Name, Story: story, Namespace: ns, StartedAt: at.Format(time.RFC3339), Log: log, Logs: klusterRel(p.Root, kluster.LogDir(p.Root, ns))},
		Job:        a.Job, JobKind: a.JobKind, Ahead: a.Ahead, Queued: a.Started, Recorded: a.Recorded, Commit: a.Commit, Outcome: a.Outcome, AskedBy: by,
		Held: a.Held, Reason: klusterRelative(p.Root, a.Reason),
	})
}

// describeKlusterAsked says for the journal what flai serve answered the
// operator's request, or, for a deploy of a story in review, which job was
// started here.
func describeKlusterAsked(res any, err *channel.Error) (outcome, detail string) {
	if err != nil {
		return "failed", err.Message
	}
	w, _ := res.(Written)
	var a KlusterAsked
	_ = json.Unmarshal(w.Data, &a)
	if a.AskedBy == "" {
		return describeKlusterJob(res, nil)
	}
	what := fmt.Sprintf("kluster %s of %s in the namespace %s, asked by %s", a.Action, a.Story, a.Namespace, a.AskedBy)
	switch {
	case a.Held:
		return "done", fmt.Sprintf("%s: held by flai serve until it has restarted: %s", what, a.Reason)
	case a.Recorded:
		return "done", fmt.Sprintf("%s: answered from the namespace's record, %s at %s", what, a.Outcome, a.Commit)
	case a.Queued:
		return "done", fmt.Sprintf("%s: queued in flai serve's kluster queue as %s with %d ahead, its output in %s", what, a.Job, a.Ahead, a.Log)
	}
	if a.JobKind != "" && a.JobKind != a.Action {
		tail := ""
		if a.JobKind == kluster.KindDeploy && a.Action == kluster.KindChecks {
			tail = ", whose checks run as its tail"
		}
		return "done", fmt.Sprintf("%s: answered with %s's %s job %s, which waits or runs, with %d ahead%s, its output in %s", what, a.Story, a.JobKind, a.Job, a.Ahead, tail, a.Log)
	}
	return "done", fmt.Sprintf("%s: answered with %s's job %s, which waits or runs, with %d ahead", what, a.Story, a.Job, a.Ahead)
}

// notDeployedAtHead says why story's namespace ns, whose record is r when
// recorded, is not deployed at head, its branch's head, with a deploy that
// passed, in the words flai serve refuses a checks request with; "" when it
// is.
func notDeployedAtHead(story, ns string, r kluster.Record, recorded bool, head string) string {
	switch {
	case !recorded:
		return fmt.Sprintf("%s's namespace %s was never deployed: it has no record", story, ns)
	case r.Outcome != kluster.OutcomePassed:
		outcome := r.Outcome
		if outcome == "" {
			outcome = "with no outcome"
		}
		return fmt.Sprintf("the last deploy of %s's namespace %s, at %s, ended %s, not passed", story, ns, shortCommit(r.Commit), outcome)
	case head == "":
		return fmt.Sprintf("%s has no branch story/%s whose head its namespace %s could be deployed at", story, story, ns)
	case head != r.Commit:
		return fmt.Sprintf("%s's namespace %s was deployed at %s, not at the story branch's head %s", story, ns, shortCommit(r.Commit), shortCommit(head))
	}
	return ""
}

// shortCommit is commit's first 12 characters, or "a commit not resolved",
// as flai serve says them.
func shortCommit(commit string) string {
	switch {
	case commit == "":
		return "a commit not resolved"
	case len(commit) > 12:
		return commit[:12]
	}
	return commit
}

// klusterChecksDo answers kluster.checks: the project's checks run against
// the story's namespace as deployed, asked of flai serve's kluster pass on
// the operator's behalf (S-0661's path), refused while the namespace is not
// deployed at the story branch's head with a deploy that passed, or while
// the checks host action is off.
func klusterChecksDo(ctx context.Context, host Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	story, e := klusterStory(raw)
	if e != nil {
		return nil, e
	}
	if host.Kluster == nil {
		return nil, &channel.Error{Code: Rule, Message: "this flai runs no kluster jobs: " + notServe + " and runs a checks run against a story's namespace"}
	}
	m, e := projectManifest(p)
	if e != nil {
		return nil, e
	}
	if m.Kluster == nil {
		return nil, &channel.Error{Code: Rule, Message: kluster.ErrNoBlock.Error()}
	}
	c, err := openKluster(p.Root, m)
	if err != nil {
		return nil, &channel.Error{Code: Rule, Message: klusterRelative(p.Root, err.Error())}
	}
	ns, err := kluster.StoryNamespace(story)
	if err != nil {
		return nil, bad("%s", err.Error())
	}
	r, recorded, err := kluster.ReadRecord(p.Root, ns)
	if err != nil {
		return nil, failed(errors.New(klusterRelative(p.Root, err.Error())))
	}
	head, _ := storyHead(ctx, p.Root, story)
	if why := notDeployedAtHead(story, ns, r, recorded, head); why != "" {
		return nil, &channel.Error{Code: Rule, Message: fmt.Sprintf("%s, so %s's checks have nothing deployed at its head to run against and nothing is queued: deploy it first, with kluster.deploy or flai kluster deploy %s, which runs the checks once the deploy passes while the checks host action is on", why, story, story)}
	}
	if !host.enabled(ActionChecks, p.Root) {
		return nil, refusalWith(&channel.Error{Code: Rule, Message: fmt.Sprintf("the checks host action is off for this project, so flai serve runs no checks against %s's namespace %s and nothing is queued: turn it on with %s on the host, then ask again", story, ns, EnableCommand(ActionChecks))},
			host, p.Root, actions.TurnOn(ActionChecks))
	}
	return askServe(ctx, host, p, c, kluster.KindChecks, story)
}

// dirIsThere says whether path is a folder.
func dirIsThere(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func init() { registerWrites(fixedTable(klusterSpecs)) }

// klusterSpecs are the kluster methods. They run no flai command: build
// takes no params, and do reads the cluster or asks Host.Kluster for a job.
// kluster.status, kluster.deployments, and kluster.workloads are reads,
// answered whatever the host action says; the writes are refused while it is
// off.
func klusterSpecs() map[string]spec {
	none := func(channel.Project, json.RawMessage) ([]string, string, *channel.Error) { return nil, "", nil }
	story := func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
		_, e := klusterStory(raw)
		return nil, "", e
	}
	out := map[string]spec{
		// kluster.status: the cluster, whether it runs, its age, and the up or
		// down flai serve runs or ran, with the end of its log.
		"kluster.status": {reads: true, build: none, do: klusterStatus},
		// kluster.up: kluster up of the project's cluster, started.
		"kluster.up": {action: ActionKluster, describe: describeKlusterJob, build: none, do: klusterStart(KlusterUp)},
		// kluster.down: kluster down of the project's cluster, started.
		"kluster.down": {action: ActionKluster, describe: describeKlusterJob, build: none, do: klusterStart(KlusterDown)},
		// kluster.deployments: each namespace's deployment, main's first, the
		// stories in progress or in review with none, the count against
		// kluster.agent_namespaces, and the deploy that runs (S-0581, S-0663).
		"kluster.deployments": {reads: true, build: none, do: klusterDeployments},
		// kluster.workloads: the cluster's nodes and each namespace's pods
		// (S-0586).
		"kluster.workloads": {reads: true, build: none, do: klusterWorkloads},
		// kluster.log: at most 64 KB of a step's log from an offset, the
		// dashboard's live feed (ADR-0263).
		"kluster.log": {reads: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, e := klusterLogIn(raw)
			return nil, "", e
		}, do: klusterLogDo},
		// kluster.deploy: a story's deploy into its namespace, started, or for
		// a story in progress asked of flai serve's kluster pass (S-0663).
		"kluster.deploy": {action: ActionKluster, describe: describeKlusterAsked, build: story, do: klusterDeployDo},
		// kluster.checks: the project's checks run against a story's
		// namespace as deployed, asked of flai serve's kluster pass (S-0663).
		"kluster.checks": {action: ActionKluster, describe: describeKlusterAsked, build: story, do: klusterChecksDo},
		// kluster.teardown: a story's namespace torn down, started.
		"kluster.teardown": {action: ActionKluster, describe: describeKlusterJob, build: story, do: klusterTeardownDo},
		// kluster.promote: main's head deployed into the default namespace,
		// started.
		"kluster.promote": {action: ActionKluster, describe: describeKlusterJob, build: none, do: klusterPromoteDo},
	}
	maps.Copy(out, klusterForwardSpecs())
	return out
}
