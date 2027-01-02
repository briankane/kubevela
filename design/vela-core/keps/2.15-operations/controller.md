# KEP-2.15 inside a run

The parts of the Operation controller that are easy to guess wrong: who a request is made as, when a run is held, how a child is told apart from an older one, and what is kept for a restart. [Building it](implementation.md) has the order things happen in, and this page has the code behind each part of it. As there, the code is the prototype's, at `65df55234` of `feat/cluster-operations`.

- [Who a request is made as](#who-a-request-is-made-as)
- [Who may ask what of a run](#who-may-ask-what-of-a-run)
- [Asked again as the step runs](#asked-again-as-the-step-runs)
- [Who a person is](#who-a-person-is)
- [What each action writes](#what-each-action-writes)
- [What a restart changes](#what-a-restart-changes)
- [Approval: which steps wait, for how many](#approval-which-steps-wait-for-how-many)
- [Unsafe steps inside groups and loops](#unsafe-steps-inside-groups-and-loops)
- [One run, and one child, from another](#one-run-and-one-child-from-another)
- [The engine's own records](#the-engines-own-records)
- [The definitions a run keeps](#the-definitions-a-run-keeps)
- [Sources, and what is sensitive in them](#sources-and-what-is-sensitive-in-them)
- [What a step can read](#what-a-step-can-read)
- [What the run says of itself](#what-the-run-says-of-itself)
- [Which clusters, and which namespace](#which-clusters-and-which-namespace)
- [Clusters that are down](#clusters-that-are-down)
- [When something goes wrong](#when-something-goes-wrong)
- [The controls on a workflow](#the-controls-on-a-workflow)

## Who a request is made as

There are two clients. The controller's own acts as KubeVela and is what reads the target, writes the status and keeps the engine's records. `StepClient` is the one given to the providers, and its transport looks at the request's context to see who to impersonate. A step's identity is therefore a value on the context, under a key only `pkg/auth` has, and the engine never sees it.

```mermaid
flowchart LR
    SC["stepContext:<br/>WithHubStepUser, WithClusterCheck"] --> E["engine"]
    E -->|"its own ConfigMap"| K["controller's client<br/>as KubeVela"]
    E -->|"a provider call"| P["ContextAsStepUser(ctx)"]
    P --> T["StepClient's transport"]
    T --> C{"to a joined cluster?"}
    C -->|no| H["impersonates the account"]
    C -->|yes| Q["ask ClusterCheck, then<br/>as the project, or as KubeVela"]
```

| The call | Is made as |
|---|---|
| on the hub, by a provider | the account `RunsAs` gives |
| in a joined cluster | what `RunsAwayAs` gives, or KubeVela where that is nil |
| the engine's context ConfigMap, the status, a child, a source | KubeVela |
| `migrate-component`, `remove-target`, `upgrade-target` | KubeVela. They only look, and the controller that holds the target does the work |

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/start.go
// stepContext is ctx as op's steps run with it: acting as the identity of the template, and confined, as an
// Application's steps are, to the Operation's namespace and what the target's placements add, and to the clusters that
// asking lets them reach.
func (r *Reconciler) stepContext(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget, defs map[string]*v1beta1.WorkflowStepDefinition) (context.Context, error) {
	tmpl := op.Status.Template
	who, err := opoperation.RunsAs(ctx, op.Namespace, tmpl.Namespace, tmpl.Spec.RunAs, op.CurrentInvoker())
	if err != nil {
		return nil, errors.Wrap(err, "find who the steps run as")
	}
	if settled := op.Status.Resolved; settled != nil && settled.RunAs != "" && settled.RunAs != who.GetName() {
		return nil, errors.Errorf("the Operation started as %s and would go on as %s: KubeVela's settings or the namespace's project changed", settled.RunAs, who.GetName())
	}
	if target.inApplication() {
		ctx = target.handler.ContextWithRenderScope(ctx, target.appFile)
	} else {
		ctx = renderscope.WithAppNamespace(ctx, op.Namespace)
		// Its namespace is its own in each cluster it runs in, as an Application's is where its topology places it, and in
		// those that an Application it outlives was in.
		clusters, namespaces := op.Spec.Clusters, []string{op.Namespace}
		if opoperation.IsLeaving(op) {
			if in := op.Spec.Removal.Component.Namespace; in != "" && in != op.Namespace {
				namespaces = append(namespaces, in)
			}
		} else if opoperation.Outlives(op) {
			clusters = append(slices.Clone(clusters), op.Spec.Removal.Application.Clusters...)
		}
		placements := make(map[string][]string, len(clusters))
		for _, cluster := range clusters {
			placements[cluster] = namespaces
		}
		ctx = renderscope.WithPlacements(ctx, placements)
		if up := op.Spec.Upgrade; up != nil && up.Tenant != nil || op.Spec.Removal != nil && op.Spec.Removal.Application == nil && op.Spec.Removal.Component == nil && op.Spec.Removal.Cluster == nil {
			ctx = tenancyctx.With(ctx, opoperation.ChangedInfo(op))
		} else if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
			m, err := tenancy.Lookup(ctx, r.Client, op.Namespace)
			if err != nil {
				return nil, errors.Wrap(err, "read the namespace's project")
			}
			ctx = tenancyctx.With(ctx, m.Info())
		}
	}
	away, err := opoperation.RunsAwayAs(ctx, op.Namespace, who)
	if err != nil {
		return nil, errors.Wrap(err, "find who the steps run as in other clusters")
	}
	asking := r.asks(op)
	own := ctx
	ctx = auth.WithClusterCheck(auth.WithHubStepUser(ctx, who, away), asking.aboutCluster)
	ctx = oamprovidertypes.WithRuntimeParams(ctx, oamprovidertypes.RuntimeParams{
		KubeClient:    r.StepClient,
		KubeConfig:    r.StepConfig,
		ConfigFactory: config.NewConfigFactory(r.StepClient),
		Access: func(what oamprovidertypes.AccessTo) (string, error) {
			return asking.about(own, what)
		},
	})
	return providers.WithStepDefinitions(ctx, providers.NewStepDefinitions(tmpl.Spec.Workflow.Steps, defs)), nil
}
```

```go
// pkg/auth/stepuser.go
// WithStepUser records who a workflow's steps act as. The workflow keeps its own records as the controller, so only a
// step's provider calls are made as u (ContextAsStepUser).
func WithStepUser(ctx context.Context, u user.Info) context.Context {
	return context.WithValue(ctx, stepUserKey{}, u)
}

// StepUserFrom is who WithStepUser recorded.
func StepUserFrom(ctx context.Context) (user.Info, bool) {
	u, ok := ctx.Value(stepUserKey{}).(user.Info)
	return u, ok && u != nil
}

// ContextAsStepUser makes requests with ctx as the recorded step user, when there is one.
func ContextAsStepUser(ctx context.Context) context.Context {
	if u, ok := StepUserFrom(ctx); ok {
		return request.WithUser(ctx, u)
	}
	return ctx
}

// ClusterCheck is why a step may not reach cluster, or "". An error is about finding out. What it requests with ctx goes to
// the hub as KubeVela, whoever the step acts as and wherever it does.
type ClusterCheck func(ctx context.Context, cluster string) (refusal string, err error)

// WithClusterCheck has check asked before each request that a step makes to a joined cluster, whether it reads or writes.
// What KubeVela itself requests with ctx is not asked about.
func WithClusterCheck(ctx context.Context, check ClusterCheck) context.Context {
	return context.WithValue(ctx, clusterCheckKey{}, check)
}

// userFor is who a request to p with ctx is made as, and false for one made with KubeVela's own access.
func userFor(ctx context.Context, p string) (user.Info, bool) {
	u, named := NamedUserFrom(ctx)
	if away, ok := ctx.Value(awayStepUserKey{}).(awayStepUser); ok && named && leavesHub(p) {
		return away.Info, away.Info != nil
	}
	return u, named
}

// stepRefusal is what a step's author or runner needs to know when a cluster refuses a request to p with ctx: who the
// Operation acts as there, and what would let it. It is "" for what no Operation's step asks.
func stepRefusal(ctx context.Context, p string) string {
	who, ok := userFor(ctx, p)
	if _, step := ctx.Value(awayStepUserKey{}).(awayStepUser); !ok || !step {
		return ""
	}
	where := "on the hub"
	if leavesHub(p) {
		where = "in cluster " + clusterAt(p)
	}
	advice := "start it again from a role that has it"
	name := who.GetName()
	if _, _, role := sessions.RoleOf(name); !role && strings.HasPrefix(name, serviceaccount.ServiceAccountUsernamePrefix) {
		advice = "give that account the access, or have the template run as its invoker (runAs.mode Invoker), who may assume a role that has it"
	}
	return fmt.Sprintf("the Operation acts as %s %s, without the access this step needs there: %s", name, where, advice)
}
```

```go
// pkg/auth/round_trippers.go
func (rt *impersonatingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	if refused, err := refusedAt(ctx, req.URL.Path); err != nil || refused != nil {
		if req.Body != nil {
			_ = req.Body.Close()
		}
		if err != nil {
			return nil, err
		}
		return answer(req, refused)
	}
	req = req.Clone(ctx)
	userInfo, named := userFor(ctx, req.URL.Path)
	klog.V(7).Infof("impersonation request log. path: %s method: %s user info: %+v", req.URL.String(), req.Method, userInfo)
	if named {
		req.Header.Set(transport.ImpersonateUserHeader, userInfo.GetName())
		for _, group := range userInfo.GetGroups() {
			req.Header.Add(transport.ImpersonateGroupHeader, group)
		}
		q := req.URL.Query()
		q.Add(impersonateKey, "true")
		req.URL.RawQuery = q.Encode()
	}
	resp, err := rt.rt.RoundTrip(req)
	if err != nil || resp == nil || resp.StatusCode != http.StatusForbidden || !named {
		return resp, err
	}
	if why := stepRefusal(ctx, req.URL.Path); why != "" {
		return explain(resp, why)
	}
	return resp, nil
}

// explain has the message of the refusal that resp is start with why. One that is not a Status in JSON stays as it is.
func explain(resp *http.Response, why string) (*http.Response, error) {
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRefusal))
	if err != nil {
		_ = resp.Body.Close()
		return nil, err
	}
	rest, status := resp.Body, metav1.Status{}
	if json.Unmarshal(body, &status) != nil || status.Message == "" {
		resp.Body = struct {
			io.Reader
			io.Closer
		}{io.MultiReader(bytes.NewReader(body), rest), rest}
		return resp, nil
	}
	_ = rest.Close()
	status.Message = why + " (" + status.Message + ")"
	if body, err = json.Marshal(status); err != nil {
		return nil, err
	}
	resp.Body, resp.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return resp, nil
}
```

Every call a provider makes passes through one function first. It is where `ContextAsStepUser` is applied, and where the packages that would read as KubeVela are refused:

```go
package providers

import (
	"context"
	"fmt"

	"cuelang.org/go/cue"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"

	"github.com/oam-dev/kubevela/pkg/auth"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	addonprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/addon"
	crateprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/crate"
	velaregistry "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/registry"
	velaconfig "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	"github.com/oam-dev/kubevela/pkg/workflow/providers/helm"
)

// applicationCalls deliver an Application's components, or read the one whose workflow is running. Outside an
// Application's workflow there is none.
var applicationCalls = map[string]bool{
	"component-render": true, "component-apply": true, "load": true, "load-comps-in-order": true, "load-policies": true,
	"make-placement-decisions": true, "patch-application": true, "get-placements-from-topology-policies": true, "deploy": true,
	"load-terraform-components": true, "place-components": true, "component-placements": true,
}

// applicationPackages are the packages applicationCalls are in.
var applicationPackages = map[string]bool{LegacyProviderName: true, "oam": true, "multicluster": true, "terraform": true}

// controllerPackages read with the controller's own client, whoever the call is made for.
var controllerPackages = map[string]bool{
	helm.ProviderName: true, addonprovider.Package.GetName(): true, crateprovider.Package.GetName(): true,
	velaregistry.Package.GetName(): true, velaconfig.Package.GetName(): true,
}

// checkCall refuses a step that acts as someone other than the controller (auth.WithStepUser) the calls that cannot be
// made as them, or that need an Application's workflow.
func checkCall(ctx context.Context, provider cuexruntime.Provider, fn string, call cue.Value) error {
	if _, ok := auth.StepUserFrom(ctx); ok && provider != nil {
		switch name := provider.GetName(); {
		case applicationPackages[name] && applicationCalls[fn]:
			return fmt.Errorf("%s in package %s runs in an Application's workflow only", fn, name)
		case controllerPackages[name]:
			return fmt.Errorf("package %s does not run in an Operation: it reads as KubeVela, not as the account the Operation runs as", name)
		}
	}
	return velacuex.CheckCall(ctx, provider, fn, call)
}
```

Whether the account may do something is asked of an `access.Decider`. This is all of the interface this KEP needs. Names are qualified with a **dot**, `<namespace>.<name>`, in the check, the roles and the refusals alike:

```go
// pkg/access/decider.go
// Subject is who is asking: a user name and its groups, as the API server would see them.
type Subject struct {
	User   string
	Groups []string
}

// Request is one question: may Subject do Verb to Resource Name in Namespace.
type Request struct {
	Subject   Subject
	Verb      string
	Group     string
	Resource  string
	Name      string
	Namespace string
}

// Decision is an answer and what decided it.
type Decision struct {
	Allowed bool
	// Binding and Role name what allowed it, when the decider can say.
	Binding string
	Role    string
	// Reason is the decider's explanation, for refusals and for vela access why.
	Reason string
	// Decider is "local" or "review".
	Decider string
}

// A Decider answers Requests.
type Decider interface {
	Decide(ctx context.Context, req Request) (Decision, error)
}

// QualifiedName is how checks and roles name a namespaced thing: <namespace>.<name>.
func QualifiedName(namespace, name string) string {
	if namespace == "" {
		return name
	}
	return namespace + "." + name
}

// SplitQualifiedName is QualifiedName's inverse; namespaces cannot contain a dot.
func SplitQualifiedName(q string) (namespace, name string) {
	if i := strings.IndexByte(q, '.'); i >= 0 {
		return q[:i], q[i+1:]
	}
	return "", q
}
```

```go
// pkg/oam/operation/ask.go
// AskerFor asks decider about who in ns, with the hub's default grant where ns has it.
func AskerFor(ctx context.Context, cli client.Client, decider access.Decider, ns string, who access.Subject) (Asker, error) {
	// Without the gate the hub need not serve the CRDs the default grant is read through.
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		var err error
		if who, err = tenancy.WithHubDefault(ctx, cli, ns, who); err != nil {
			return nil, err
		}
	}
	return func(verb, resource, name string) (bool, error) {
		d, err := decider.Decide(ctx, access.Request{Subject: who, Verb: verb, Group: groupOf(resource), Resource: resource, Name: name, Namespace: ns})
		return d.Allowed, err
	}, nil
}

// MayNotSkip is the first of holders, which hold something in ns, that who may not skip, or nil.
func MayNotSkip(ctx context.Context, cli client.Client, decider access.Decider, ns string, who access.Subject, holders []*v2alpha1.OperationTemplate) (*v2alpha1.OperationTemplate, error) {
	ask, err := AskerFor(ctx, cli, decider, ns, who)
	if err != nil {
		return nil, err
	}
	for _, t := range holders {
		if ok, err := ask(access.VerbSkip, "operationtemplates", access.QualifiedName(t.Namespace, t.Name)); err != nil || !ok {
			return t, err
		}
	}
	return nil, nil
}
```

`access.Review` is the plain form, a `SubjectAccessReview` made as KubeVela:

```go
package access

import (
	"context"
	"fmt"

	authorizationv1 "k8s.io/api/authorization/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Review decides by asking the API server with a SubjectAccessReview, so every authorizer the hub runs
// (RBAC, webhooks) has its say.
type Review struct {
	Client client.Client
}

// Decide implements Decider.
func (r Review) Decide(ctx context.Context, req Request) (Decision, error) {
	sar := &authorizationv1.SubjectAccessReview{Spec: authorizationv1.SubjectAccessReviewSpec{
		User:   req.Subject.User,
		Groups: req.Subject.Groups,
		ResourceAttributes: &authorizationv1.ResourceAttributes{
			Verb: req.Verb, Group: req.Group, Resource: resourceOnly(req.Resource), Subresource: subresourceOnly(req.Resource),
			Name: req.Name, Namespace: req.Namespace,
		},
	}}
	if err := r.Client.Create(ctx, sar); err != nil {
		return Decision{}, fmt.Errorf("could not review %s: %w", req, err)
	}
	return Decision{Allowed: sar.Status.Allowed, Reason: sar.Status.Reason, Decider: "review"}, nil
}

func resourceOnly(r string) string {
	for i := 0; i < len(r); i++ {
		if r[i] == '/' {
			return r[:i]
		}
	}
	return r
}

func subresourceOnly(r string) string {
	for i := 0; i < len(r); i++ {
		if r[i] == '/' {
			return r[i+1:]
		}
	}
	return ""
}
```

## Who may ask what of a run

| Action | What the webhook asks of the person |
|---|---|
| `approve` | `approve` on the template, and nothing about the target |
| `skip` | `skip` on the template |
| `suspend`, `resume`, `restart`, `terminate` | all that starting it takes: `invoke` on the template, `operate` on the target and on each cluster. Where a step is Irreversible, `operate-irreversible` is asked for on the target **in place of** `operate` |

- For a request that names a cluster, only that cluster is asked about.
- The template is the copy in `status.template`, so the live one may be gone. Before a run has one, it is the live template.
- Someone refused for not being allowed to see the template is told only *`<user>` may not `<action>` Operation `<name>`: no role they hold lets them*.
- `terminate` may replace a request that is waiting. Nothing else may.
- A restart is also refused where whoever makes it lacks what `runAs.requires` lists, if the steps would go on as them.

```go
// pkg/webhook/core.oam.dev/v2alpha1/operation/status.go
// Is reports whether who is KubeVela.
func (s *Self) Is(ctx context.Context, who authnv1.UserInfo) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.name == "" {
		me := &authnv1.SelfSubjectReview{}
		if err := s.Client.Create(ctx, me); err != nil {
			return false, fmt.Errorf("find who KubeVela is: %w", err)
		}
		if s.name = me.Status.UserInfo.Username; s.name == "" {
			return false, fmt.Errorf("find who KubeVela is: the API server gave no name")
		}
	}
	return who.Username == s.name, nil
}

// stampRequest records who made a new status.request, and when.
func (h Stamper) stampRequest(ctx context.Context, req admission.Request) admission.Response {
	op, old, err := versions(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	asked := op.Status.Request
	if asked == nil || equality.Semantic.DeepEqual(asked, old.Status.Request) {
		return admission.Allowed("")
	}
	if asked.By != "" && asked.By != req.UserInfo.Username {
		return admission.Denied(fmt.Sprintf("status.request.by: Forbidden: KubeVela writes it from the request, which is %s's; leave it out", req.UserInfo.Username))
	}
	person, err := people.Behind(ctx, h.Live, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if asked.Person != "" && asked.Person != person {
		return admission.Denied("status.request.person: Forbidden: KubeVela writes who is behind a role; leave it out")
	}
	if asked.Invoker != nil && !equality.Semantic.DeepEqual(asked.Invoker, restarts(asked, req.UserInfo, person)) {
		return admission.Denied("status.request.invoker: Forbidden: KubeVela writes who a restarted run goes on for; leave it out")
	}
	stamped := map[string]interface{}{"action": string(asked.Action), "by": req.UserInfo.Username, "time": time.Now().UTC().Format(time.RFC3339)}
	if person != "" {
		stamped["person"] = person
	}
	if asked.Action == v2alpha1.OperationActionRestart {
		stamped["invoker"] = invokerOf(req, person)
	}
	if asked.Cluster != "" {
		stamped["cluster"] = asked.Cluster
	}
	if asked.Step != "" {
		stamped["step"] = asked.Step
	}
	if asked.Force {
		stamped["force"] = true
	}
	if asked.FailedOnly {
		stamped["failedOnly"] = true
	}
	if asked.Only {
		stamped["only"] = true
	}
	if asked.RefreshInputs {
		stamped["refreshInputs"] = true
	}
	return patched(req, edit{stamped, []string{"status", "request"}})
}

// restarts is who a run goes on for once who, with person behind them, restarts it, or nil if asked is no restart.
func restarts(asked *v2alpha1.OperationRequest, who authnv1.UserInfo, person string) *v2alpha1.OperationInvoker {
	if asked.Action != v2alpha1.OperationActionRestart {
		return nil
	}
	return &v2alpha1.OperationInvoker{User: who.Username, Groups: who.Groups, Person: person, Credential: credentialOf(who)}
}

// status admits a write to op's status: anything from KubeVela, and from anyone else only a request that op's state
// allows, made by someone who may run the Operation themselves, or for an approval or a skip by someone who may give one.
func (v *Validator) status(ctx context.Context, req admission.Request, op, old *v2alpha1.Operation) admission.Response {
	self, err := v.Self.Is(ctx, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if self {
		return admission.Allowed("")
	}
	asked, pending := op.Status.Request, old.Status.Request
	was, is := old.Status.DeepCopy(), op.Status.DeepCopy()
	was.Request, is.Request = nil, nil
	at := requestPath
	switch {
	case !equality.Semantic.DeepEqual(was, is):
		return admission.Denied("status: Forbidden: KubeVela writes it; to act on the Operation set status.request")
	case equality.Semantic.DeepEqual(asked, pending):
		return admission.Allowed("")
	case asked == nil:
		return admission.Denied(field.Forbidden(at, "KubeVela clears it once done").Error())
	case waits(asked, pending):
		return admission.Denied(field.Forbidden(at, notDone(pending)).Error())
	case asked.By != req.UserInfo.Username || asked.Time == nil:
		return admission.Denied(field.Forbidden(at, "KubeVela's mutating webhook did not record who asked").Error())
	}
	person, err := people.Behind(ctx, v.Live, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if asked.Person != person {
		return admission.Denied(field.Forbidden(at, "KubeVela's mutating webhook did not record who is behind the role").Error())
	}
	if !equality.Semantic.DeepEqual(asked.Invoker, restarts(asked, req.UserInfo, person)) {
		return admission.Denied(field.Forbidden(at, "KubeVela's mutating webhook did not record who the restarted run goes on for").Error())
	}
	if asked.StepSession != "" {
		return admission.Denied(field.Forbidden(at.Child("stepSession"), "KubeVela writes it, when an Operation restarts one it dispatched").Error())
	}
	answer, err := v.decide(ctx, req, op)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if len(answer.refusals) > 0 {
		return denied(answer.refusals, answer.causes).WithWarnings(answer.warnings...)
	}
	return admission.Allowed("").WithWarnings(answer.warnings...)
}

// decide is what KubeVela says to op.Status.Request, which says who asked, and is made by whoever made req.
func (v *Validator) decide(ctx context.Context, req admission.Request, op *v2alpha1.Operation) (*decision, error) {
	asked, at := op.Status.Request, requestPath
	tmpl, reached, err := v.templatesOf(ctx, req.Namespace, op)
	if apierrors.IsNotFound(err) {
		return &decision{refusals: field.ErrorList{noTemplate(req.Namespace, op)}}, nil
	}
	if err != nil {
		return nil, err
	}
	asks := op
	if asked.Cluster != "" {
		// Whoever may operate on one cluster may restart it alone.
		asks = op.DeepCopy()
		asks.Spec.Clusters = []string{asked.Cluster}
	}
	var refusals field.ErrorList
	switch asked.Action { //nolint:exhaustive // the rest are for whoever may run it
	case v2alpha1.OperationActionApprove:
		refusals, err = v.answererRefusals(ctx, req, access.VerbApprove, asks, tmpl)
	case v2alpha1.OperationActionSkip:
		refusals, err = v.answererRefusals(ctx, req, access.VerbSkip, asks, tmpl)
	default:
		refusals, err = v.refusals(ctx, req, asks, tmpl, reached)
	}
	if err != nil {
		return nil, err
	}
	for i, r := range refusals {
		if r.Type == field.ErrorTypeNotFound {
			// The Operation is there to be seen, so only what its template is called is kept from them.
			refusals[i] = field.Forbidden(at, fmt.Sprintf("%s may not %s Operation %s: no role they hold lets them", asked.By, asked.Action, op.Name))
		}
	}
	refusals, warnings := underMode(refusals)
	var causes []metav1.StatusCause
	// Someone who may not run it learns nothing of how it stands.
	if len(refusals) == 0 {
		steps, err := oamoperation.Assess(op.Status.Template, op.Status.ChildTemplates)
		if err != nil {
			return nil, err
		}
		if err := workflowoperation.Check(op, asked, steps); err != nil {
			refusals, causes = field.ErrorList{field.Forbidden(at, err.Error())}, oamoperation.Causes(err)
		} else {
			why := ""
			switch asked.Action { //nolint:exhaustive // the rest depend on op alone
			case v2alpha1.OperationActionApprove:
				links, lerr := people.LoadLinks(ctx, v.Live)
				if lerr != nil {
					return nil, lerr
				}
				if cerr := workflowoperation.CheckApprover(op, asked, links); cerr != nil {
					why = cerr.Error()
				} else {
					why, err = v.ledToBy(ctx, req.Namespace, op, asked, links)
				}
			case v2alpha1.OperationActionRestart:
				if why, err = v.abandoned(ctx, req.Namespace, op); err == nil && why == "" {
					why, err = v.restarterLacks(ctx, req.Namespace, op, asked, tmpl)
				}
			}
			if err != nil {
				return nil, err
			}
			if why != "" {
				refusals = field.ErrorList{field.Forbidden(at, why)}
			}
		}
	}
	return &decision{refusals: refusals, causes: causes, warnings: warnings}, nil
}

// waits is whether asked has to wait for pending, which KubeVela has yet to do. Only a terminate goes ahead of another request.
func waits(asked, pending *v2alpha1.OperationRequest) bool {
	return pending != nil && (pending.Action == v2alpha1.OperationActionTerminate || asked.Action != v2alpha1.OperationActionTerminate)
}

// restarterLacks is what whoever restarts op may not do of what tmpl requires, where its steps run as them, or "".
func (v *Validator) restarterLacks(ctx context.Context, ns string, op *v2alpha1.Operation, asked *v2alpha1.OperationRequest, tmpl *v2alpha1.OperationTemplate) (string, error) {
	if !oamoperation.AsInvoker(tmpl.Spec.RunAs) || oamoperation.OfAChange(op) {
		return "", nil
	}
	who, err := oamoperation.RunsAs(ctx, ns, tmpl.Namespace, tmpl.Spec.RunAs, asked.Invoker)
	if err != nil {
		return err.Error(), nil //nolint:nilerr // it is why the run could not go on
	}
	lacks, err := oamoperation.Lacks(ctx, v.Client, ns, who, tmpl.Spec.RunAs)
	if err != nil || len(lacks) == 0 {
		return "", err
	}
	return fmt.Sprintf("operation %s would go on as %s, which may not in %s: %s", op.Name, who.GetName(), ns, strings.Join(lacks, ", ")), nil
}

// abandoned is why op, which migrates a component or removes it from a cluster, has nothing left to do, or "".
func (v *Validator) abandoned(ctx context.Context, ns string, op *v2alpha1.Operation) (string, error) {
	if op.Spec.Migration == nil && !oamoperation.IsLeaving(op) {
		return "", nil
	}
	app := &v1beta1.Application{}
	if err := v.Live.Get(ctx, client.ObjectKey{Namespace: ns, Name: op.Spec.Target.ApplicationName()}, app); err != nil {
		return "", client.IgnoreNotFound(err)
	}
	why, err := oamoperation.Abandoned(ctx, velacache.PastCache(v.Client, v.Live), op, app)
	return why, client.IgnoreNotFound(err)
}

// templatesOf is the template op runs, and those it may dispatch: as they were when op started, or as they are until then.
func (v *Validator) templatesOf(ctx context.Context, ns string, op *v2alpha1.Operation) (*v2alpha1.OperationTemplate, []*v2alpha1.OperationTemplate, error) {
	taken, below := op.Status.Template, op.Status.ChildTemplates
	if taken == nil && oamoperation.IsChild(op) {
		parent, err := v.parentOf(ctx, ns, op)
		if err != nil {
			return nil, nil, err
		}
		if taken = oamoperation.TakenChild(parent.Status.Template, parent.Status.ChildTemplates, op.Spec.Template); taken == nil {
			return nil, nil, apierrors.NewNotFound(v2alpha1.Resource("operationtemplates"), op.Spec.Template)
		}
		below = parent.Status.ChildTemplates
	}
	if taken == nil {
		tmpl, err := oamoperation.TemplateOf(ctx, v.Client, ns, op)
		if err != nil {
			return nil, nil, err
		}
		reached, err := oamoperation.Reach(ctx, v.Client, tmpl)
		if errors.As(err, new(*oamoperation.DispatchError)) {
			// It cannot start, which is no reason to refuse to end it.
			err = nil
		}
		return tmpl, reached, err
	}
	reached := make([]*v2alpha1.OperationTemplate, len(below))
	for i := range below {
		reached[i] = oamoperation.AsTemplate(&below[i])
	}
	return oamoperation.AsTemplate(taken), reached, nil
}
```

```go
// pkg/webhook/core.oam.dev/v2alpha1/operation/operation.go
// mayUse is why whoever made req does not hold verb on tmpl, or nil. In a project under a ceiling, a template from
// outside it is answered as one that is not there, and the reason logged.
func (v *Validator) mayUse(ctx context.Context, req admission.Request, ask oamoperation.Asker, verb string, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate) (*field.Error, error) {
	ns, qualified := req.Namespace, access.QualifiedName(tmpl.GetNamespace(), tmpl.GetName())
	ok, err := ask(verb, "operationtemplates", qualified)
	if err != nil || ok {
		return nil, err
	}
	refusal := field.Forbidden(field.NewPath("spec", "template"), fmt.Sprintf("%s may not %s OperationTemplate %s/%s: no role they hold grants %s on operationtemplates %s in %s",
		req.UserInfo.Username, verb, tmpl.GetNamespace(), tmpl.GetName(), verb, qualified, ns))
	untold, err := untold(ctx, v.Client, ns, tmpl)
	if err != nil {
		return nil, err
	}
	if untold {
		klog.InfoS("OperationTemplate refused, answered as not found", "operation", klog.KRef(ns, req.Name), "reason", refusal.Detail)
		return noTemplate(ns, op), nil
	}
	return refusal, nil
}

// answererRefusals are why whoever made req does not hold verb, to approve or to skip, on op's template. What they may do to
// its target is not asked: they answer for what the template does, or for doing without it.
func (v *Validator) answererRefusals(ctx context.Context, req admission.Request, verb string, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, error) {
	ask, err := v.asker(ctx, req)
	if err != nil {
		return nil, err
	}
	refusal, err := v.mayUse(ctx, req, ask, verb, op, tmpl)
	if err != nil || refusal == nil {
		return nil, err
	}
	return field.ErrorList{refusal}, nil
}

// childRefusals are why who may not have op do what its steps say: dispatch a template that takes a grant of its own, or go
// to a cluster they name. It is asked before op starts, so that as little as can be is refused half way.
func childRefusals(ask oamoperation.Asker, ns, who string, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate, reached []*v2alpha1.OperationTemplate) (field.ErrorList, error) {
	at := field.NewPath("spec", "template")
	var errs field.ErrorList
	asked := map[string]bool{}
	mayReach := func(step, does, cluster string) error {
		if cluster == "" || asked[cluster] || slices.Contains(op.Spec.Clusters, cluster) {
			return nil
		}
		asked[cluster] = true
		ok, err := ask(access.VerbOperate, oamoperation.ClusterResource, cluster)
		if err == nil && !ok {
			errs = append(errs, field.Forbidden(at, fmt.Sprintf("its step %s %s cluster %s, and %s may not operate on it for %s", step, does, cluster, who, ns)))
		}
		return err
	}
	// Parameters that do not fit are refused elsewhere.
	params, _ := oamoperation.ResolveParameters(tmpl.Spec.Parameters, op.Spec.Parameters)
	for _, t := range append([]*v2alpha1.OperationTemplate{tmpl}, reached...) {
		if t != tmpl && oamoperation.NeedsDirectGrant(&t.Spec) {
			qualified := access.QualifiedName(t.Namespace, t.Name)
			ok, err := ask(access.VerbInvoke, "operationtemplates", qualified)
			if err != nil {
				return nil, err
			}
			if !ok {
				errs = append(errs, field.Forbidden(at, fmt.Sprintf("it dispatches OperationTemplate %s/%s, which takes a grant of its own, and no role %s holds grants invoke on operationtemplates %s in %s",
					t.Namespace, t.Name, who, qualified, ns)))
			}
		}
		// What a dispatched template is given is not known yet. A cluster that cannot be told now is asked about when its
		// Operation is created, or when a step gets to it.
		var given map[string]interface{}
		if t == tmpl {
			given = params
		}
		for _, s := range oamoperation.ClustersNamed(&t.Spec, given) {
			if err := mayReach(s.Step, "goes to", s.Cluster); err != nil {
				return nil, err
			}
		}
		dispatches, err := oamoperation.Dispatches(&t.Spec)
		if err != nil {
			// Whoever may run it is told why it cannot be.
			continue
		}
		for _, d := range dispatches {
			if err := mayReach(d.Step, "runs in", d.ClusterGiven(given)); err != nil {
				return nil, err
			}
		}
	}
	return errs, nil
}
```

What a template's author may do is asked when it is written, and it is a `get` on each step's and each source's definition, in the template's namespace. In a project's namespace, under the access model, the project's own access is asked for instead (`use`), when the template is written and again as a run starts:

```go
// pkg/webhook/core.oam.dev/v2alpha1/operation/template.go
// Handle implements admission.Handler.
func (v *TemplateValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return admission.Allowed("")
	}
	// CUE's parser recurses once per level of nesting, and overflowing the stack takes the process down.
	if err := nesting.CheckJSONStrings(req.Object.Raw, nesting.MaxDepth); err != nil {
		return admission.Denied(err.Error())
	}
	if msg := tenancy.LocalDefinitionRefusal(ctx, v.Client, req, oamoperation.DefinitionKind); msg != "" {
		return admission.Denied(msg)
	}
	tmpl := &v2alpha1.OperationTemplate{}
	if err := json.Unmarshal(req.Object.Raw, tmpl); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Update {
		old := &v2alpha1.OperationTemplate{}
		if err := json.Unmarshal(req.OldObject.Raw, old); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
		if equality.Semantic.DeepEqual(old.Spec, tmpl.Spec) {
			return admission.Allowed("")
		}
	}
	tmpl.Namespace = req.Namespace

	spec := field.NewPath("spec")
	var errs field.ErrorList
	if err := oamoperation.CheckParameters(tmpl.Spec.Parameters); err != nil {
		errs = append(errs, field.Invalid(spec.Child("parameters", "cue"), field.OmitValueType{}, err.Error()))
	}
	if s := tmpl.Spec.Attach.Selector; s != nil {
		if _, err := metav1.LabelSelectorAsSelector(s); err != nil {
			errs = append(errs, field.Invalid(spec.Child("attach", "selector"), field.OmitValueType{}, err.Error()))
		}
	}
	if s := tmpl.Spec.Attach.ClusterSelector; s != nil {
		if _, err := metav1.LabelSelectorAsSelector(s); err != nil {
			errs = append(errs, field.Invalid(spec.Child("attach", "clusterSelector"), field.OmitValueType{}, err.Error()))
		}
	}
	if attach := &tmpl.Spec.Attach; attach.RunOnce {
		if oamoperation.Scope(attach) != v2alpha1.OperationAttachScopeApplication {
			errs = append(errs, field.Forbidden(spec.Child("attach", "runOnce"), "it is for scope Application"))
		}
		if attach.ClusterSelector != nil {
			errs = append(errs, field.Forbidden(spec.Child("attach", "clusterSelector"), "a template with runOnce runs in the hub"))
		}
	}
	if scope := oamoperation.Scope(&tmpl.Spec.Attach); tmpl.Spec.SuspendTargetReconciliation && scope != v2alpha1.OperationAttachScopeComponent && scope != v2alpha1.OperationAttachScopeApplication {
		errs = append(errs, field.Forbidden(spec.Child("suspendTargetReconciliation"), "it is for scope Component or Application"))
	}
	errs = append(errs, oamoperation.CheckHook(tmpl)...)
	if tmpl.Spec.Attach.Migration() != nil && v.NoRevisions {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "migrate"), "this hub keeps no ApplicationRevisions (--optimize-disable-application-revision), which say what type a component had"))
	}
	if other, err := oamoperation.MigratesAlso(ctx, v.Client, tmpl); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if other != "" {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "migrate"), fmt.Sprintf("OperationTemplate %s migrates the same type to the same one", other)))
	}
	if other, err := oamoperation.RemovesAlso(ctx, v.Client, tmpl); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if other != "" {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "remove"), fmt.Sprintf("OperationTemplate %s runs when %s is removed", other, oamoperation.RemovalOf(&tmpl.Spec.Attach))))
	}
	anyAlso, err := oamoperation.RemovesAnyAlso(ctx, v.Client, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if up := tmpl.Spec.Attach.Upgrade(); up != nil && up.Addon != "" && v.NoRevisions {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "upgrade"), "this hub keeps no ApplicationRevisions (--optimize-disable-application-revision), which say what version an addon had"))
	}
	if other, err := oamoperation.UpgradesAlso(ctx, v.Client, tmpl); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if other != "" {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "upgrade"), fmt.Sprintf("OperationTemplate %s is for some of the same upgrades of %s", other, oamoperation.UpgradesWhat(&tmpl.Spec.Attach))))
	}
	runAsErrs, err := v.runAs(ctx, req.UserInfo, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	errs = append(errs, runAsErrs...)
	stepErrs, warnings, err := v.steps(ctx, req.UserInfo, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	dispatchErrs, told, err := v.dispatches(ctx, req.UserInfo, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	warnings = append(warnings, told...)
	if anyAlso != "" {
		every := "Application"
		if oamoperation.Scope(&tmpl.Spec.Attach) == v2alpha1.OperationAttachScopeCluster {
			every = "cluster"
		}
		warnings = append(warnings, fmt.Sprintf("OperationTemplate %s is for the removal of every %s too, so each one that is deleted is held until one of the two is gone or says which it is for", anyAlso, every))
	}
	if errs = append(append(errs, stepErrs...), dispatchErrs...); len(errs) > 0 {
		return admission.Denied(errs.ToAggregate().Error())
	}
	return admission.Allowed("").WithWarnings(warnings...)
}

// runAs checks that tmpl's steps have someone to run as, and that whoever writes it may use the account it names, since
// the template decides what the account does. The verb is KubeVela's: it gives no access of its own.
func (v *TemplateValidator) runAs(ctx context.Context, author authnv1.UserInfo, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, error) {
	at := field.NewPath("spec", "runAs")
	if _, err := oamoperation.RunsAs(ctx, tmpl.Namespace, tmpl.Namespace, tmpl.Spec.RunAs, &v2alpha1.OperationInvoker{User: author.Username}); err != nil {
		return field.ErrorList{field.Forbidden(at, err.Error())}, nil
	}
	if err := oamoperation.CheckRequires(tmpl.Spec.RunAs); err != nil {
		return field.ErrorList{field.Invalid(at.Child("requires"), field.OmitValueType{}, err.Error())}, nil
	}
	if tmpl.Spec.RunAs == nil || tmpl.Spec.RunAs.ServiceAccountName == "" {
		return nil, nil
	}
	name := tmpl.Spec.RunAs.ServiceAccountName
	ok, err := auth.UserCan(ctx, v.Client, author, authzv1.ResourceAttributes{
		Verb: access.VerbUse, Version: "v1", Resource: "serviceaccounts", Namespace: tmpl.Namespace, Name: name,
	})
	if err != nil {
		return nil, err
	}
	if !ok {
		return field.ErrorList{field.Forbidden(at.Child("serviceAccountName"),
			fmt.Sprintf("%s may not use ServiceAccount %s/%s: no role they hold grants use on it", author.Username, tmpl.Namespace, name))}, nil
	}
	return nil, nil
}

// dispatches checks tmpl's dispatch steps, and that author may invoke each template they name.
func (v *TemplateValidator) dispatches(ctx context.Context, author authnv1.UserInfo, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, []string, error) {
	refuse := func(err error) (field.ErrorList, []string, error) {
		if wrong := (*oamoperation.DispatchError)(nil); errors.As(err, &wrong) {
			return field.ErrorList{field.Forbidden(stepPath(wrong.Dispatch), wrong.Error())}, nil, nil
		}
		return nil, nil, err
	}
	if err := oamoperation.CheckDispatches(&tmpl.Spec); err != nil {
		return refuse(err)
	}
	dispatches, err := oamoperation.Dispatches(&tmpl.Spec)
	if err != nil || len(dispatches) == 0 {
		return refuse(err)
	}
	for _, d := range dispatches {
		if naming.DefinitionNameOf(d.Template) == tmpl.Name {
			return refuse(&oamoperation.DispatchError{Dispatch: d, Why: "dispatches this same template, which would never end"})
		}
	}
	reached, err := oamoperation.Reach(ctx, v.Client, tmpl)
	if err != nil {
		return refuse(err)
	}
	if slices.ContainsFunc(reached, func(t *v2alpha1.OperationTemplate) bool { return t.Namespace == tmpl.Namespace && t.Name == tmpl.Name }) {
		return field.ErrorList{field.Forbidden(field.NewPath("spec", "workflow", "steps"), "a template that it dispatches dispatches this one again, which would never end")}, nil, nil
	}
	ask, err := oamoperation.AskerFor(ctx, v.Client, v.Decider, tmpl.Namespace, access.Subject{User: author.Username, Groups: author.Groups})
	if err != nil {
		return nil, nil, err
	}
	var errs field.ErrorList
	var warnings []string
	for _, d := range dispatches {
		child, err := oamoperation.FindTemplate(ctx, v.Client, tmpl.Namespace, d.Template)
		if err != nil {
			return nil, nil, err
		}
		qualified := access.QualifiedName(child.Namespace, child.Name)
		ok, err := ask(access.VerbInvoke, "operationtemplates", qualified)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			why := fmt.Sprintf("dispatches OperationTemplate %s/%s, and %s may not invoke it: no role they hold grants invoke on operationtemplates %s in %s",
				child.Namespace, child.Name, author.Username, qualified, tmpl.Namespace)
			if hide, err := untold(ctx, v.Client, tmpl.Namespace, child); err != nil {
				return nil, nil, err
			} else if hide {
				klog.InfoS("OperationTemplate refused, answered as not found", "operationTemplate", klog.KObj(tmpl), "reason", why)
				why = fmt.Sprintf("dispatches OperationTemplate %s, and there is none in %s or %s", d.Template, tmpl.Namespace, oam.SystemDefinitionNamespace)
			}
			errs = append(errs, field.Forbidden(stepPath(d), "step "+d.Step+" "+why))
			continue
		}
		below, err := oamoperation.Reach(ctx, v.Client, child)
		if err != nil {
			return refuse(err)
		}
		for _, t := range append([]*v2alpha1.OperationTemplate{child}, below...) {
			if worst, err := irreversible(t); err != nil {
				return nil, nil, err
			} else if worst && !saysIrreversible(tmpl, d) {
				warnings = append(warnings, fmt.Sprintf("step %s dispatches OperationTemplate %s, which has an Irreversible step: whoever invokes this one needs operate-irreversible for it, so say so with meta.impact on the step",
					d.Step, d.Template))
				break
			}
		}
	}
	errs, told := underMode(errs)
	return errs, append(warnings, told...), nil
}

func (v *TemplateValidator) steps(ctx context.Context, author authnv1.UserInfo, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, []string, error) {
	asProject, err := v.checkedAsProject(ctx, tmpl.Namespace)
	if err != nil {
		return nil, nil, err
	}
	var errs field.ErrorList
	var warnings []string
	reader := v.Client
	// Its steps sit at the same path in an Application, so the errors name them as the author wrote them.
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: tmpl.Namespace, Name: tmpl.Name, Annotations: tmpl.Annotations},
		Spec: v1beta1.ApplicationSpec{Workflow: &v1beta1.Workflow{Mode: tmpl.Spec.Workflow.Mode, Steps: tmpl.Spec.Workflow.Steps}}}
	for _, s := range tmpl.Spec.Sources {
		app.Spec.Sources = append(app.Spec.Sources, v1beta1.ApplicationSource{Name: s.Name, Type: s.Type, Properties: s.Properties})
	}
	if asProject {
		a := (&application.ValidatingHandler{Client: v.Client}).ValidateAccess(ctx, app)
		if len(a.Errs) > 0 {
			return a.Errs, a.Warnings, nil
		}
		reader, warnings = a.Client(), a.Warnings
	}
	ctx = oamutil.SetNamespaceInCtx(ctx, tmpl.Namespace)
	check := func(typ string, at *field.Path) error {
		resolved, err := appfile.ResolveType(ctx, reader, typ, types.TypeWorkflowStep)
		if err != nil {
			errs = append(errs, field.Invalid(at, typ, err.Error()))
			return nil
		}
		def := &v1beta1.WorkflowStepDefinition{}
		if err := oamutil.GetCapabilityDefinition(ctx, reader, def, resolved.Name, tmpl.Annotations); err != nil {
			if !apierrors.IsNotFound(err) {
				return err
			}
			if !wfstep.IsBuiltinWorkflowStepType(typ) {
				errs = append(errs, field.NotFound(at, typ))
			}
			return nil
		}
		if !runsInOperations(def.Labels) {
			errs = append(errs, field.Forbidden(at, fmt.Sprintf("WorkflowStepDefinition %s does not run in Operations", typ)))
		}
		if asProject {
			return nil
		}
		ok, err := appfile.UserCanGetDefinition(ctx, v.Client, author, "workflowstepdefinitions", resolved.Name, tmpl.Namespace)
		if err != nil {
			return err
		}
		if !ok {
			errs = append(errs, field.Forbidden(at, fmt.Sprintf("%s may not use WorkflowStepDefinition %s: they cannot get it", author.Username, typ)))
		}
		return nil
	}
	steps := field.NewPath("spec", "workflow", "steps")
	for i, s := range tmpl.Spec.Workflow.Steps {
		if err := check(s.Type, steps.Index(i).Child("type")); err != nil {
			return nil, nil, err
		}
		for j, sub := range s.SubSteps {
			if err := check(sub.Type, steps.Index(i).Child("subSteps").Index(j).Child("type")); err != nil {
				return nil, nil, err
			}
		}
	}
	sourceErrs, err := v.sources(ctx, reader, author, tmpl, asProject)
	if err != nil {
		return nil, nil, err
	}
	errs = append(errs, sourceErrs...)
	errs = append(errs, (&application.ValidatingHandler{Client: reader}).ValidateOperationSteps(ctx, app, oamoperation.StepContext(&tmpl.Spec))...)
	errs = append(errs, oamoperation.CheckConditions(&tmpl.Spec)...)
	if approval := tmpl.Spec.Approval; approval != nil {
		errs = append(errs, checkBefore(approval.Before, tmpl.Spec.Workflow.Steps)...)
		errs = append(errs, (&application.ValidatingHandler{Client: reader}).ValidateApprovalRules(ctx, approval.Rules, oamoperation.StepContext(&tmpl.Spec))...)
	}
	return errs, warnings, nil
}

// sources checks that each source of tmpl has a SourceDefinition, which its author may use.
func (v *TemplateValidator) sources(ctx context.Context, reader client.Client, author authnv1.UserInfo, tmpl *v2alpha1.OperationTemplate, asProject bool) (field.ErrorList, error) {
	var errs field.ErrorList
	for i, s := range tmpl.Spec.Sources {
		at := field.NewPath("spec", "sources").Index(i).Child("type")
		resolved, err := appfile.ResolveType(ctx, reader, s.Type, types.TypeSource)
		if err != nil {
			errs = append(errs, field.Invalid(at, s.Type, err.Error()))
			continue
		}
		if err := oamutil.GetCapabilityDefinition(ctx, reader, &v1beta1.SourceDefinition{}, resolved.Name, tmpl.Annotations); err != nil {
			if !apierrors.IsNotFound(err) {
				return nil, err
			}
			errs = append(errs, field.NotFound(at, s.Type))
			continue
		}
		if asProject {
			continue
		}
		ok, err := appfile.UserCanGetDefinition(ctx, v.Client, author, "sourcedefinitions", resolved.Name, tmpl.Namespace)
		if err != nil {
			return nil, err
		}
		if !ok {
			errs = append(errs, field.Forbidden(at, fmt.Sprintf("%s may not use SourceDefinition %s: they cannot get it", author.Username, s.Type)))
		}
	}
	return errs, nil
}

// checkedAsProject reports whether the access model decides what a template in namespace may use.
func (v *TemplateValidator) checkedAsProject(ctx context.Context, namespace string) (bool, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || access.AccessMode == access.ModeOff {
		return false, nil
	}
	m, err := tenancy.Lookup(ctx, v.Client, namespace)
	return m.IsProject() || m.Retired, err
}

// runsInOperations reads the scope labels of a WorkflowStepDefinition.
func runsInOperations(labels map[string]string) bool {
	if labels[labelStepScopeOperation] == "true" || strings.EqualFold(labels[labelStepScope], "Operation") {
		return true
	}
	return labels[labelStepScopeApplication] != "true" && labels[labelStepScopeRollout] != "true" && !strings.EqualFold(labels[labelStepScope], "Application")
}
```

```go
package operation

import (
	"context"
	"slices"

	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// DefinitionKind is what a Tenant's and a Project's localDefinitions call an OperationTemplate.
const DefinitionKind v1alpha1.LocalDefinitionKind = "operation"

// TakenAway is why tmpl, a project's own, is not to run: the project may no longer author templates (KEP-2.36, Local
// definitions). It is "" for any other, one in a namespace the project shares with a Tenant included, which is the
// Tenant's. The templates it dispatches need no asking: they are beside it, or in vela-system.
func TakenAway(ctx context.Context, c client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || access.AccessMode == access.ModeOff || tmpl.Namespace == oam.SystemDefinitionNamespace {
		return "", nil
	}
	if tenant, err := access.TenantOf(ctx, c, tmpl.Namespace); err != nil || tenant != "" {
		return "", err
	}
	m, err := tenancy.Lookup(ctx, c, tmpl.Namespace)
	if err != nil || !m.IsProject() || slices.Contains(tenancy.LocalDefinitionKinds(m.Chain, m.Project), DefinitionKind) {
		return "", err
	}
	return tenancy.NotAuthorable(m.Project, DefinitionKind, tmpl.Name), nil
}
```

Someone in a Tenant with a ceiling isn't told of templates outside their project that they may not use. Refused one, they are answered as if there were no such template, and the reason goes in KubeVela's log:

```go
// pkg/webhook/core.oam.dev/v2alpha1/operation/operation.go
// untold reports whether those in ns are not told of tmpl: a ceiling limits them, and it is not their project's own.
func untold(ctx context.Context, cli client.Client, ns string, tmpl *v2alpha1.OperationTemplate) (bool, error) {
	if tmpl.Namespace == ns || access.AccessMode == access.ModeAudit || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		return false, nil
	}
	m, err := tenancy.Lookup(ctx, cli, ns)
	return tenancy.Limited(m.Chain), err
}
```

A person's access on a hub with Tenants includes what the hub lets everybody do by default, cut to their Tenant's ceilings:

```go
// pkg/tenancy/hubdefault.go
// WithHubDefault is s asking in namespace ns with the hub's default grant, unless ns is a project's whose Tenants
// limit it.
func WithHubDefault(ctx context.Context, r client.Reader, ns string, s access.Subject) (access.Subject, error) {
	m, err := Lookup(ctx, r, ns)
	if err != nil || m.IsProject() && Limited(m.Chain) {
		return s, err
	}
	return s.WithDefault(), nil
}

// TenantLimited is Limited for Tenants by name.
func TenantLimited(ctx context.Context, r client.Reader, names []string) (bool, error) {
	for _, n := range names {
		t := &v1alpha1.Tenant{}
		if err := r.Get(ctx, client.ObjectKey{Name: n}, t); client.IgnoreNotFound(err) != nil {
			return false, err
		}
		if len(t.Spec.Ceiling) > 0 {
			return true, nil
		}
	}
	return false, nil
}

// Limited reports whether a Tenant of chain writes a ceiling, which takes those below it out of the hub's default.
func Limited(chain []*v1alpha1.Tenant) bool {
	return slices.ContainsFunc(chain, func(t *v1alpha1.Tenant) bool { return len(t.Spec.Ceiling) > 0 })
}
```

## Asked again as the step runs

The webhook asks as the run starts. The client asks again as each step reaches a joined cluster, and `vela/access` asks about what a template names. Both go through one cache for each look at the run, so a step that makes forty calls to a cluster asks once.

| `--access-mode` | What a refusal does |
|---|---|
| `enforce` | the step fails, with the refusal. `vela/access` with `optional: true` gives the answer to the template instead |
| `audit` | it is logged as *--access-mode=enforce would refuse an Operation's step*, and the step goes on |
| `off` | the same as `enforce`: an Operation's verbs are plain RBAC, and are asked for whatever the mode. What `off` turns off is the project's `use` |

A change KubeVela started has no person to ask about, so it is held to what it is for: the clusters it was started on or its target is in, its own Application, and the templates its own dispatches.

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/reach.go
func (r *Reconciler) asks(op *v2alpha1.Operation) *asking {
	return &asking{Reconciler: r, op: op, answers: map[oamprovidertypes.AccessTo]string{}}
}

// aboutCluster is why op's steps may not reach a joined cluster, whatever admission let through, or "".
func (a *asking) aboutCluster(ctx context.Context, cluster string) (string, error) {
	return a.about(ctx, oamprovidertypes.AccessTo{Kind: oamprovidertypes.AccessToCluster, Name: cluster})
}

// about is why op's steps may not use what, or "". ctx is KubeVela's own.
func (a *asking) about(ctx context.Context, what oamprovidertypes.AccessTo) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if refusal, known := a.answers[what]; known {
		return refusal, nil
	}
	refusal, err := a.mayNotUse(ctx, a.op, what)
	if err != nil {
		return "", err
	}
	if refusal != "" && access.AccessMode == access.ModeAudit {
		klog.InfoS("--access-mode=enforce would refuse an Operation's step", "operation", klog.KObj(a.op), "kind", what.Kind, "namespace", what.Namespace, "name", what.Name, "reason", refusal)
		refusal = ""
	}
	a.answers[what] = refusal
	return refusal, nil
}

// mayNotUse is why a step of op may not use what, or "".
func (r *Reconciler) mayNotUse(ctx context.Context, op *v2alpha1.Operation, what oamprovidertypes.AccessTo) (string, error) {
	first, err := r.dispatchedFirst(ctx, op)
	if err != nil {
		return "", err
	}
	if opoperation.OfAChange(first) {
		return r.outsideChange(ctx, op, first, what)
	}
	who, ns := op.CurrentInvoker(), op.Namespace
	if who == nil {
		return "the Operation names no invoker", nil
	}
	var verb, resource, refusal string
	name := what.Name
	switch what.Kind {
	case oamprovidertypes.AccessToCluster:
		verb, resource, refusal = access.VerbOperate, opoperation.ClusterResource, opoperation.NotOnCluster(who.User, name, ns)
	case oamprovidertypes.AccessToApplication:
		verb, resource, refusal = access.VerbOperate, "applications", fmt.Sprintf("%s may not operate on Application %s in %s", who.User, name, ns)
	case oamprovidertypes.AccessToOperationTemplate:
		verb, resource, refusal = access.VerbInvoke, "operationtemplates", fmt.Sprintf("%s may not run OperationTemplate %s/%s for %s", who.User, what.Namespace, name, ns)
		name = access.QualifiedName(what.Namespace, name)
	default:
		return "", fmt.Errorf("nobody can be asked about a %s", what.Kind)
	}
	ask, err := opoperation.AskerFor(ctx, r.Client, r.Decider, ns, access.Subject{User: who.User, Groups: who.Groups})
	if err != nil {
		return "", err
	}
	if ok, err := ask(verb, resource, name); err != nil || ok {
		return "", err
	}
	return refusal, nil
}

// outsideChange is why a step of op, which a change came to through first, may not use what, or "".
func (r *Reconciler) outsideChange(ctx context.Context, op, first *v2alpha1.Operation, what oamprovidertypes.AccessTo) (string, error) {
	switch what.Kind {
	case oamprovidertypes.AccessToCluster:
		// KubeVela chose where first runs. Where a child runs is up to the template.
		if slices.Contains(first.Spec.Clusters, what.Name) {
			return "", nil
		}
		in, err := opoperation.ClustersOfChange(ctx, r.Client, first)
		if err != nil || slices.Contains(in, what.Name) {
			return "", err
		}
		return fmt.Sprintf("nobody started it, so it may not reach cluster %s, which what it changes is not in", what.Name), nil
	case oamprovidertypes.AccessToApplication:
		if first.Spec.Target != nil && first.Spec.Target.ApplicationName() == what.Name {
			return "", nil
		}
		return fmt.Sprintf("nobody started it, so it may not operate on Application %s, which it does not change", what.Name), nil
	case oamprovidertypes.AccessToOperationTemplate:
		if slices.ContainsFunc(op.Status.ChildTemplates, func(t v2alpha1.OperationTemplateSnapshot) bool {
			return t.Namespace == what.Namespace && t.Name == what.Name
		}) {
			return "", nil
		}
		return fmt.Sprintf("nobody started it, so it may not run OperationTemplate %s/%s, which its own does not dispatch", what.Namespace, what.Name), nil
	}
	return "", fmt.Errorf("nobody can be asked about a %s", what.Kind)
}

// dispatchedFirst is the Operation that somebody, or a change, started, and that op came of: op itself unless another
// dispatched it. A child's own spec does not say that a change started it all.
func (r *Reconciler) dispatchedFirst(ctx context.Context, op *v2alpha1.Operation) (*v2alpha1.Operation, error) {
	for opoperation.IsChild(op) {
		parent, err := r.parentOf(ctx, op)
		if err != nil {
			return nil, fmt.Errorf("read the Operation that dispatched it: %w", err)
		}
		if parent == nil {
			return nil, errors.New("the Operation that dispatched it is not there")
		}
		op = parent
	}
	return op, nil
}
```

```go
// pkg/workflow/providers/access/access.go
// asks is the function that asks about a kind of thing.
func asks(kind string) cuexruntime.ProviderFn {
	return oamprovidertypes.GenericProviderFn[Vars, Returns](func(_ context.Context, params *Params) (*Returns, error) {
		if params.Access == nil {
			return nil, refuse(params, "vela/access works in a step of an Operation only")
		}
		refusal, err := params.Access(oamprovidertypes.AccessTo{Kind: kind, Namespace: params.Params.Namespace, Name: params.Params.Name})
		if err != nil {
			return nil, err
		}
		if refusal != "" && !params.Params.Optional {
			return nil, refuse(params, refusal)
		}
		return &Returns{Returns: Answer{Allowed: refusal == "", Reason: refusal}}, nil
	})
}

// refuse fails the step for good, for why. The error it returns keeps the calls after this one from being made.
func refuse(params *Params, why string) error {
	if params.Action == nil {
		return errors.New(why)
	}
	params.Action.Fail(why)
	return wferrors.GenericActionError(wferrors.ActionTerminate)
}
```

## Who a person is

Three rules need the person and not the username: nobody approves their own run, two approvals are two people, and a run started from a role is told from others who hold that role. Everybody in a role acts as the same ServiceAccount, `vela-role-<role>`, and what tells them apart is the ID of the credential they came with. It is in the user info of the request, and the `AccessSession` it belongs to has the same ID in `status.credentialID` and who opened it in its annotations.

```go
// pkg/access/people/people.go
// Username is the username behind a request: a role's ServiceAccount is whoever opened the session its credential
// belongs to, and any other user is themselves.
func Username(ctx context.Context, c client.Reader, user, credential string) (string, error) {
	for range maxRoles {
		ns, role, ok := sessions.RoleOf(user)
		if !ok {
			return user, nil
		}
		if credential == "" {
			break
		}
		var list accessv1alpha1.AccessSessionList
		if err := c.List(ctx, &list, client.InNamespace(ns)); err != nil {
			return "", err
		}
		found := false
		for _, s := range list.Items {
			if s.Status.CredentialID == credential && s.Spec.Role == role {
				user, credential, found = s.Annotations[sessions.AnnotationUser], s.Annotations[sessions.AnnotationCredential], true
				break
			}
		}
		if !found || user == "" {
			break
		}
	}
	return "", ErrUnnamed
}

// SessionOpen reports whether whoever made a request as user, with credential, may still act so: a role is held only while
// the session the credential belongs to is open, and any other user is not in one.
func SessionOpen(ctx context.Context, c client.Reader, user, credential string, now time.Time) (bool, error) {
	ns, role, ok := sessions.RoleOf(user)
	if !ok {
		return true, nil
	}
	if credential == "" {
		return false, nil
	}
	var list accessv1alpha1.AccessSessionList
	if err := c.List(ctx, &list, client.InNamespace(ns)); err != nil {
		return false, err
	}
	for _, s := range list.Items {
		if s.Status.CredentialID == credential && s.Spec.Role == role {
			return s.Status.Phase == accessv1alpha1.SessionOpen && s.Status.ExpiresAt != nil && now.Before(s.Status.ExpiresAt.Time), nil
		}
	}
	return false, nil
}

// Behind is the username to record beside a request made in a role, which outlives the role's session: whoever opened
// it, or "" where the request is a person's own or nobody can be named.
func Behind(ctx context.Context, c client.Reader, who authnv1.UserInfo) (string, error) {
	asked := sessions.Requester(who)
	if _, _, ok := sessions.RoleOf(who.Username); !ok {
		return "", nil
	}
	user, err := Username(ctx, c, who.Username, asked[sessions.AnnotationCredential])
	if errors.Is(err, ErrUnnamed) {
		return "", nil
	}
	return user, err
}

// Recorded is the username behind a request recorded as made by user, with behind what Behind gave; "" where nobody can
// be named.
func Recorded(user, behind string) string {
	if behind != "" {
		return behind
	}
	if _, _, ok := sessions.RoleOf(user); ok {
		return ""
	}
	return user
}

// LoadLinks reads the identity-links Config; a hub without one links nobody.
func LoadLinks(ctx context.Context, c client.Reader) (Links, error) {
	l := Links{first: map[string]string{}}
	cfg := &configv1alpha1.Config{}
	if err := c.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: LinksConfig}, cfg); err != nil {
		return l, client.IgnoreNotFound(err)
	}
	if cfg.Spec.Properties == nil {
		return l, nil
	}
	var props struct {
		People []struct {
			Names []string `json:"names"`
		} `json:"people"`
	}
	if err := json.Unmarshal(cfg.Spec.Properties.Raw, &props); err != nil {
		return l, fmt.Errorf("the %s Config: %w", LinksConfig, err)
	}
	for _, p := range props.People {
		for _, n := range p.Names {
			if n = strings.TrimSpace(n); l.first[n] != "" {
				return l, fmt.Errorf("the %s Config: %s is listed more than once", LinksConfig, n)
			}
			l.first[n] = strings.TrimSpace(p.Names[0])
		}
	}
	return l, nil
}

// Person is one name for whoever has this username, the same for all of theirs.
func (l Links) Person(username string) string {
	if p := l.first[username]; p != "" {
		return p
	}
	return username
}
```

```go
// pkg/access/sessions/sessions.go
// RoleAccount is the ServiceAccount a role's sessions act as.
func RoleAccount(role string) string { return RolePrefix + role }

// RoleOf is the namespace and role of a username that is a role's ServiceAccount.
func RoleOf(user string) (namespace, role string, ok bool) {
	rest, ok := strings.CutPrefix(user, serviceaccount.ServiceAccountUsernamePrefix)
	if !ok {
		return "", "", false
	}
	if namespace, role, ok = strings.Cut(rest, ":"); !ok {
		return "", "", false
	}
	role, ok = strings.CutPrefix(role, RolePrefix)
	return namespace, role, ok
}

// Requester is the annotations that record who asks for a session, or answers one, as the API server sees them.
func Requester(u authnv1.UserInfo) map[string]string {
	a := map[string]string{AnnotationUser: u.Username, AnnotationGroups: JoinGroups(u.Groups)}
	if _, _, ok := RoleOf(u.Username); ok {
		if ids := u.Extra[user.CredentialIDKey]; len(ids) > 0 {
			a[AnnotationCredential] = ids[0]
		}
	}
	return a
}
```

Someone may have two usernames, one from single sign-on and one from a certificate. The Config `identity-links` in `vela-system` says which are the same person.

**Without the Permissions KEP** there are no role sessions and no links: a username is the person, an ordinary ServiceAccount's too. `Username` then returns what it is given, and `SessionOpen` is always true.

## What each action writes

A request is checked by `Check`, in the webhook and again by the controller, and carried out by `Apply`. Nothing below runs a step: it leaves the status so that the next look does.

| Action | In `status` |
|---|---|
| `suspend` | what is running becomes `suspending`, the workflow `suspend: true`, the phase `Suspended` |
| `resume` | `starting` is emptied. What was suspending goes on, `startsAt` is dropped, the phase is `Running` |
| `terminate` | each workflow that isn't over ends `terminated`, what it was running is `failed` with the reason `Terminate`, and the phase is `Cancelled` |
| `restart` | the steps to run again are removed, their attempts kept in `stepAttempts` until the step is back |
| `approve`, `skip` | the approval, or `skipped`, and nothing of the steps |

A step that waited for an approval never started, so ending it adds no attempt.

```go
// pkg/workflow/operation/operation_v2alpha1.go
// Apply does request to op's status, for the caller to write. A restart also clears, through cli, what the steps to run
// again recorded; live reads that record past any cache. Doing it twice is the same as doing it once.
func Apply(ctx context.Context, live client.Reader, cli client.Client, op *v2alpha1.Operation, request *v2alpha1.OperationRequest) error {
	steps, err := oamoperation.Assess(op.Status.Template, op.Status.ChildTemplates)
	if err != nil {
		return err
	}
	if err := Check(op, request, steps); err != nil {
		return err
	}
	if request.Action == v2alpha1.OperationActionApprove {
		links, err := people.LoadLinks(ctx, live)
		if err != nil {
			return err
		}
		if err := CheckApprover(op, request, links); err != nil {
			return err
		}
	}
	o := operator{live: live, cli: cli, operation: op}
	switch request.Action {
	case v2alpha1.OperationActionSuspend:
		return o.suspend(request.Step)
	case v2alpha1.OperationActionResume:
		return o.resume(request.Step)
	case v2alpha1.OperationActionTerminate:
		o.terminate()
		return nil
	case v2alpha1.OperationActionApprove:
		approve(op, request)
		return nil
	case v2alpha1.OperationActionSkip:
		skip(op, request)
		return nil
	default:
		if err := o.restart(ctx, request); err != nil {
			return err
		}
		op.Status.Approval = nil
		if op.Status.Resolved != nil {
			op.Status.Resolved.Approval = nil
		}
		goOnFor(op, request)
		if request.StepSession == "" || op.Status.Template != nil && oamoperation.NeedsDirectGrant(&op.Status.Template.Spec) {
			op.Status.Approval = &v2alpha1.OperationApprovalStatus{RestartedBy: whoAsked(request)}
		}
		return nil
	}
}

// running are the workflows of the run that have not ended.
func (wo operator) running() ([]*v2alpha1.OperationWorkflowStatus, error) {
	all := selected(wo.operation, "")
	if len(all) == 0 {
		return nil, fmt.Errorf("operation %q has not started a workflow yet", wo.operation.Name)
	}
	return slices.DeleteFunc(all, oamoperation.WorkflowOver), nil
}

func (wo operator) suspend(step string) error {
	workflows, err := wo.running()
	if err != nil {
		return err
	}
	found := step == ""
	for _, ws := range workflows {
		found = suspendIn(ws, step) || found
	}
	if !found {
		return fmt.Errorf("step %s is not running", step)
	}
	wo.operation.Status.Phase = v2alpha1.OperationPhaseSuspended
	return nil
}

// suspendIn holds ws at what it is running, or at step when that is given, and reports whether it was running step.
func suspendIn(ws *v2alpha1.OperationWorkflowStatus, step string) bool {
	steps := unwrapSteps(ws.Steps)
	found := step == ""

	for i, s := range steps {
		for j, sub := range s.SubStepsStatus {
			if sub.Phase != workflowv1alpha1.WorkflowStepPhaseRunning {
				continue
			}
			if step == "" {
				wfUtils.OperateSteps(steps, i, j, workflowv1alpha1.WorkflowStepPhaseSuspending)
			} else if step == sub.Name {
				wfUtils.OperateSteps(steps, i, j, workflowv1alpha1.WorkflowStepPhaseSuspending)
				found = true
				break
			}
		}
		if s.Phase != workflowv1alpha1.WorkflowStepPhaseRunning {
			continue
		}
		if step == "" {
			wfUtils.OperateSteps(steps, i, -1, workflowv1alpha1.WorkflowStepPhaseSuspending)
		} else if step == s.Name {
			wfUtils.OperateSteps(steps, i, -1, workflowv1alpha1.WorkflowStepPhaseSuspending)
			found = true
			break
		}
	}
	if found {
		ws.Suspend = true
		rewrapSteps(ws.Steps, steps)
	}
	return found
}

func (wo operator) resume(step string) error {
	if op := wo.operation; len(op.Status.Starting) > 0 {
		op.Status.Starting = nil
		if !anySuspended(op) {
			op.Status.Phase, op.Status.Message = v2alpha1.OperationPhaseRunning, ""
			return nil
		}
	}
	workflows, err := wo.running()
	if err != nil {
		return err
	}
	found := step == ""
	for _, ws := range workflows {
		found = resumeIn(ws, step) || found
	}
	if !found {
		return fmt.Errorf("step %s is not suspended", step)
	}
	wo.operation.Status.Phase = v2alpha1.OperationPhaseRunning
	wo.operation.Status.Message = ""
	wo.operation.Status.StartsAt = nil
	return nil
}

// resumeIn lets ws go on from what it is suspended at, or from step when that is given, and reports whether it was
// suspended at step.
func resumeIn(ws *v2alpha1.OperationWorkflowStatus, step string) bool {
	steps := unwrapSteps(ws.Steps)
	if !wfsteps.Resume(steps, step) {
		return false
	}
	ws.Suspend = false
	rewrapSteps(ws.Steps, steps)
	return true
}

// terminate ends the run where it stands.
func (wo operator) terminate() {
	op := wo.operation
	op.Status.Phase = v2alpha1.OperationPhaseCancelled
	op.Status.Message = ""
	now := metav1.Now()
	op.Status.CompletionTime = &now
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; !oamoperation.WorkflowOver(ws) {
			End(op, ws, workflowv1alpha1.WorkflowStateTerminated, wfTypes.StatusReasonTerminate, "")
		}
	}
}

// End ends ws, one of op's workflows, in phase and says why. What it was running has failed, for reason.
func End(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, phase workflowv1alpha1.WorkflowRunPhase, reason, why string) {
	ws.Phase, ws.Message = phase, why
	ws.Terminated, ws.Finished, ws.Suspend = true, true, false
	endActiveSteps(ws, unstarted(op, ws.Cluster), reason)
}

// endActiveSteps flips any step or sub-step still Running/Suspending
// to Failed, mirroring the embedded engine's own TerminateWorkflow -- without
// this, a terminated Operation could keep steps reading as still in
// progress even though the whole run is now terminal. One of held never
// started, so it has no attempt to record.
func endActiveSteps(ws *v2alpha1.OperationWorkflowStatus, held map[string]bool, reason string) {
	for i := range ws.Steps {
		step := &ws.Steps[i]
		if step.Phase == workflowv1alpha1.WorkflowStepPhaseRunning || step.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
			step.Phase = workflowv1alpha1.WorkflowStepPhaseFailed
			step.Reason = reason
			if !held[step.Name] {
				step.Attempts = append(step.Attempts, v2alpha1.OperationStepAttempt{AttemptNumber: int64(len(step.Attempts) + 1),
					ID: step.ID, Phase: step.Phase, Message: step.Message, Reason: step.Reason, StartTime: step.FirstExecuteTime})
			}
		}
		for j := range step.SubStepsStatus {
			sub := &step.SubStepsStatus[j]
			if sub.Phase == workflowv1alpha1.WorkflowStepPhaseRunning || sub.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
				sub.Phase = workflowv1alpha1.WorkflowStepPhaseFailed
				sub.Reason = reason
			}
		}
	}
}
```

```go
// pkg/workflow/operation/approval.go
// approve records request's approval, and lets the run go on once it is the last one needed. The steps it held start their
// clocks then: a step's timeout is for its work, not for the wait.
func approve(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) {
	a := op.Status.Approval
	given := v2alpha1.OperationApprovalGiven{By: whoAsked(request), Time: metav1.Now()}
	if request.Time != nil {
		given.Time = *request.Time
	}
	a.Approvals = append(a.Approvals, given)
	if int32(len(a.Approvals)) < a.Needed { //nolint:gosec // one a person
		return
	}
	for _, ws := range selected(op, "") {
		held := unstarted(op, ws.Cluster)
		for i := range ws.Steps {
			if held[ws.Steps[i].Name] {
				ws.Steps[i].FirstExecuteTime = metav1.Now()
			}
		}
	}
	a.WaitingFor, a.ExpiresAt = nil, nil
	if !anySuspended(op) {
		op.Status.Phase, op.Status.Message = v2alpha1.OperationPhaseRunning, ""
	}
}

// Lapse ends op, whose approval did not come in time.
func Lapse(op *v2alpha1.Operation) {
	Cancel(op, fmt.Sprintf("not approved by %s", op.Status.Approval.ExpiresAt.Format(time.RFC3339)))
}

// Cancel ends op as a terminate does, saying why.
func Cancel(op *v2alpha1.Operation, why string) {
	operator{operation: op}.terminate()
	op.Status.Message = why
}

// LoseTarget ends what was running in op, whose target is gone.
func LoseTarget(op *v2alpha1.Operation, why string) {
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; !oamoperation.WorkflowOver(ws) {
			End(op, ws, workflowv1alpha1.WorkflowStateFailed, StatusReasonTargetDeleted, why)
		}
	}
}

// unstarted are the steps op holds in cluster, or held when it ended, for an approval.
func unstarted(op *v2alpha1.Operation, cluster string) map[string]bool {
	out := map[string]bool{}
	if op.Status.Approval != nil {
		for _, s := range op.Status.Approval.WaitingFor {
			if s.Cluster == cluster {
				out[s.Step] = true
			}
		}
	}
	return out
}
```

## What a restart changes

A run belongs to whoever last restarted it. `resolved.runAs` holds for the run, and a restart by a person changes it **only where the steps act as the invoker** (`runAs.mode: Invoker`). It is never rewritten for a change KubeVela started, which stays KubeVela's.

```go
// pkg/workflow/operation/operation_v2alpha1.go
// goOnFor has op, restarted by request, go on for whoever asked. What KubeVela started for a change stays its own.
func goOnFor(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) {
	if request.Invoker == nil || oamoperation.OfAChange(op) {
		return
	}
	op.Status.Restarted = &v2alpha1.OperationRestarted{OperationInvoker: *request.Invoker.DeepCopy(), Time: metav1.Now().Rfc3339Copy(), StepSession: request.StepSession}
	op.Status.FirstStepTime = nil
	if tmpl := op.Status.Template; tmpl != nil && op.Status.Resolved != nil && oamoperation.AsInvoker(tmpl.Spec.RunAs) {
		op.Status.Resolved.RunAs = request.Invoker.User
	}
}
```

If the account comes out as anything but `resolved.runAs` at a later look, settings changed under the run, and it fails with *started as X and would go on as Y* (`stepContext`, above).

A request is carried out in a write of its own, before anything runs. A restart also drops what the engine holds in memory, since it takes fewer steps than it last counted for a stale read:

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/request.go
// answer does what status.request asks and records it in status.attempts, in a write of its own: nothing has run yet, so
// a conflict with a newer request costs only another look.
func (r *Reconciler) answer(ctx context.Context, op *v2alpha1.Operation) error {
	request, asked, wasOver := op.Status.Request, op.DeepCopy(), op.IsTerminal()
	attempt := v2alpha1.OperationAttempt{Action: request.Action, By: request.By, Person: request.Person, Cluster: request.Cluster, Step: request.Step,
		FailedOnly: request.FailedOnly, Only: request.Only, RefreshInputs: request.RefreshInputs, StepSession: request.StepSession, StartTime: request.Time}
	now := metav1.Now()
	if err := workflowoperation.Apply(ctx, r.APIReader, r.Client, op, request); err != nil {
		if opoperation.Passing(err) || kerrors.ReasonForError(err) != metav1.StatusReasonUnknown {
			return err
		}
		asked.DeepCopyInto(op)
		attempt.Refused, attempt.EndTime = err.Error(), &now
	} else {
		switch request.Action {
		case v2alpha1.OperationActionTerminate, v2alpha1.OperationActionSkip:
			endAttempts(op)
			attempt.EndTime = &now
		case v2alpha1.OperationActionSuspend, v2alpha1.OperationActionApprove:
			attempt.EndTime = &now
		case v2alpha1.OperationActionResume:
			// Over when the run is.
		case v2alpha1.OperationActionRestart:
			endAttempts(op)
			forgetRun(op, request.Cluster)
			if wasOver && meta.FindStatusCondition(op.Status.Conditions, v2alpha1.OperationConditionLeaseHeld) != nil {
				// Another Operation may have the target since.
				setCondition(op, v2alpha1.OperationConditionLeaseHeld, false, "Restarted", "")
			}
		}
	}
	op.Status.Request = nil
	op.Status.Attempts = append(op.Status.Attempts, attempt)
	if over := len(op.Status.Attempts) - maxAttempts; over > 0 {
		op.Status.Attempts = op.Status.Attempts[over:]
		op.Status.DroppedAttempts += int64(over)
	}
	summarise(op)
	return r.Status().Update(ctx, op)
}

// endAttempts closes the attempts that were waiting on the run.
func endAttempts(op *v2alpha1.Operation) {
	end := op.Status.CompletionTime
	if end == nil {
		now := metav1.Now()
		end = &now
	}
	for i := range op.Status.Attempts {
		if op.Status.Attempts[i].EndTime == nil {
			op.Status.Attempts[i].EndTime = end
		}
	}
}

// forgetRun drops what the engine holds in memory of the run op restarts in cluster, or in all of them when it is "". It
// takes fewer steps than it last counted as a stale read, and runs nothing until that count expires.
func forgetRun(op *v2alpha1.Operation, cluster string) {
	executor.InitStepStatusCache(context.Background())
	for _, c := range op.Spec.Clusters {
		if cluster == "" || c == cluster {
			name := instanceName(op, c)
			executor.StepStatusCache.Delete(executor.StepStatusCacheKey(name, op.Namespace))
			wfContext.CleanupMemoryStore(name, op.Namespace)
		}
	}
}
```

| Kept through a restart | Taken again |
|---|---|
| the template and definitions, the parameters, `startTime`, the clusters, attempts | the Lease, if the run was over. The approvals, as [below](#approval-which-steps-wait-for-how-many). `firstStepTime` |

| Restart | What its steps read from a source |
|---|---|
| from a step | what the run read before |
| of the whole workflow | what the shared cache has, or the source once that has expired |
| either, with `refreshInputs` | the source itself |

**From a step** means that step and all that depends on it: whatever comes after it in `StepByStep`, and in `DAG` whatever `dependsOn` it, takes its outputs or reads it in an expression. With `only`, it is that step alone. `failedOnly` starts each cluster at the first step with a child that didn't succeed. What is about to run a second time is worked out before anything is changed, and is refused without `force` where one of them is unsafe:

```go
// pkg/workflow/operation/operation_v2alpha1.go
// startingPoints are where request restarts workflows. With failedOnly those whose children all succeeded are left alone.
func startingPoints(workflows []*v2alpha1.OperationWorkflowStatus, request *v2alpha1.OperationRequest) []startingPoint {
	var out []startingPoint
	for _, ws := range workflows {
		if !request.FailedOnly {
			out = append(out, startingPoint{ws, request.Step})
			continue
		}
		i := slices.IndexFunc(ws.Children, func(c v2alpha1.OperationChild) bool {
			return c.Phase != v2alpha1.OperationPhaseSucceeded && (request.Step == "" || c.Step == request.Step) && hasStep(ws, c.Step)
		})
		if i >= 0 {
			out = append(out, startingPoint{ws, ws.Children[i].Step})
		}
	}
	return out
}

// stillRunning are the children that workflows started and that are not over.
func stillRunning(workflows []startingPoint) []string {
	var out []string
	for _, ws := range workflows {
		for _, c := range ws.Children {
			if c.Phase != "" && !c.Over() {
				out = append(out, c.Name)
			}
		}
	}
	return out
}

// runAgain are the steps op has run that restarting workflows would run a second time, less those steps says are safe.
func runAgain(op *v2alpha1.Operation, workflows []startingPoint, request *v2alpha1.OperationRequest, steps *oamoperation.Assessment) []v2alpha1.OperationStepRef {
	var again []v2alpha1.OperationStepRef
	for _, ref := range op.Status.Starting {
		// Whatever a restart from a step leaves alone, these run.
		if request.Cluster == "" || ref.Cluster == request.Cluster {
			again = append(again, ref)
		}
	}
	if op.Status.Template == nil {
		return again
	}
	written := op.Status.Template.Spec.Workflow.Steps
	for _, w := range workflows {
		ws := w.OperationWorkflowStatus
		keys := loopKeys(written, ws)
		reset := ws.Steps
		if w.step != "" {
			var err error
			if _, reset, _, err = resetSteps(written, ws, keys, w.step, request.Only); err != nil {
				continue
			}
		}
		held := unstarted(op, ws.Cluster)
		add := func(name string, phase workflowv1alpha1.WorkflowStepPhase, is oamv1alpha1.WorkflowStepBase) {
			if phase == "" || phase == workflowv1alpha1.WorkflowStepPhasePending || phase == workflowv1alpha1.WorkflowStepPhaseSkipped {
				return
			}
			if ref := (v2alpha1.OperationStepRef{Cluster: ws.Cluster, Step: name}); !steps.SafeAgain(is.Name, is.Type) && !slices.Contains(again, ref) {
				again = append(again, ref)
			}
		}
		for _, s := range reset {
			if held[s.Name] {
				continue
			}
			is, _ := writtenAs(written, ws, keys, s.Name)
			add(s.Name, s.Phase, is)
			for _, sub := range s.SubStepsStatus {
				is, pass := writtenAs(written, ws, keys, sub.Name)
				name := sub.Name
				if pass {
					// The loop runs again as a whole.
					name = is.Name
				}
				add(name, sub.Phase, is)
			}
		}
	}
	return again
}

// restart does request: the workflows it acts on start over, or go on from its step.
func (wo operator) restart(ctx context.Context, request *v2alpha1.OperationRequest) error {
	op := wo.operation
	acts := acting(op, request)
	op.Status.CompletionTime = nil
	op.Status.Message = ""
	op.Status.StartsAt = nil
	op.Status.Starting = slices.DeleteFunc(op.Status.Starting, func(ref v2alpha1.OperationStepRef) bool {
		return request.Cluster == "" || ref.Cluster == request.Cluster
	})
	if len(op.Status.Starting) == 0 {
		op.Status.Starting = nil
	}
	if len(op.Status.Workflows) == 0 {
		// It failed before its first step, so it starts over.
		op.Status.Phase = v2alpha1.OperationPhasePending
		return nil
	}
	for _, ws := range startingPoints(acts, request) {
		if request.RefreshInputs {
			at := metav1.Now()
			if request.Time != nil {
				at = *request.Time
			}
			ws.Sources, ws.SourcesRefreshedAt = nil, &at
		} else if ws.step == "" {
			ws.SourcesRefreshedAt = nil
		}
		if err := wo.restartFrom(ctx, ws.OperationWorkflowStatus, ws.step, request); err != nil {
			return err
		}
	}
	op.Status.Phase = v2alpha1.OperationPhaseRunning
	return nil
}

// restartFrom resets step of ws and what follows it, or the whole workflow when step is empty: only step itself
// when request says so, and with its failedOnly less the children step started that succeeded.
func (wo operator) restartFrom(ctx context.Context, ws *v2alpha1.OperationWorkflowStatus, step string, request *v2alpha1.OperationRequest) error {
	op := wo.operation
	if step != "" {
		if err := wo.restartFromStep(ctx, ws, step, request); err != nil {
			return err
		}
	} else {
		// Whole-workflow restart: every recorded step is being re-attempted,
		// so snapshot everything before the wipe. Mirrors RestartWorkflow's
		// whole-workflow path exactly, including deleting the old
		// context-backend ConfigMap -- the wipe below drops the reference to
		// it, so leaving the object behind would just leak it.
		if ws.ContextBackend != nil {
			cm := &corev1.ConfigMap{}
			err := wo.live.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: ws.ContextBackend.Name}, cm)
			switch {
			case err == nil:
				if err := client.IgnoreNotFound(wo.cli.Delete(ctx, cm)); err != nil {
					return err
				}
			case !kerrors.IsNotFound(err):
				return err
			}
		}
		snapshotAttempts(ws, ws.Steps)
		ws.Mode = oamv1alpha1.WorkflowExecuteMode{}
		ws.Phase = ""
		ws.Message = ""
		ws.Suspend = false
		ws.SuspendState = ""
		ws.Terminated = false
		ws.Finished = false
		ws.ContextBackend = nil
		ws.Steps = nil
		ws.Children = nil
		ws.Sources = nil
		ws.StartTime = metav1.Time{}
		ws.EndTime = metav1.Time{}
	}
	return nil
}

// restartFromStep resets step of ws and, unless request is for it only, what follows it. What earlier steps wrote to the
// workflow's context stays, for the steps that read it.
func (wo operator) restartFromStep(ctx context.Context, ws *v2alpha1.OperationWorkflowStatus, stepName string, request *v2alpha1.OperationRequest) error {
	op := wo.operation
	if op.Status.Template == nil {
		return fmt.Errorf("operation %q has not resolved a template yet", op.Name)
	}

	// The engine does nothing in a workflow still marked as over. Its mode is how it is configured, and stays.
	ws.Terminated = false
	ws.Suspend = false
	ws.Finished = false
	ws.Phase = ""
	ws.Message = ""
	ws.SuspendState = ""
	if !ws.EndTime.IsZero() {
		ws.EndTime = metav1.Time{}
	}

	var cm *corev1.ConfigMap
	if ws.ContextBackend != nil {
		cm = &corev1.ConfigMap{}
		err := wo.live.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: ws.ContextBackend.Name}, cm)
		switch {
		case err == nil:
		case kerrors.IsNotFound(err):
			// Mirrors the whole-workflow path: a ConfigMap that's already
			// gone just means there's no recorded context to clean up, not
			// a reason to abort the restart.
			cm = nil
		default:
			return err
		}
	}

	stepStatus, affected, cm, err := resetSteps(op.Status.Template.Spec.Workflow.Steps, ws, cm, stepName, request.Only)
	if err != nil {
		return err
	}
	snapshotAttempts(ws, affected)
	ws.Steps = stepStatus
	keep := ""
	if request.FailedOnly {
		keep = stepName
	}
	forgetChildren(ws, affected, keep)

	if cm == nil {
		return nil
	}
	if request.RefreshInputs {
		delete(cm.Data, sources.PinnedSourcesKey)
	}
	return wo.cli.Update(ctx, cm)
}

// resetSteps takes step out of the status of ws, to run again, with every step that follows it unless only is given. It
// returns the status left, what was taken out, and kept, the workflow's context, without what those steps wrote to it. ws is
// not changed. step may be a sub-step, or a pass of a loop.
func resetSteps(steps []oamv1alpha1.WorkflowStep, ws *v2alpha1.OperationWorkflowStatus, kept *corev1.ConfigMap, step string, only bool) (left, taken []v2alpha1.OperationWorkflowStepStatus, _ *corev1.ConfigMap, err error) {
	mode := ws.Mode
	if only {
		steps, mode = independent(steps)
	} else {
		steps = wfexpressions.StepsWithReadDependencies(steps, &mode, celexpr.Roots...)
	}
	was, found := make([]workflowv1alpha1.WorkflowStepStatus, len(ws.Steps)), false
	restart := func(s *workflowv1alpha1.StepStatus) {
		if s.Name == step {
			// The engine restarts a workflow from a failed step only. An Operation may from any.
			s.Phase, found = workflowv1alpha1.WorkflowStepPhaseFailed, true
		}
	}
	for i := range ws.Steps {
		was[i] = *ws.Steps[i].WorkflowStepStatus.DeepCopy()
		restart(&was[i].StepStatus)
		for j := range was[i].SubStepsStatus {
			restart(&was[i].SubStepsStatus[j])
		}
	}
	if !found {
		return nil, nil, nil, fmt.Errorf("step %s not found", step)
	}
	is, kept, err := wfUtils.CleanStatusFromStep(steps, was, mode, kept, step)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, s := range ws.Steps {
		i := slices.IndexFunc(is, func(l workflowv1alpha1.WorkflowStepStatus) bool { return l.Name == s.Name })
		if i < 0 {
			taken = append(taken, s)
			continue
		}
		left = append(left, v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: is[i], Attempts: s.Attempts})
		for _, sub := range s.SubStepsStatus {
			if !slices.ContainsFunc(is[i].SubStepsStatus, func(l workflowv1alpha1.StepStatus) bool { return l.Name == sub.Name }) {
				taken = append(taken, v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: sub}})
			}
		}
	}
	return left, taken, kept, nil
}

// forgetChildren has the steps in affected choose and start their children afresh. The one called keep starts again only
// those of its children that did not succeed.
func forgetChildren(ws *v2alpha1.OperationWorkflowStatus, affected []v2alpha1.OperationWorkflowStepStatus, keep string) {
	reset := map[string]bool{}
	for _, s := range affected {
		reset[s.Name] = true
		for _, sub := range s.SubStepsStatus {
			reset[sub.Name] = true
		}
	}
	ws.Children = slices.DeleteFunc(ws.Children, func(c v2alpha1.OperationChild) bool { return reset[c.Step] && c.Step != keep })
	for i := range ws.Children {
		if c := &ws.Children[i]; c.Step == keep && c.Phase != v2alpha1.OperationPhaseSucceeded {
			c.Phase, c.Message = "", ""
		}
	}
}

// snapshotAttempts preserves affected steps' Attempts -- already recorded
// by the controller the moment each one completed (see recordStepCompletion
// in pkg/controller/.../operation/generator.go, called every reconcile, not
// just at restart) -- into ws.StepAttempts (pending re-attachment once the
// step's entry reappears -- see that field's doc), before
// restartFrom/restartFromStep removes the live entry. affected lists the
// step (and sub-step) status entries being reset -- for a whole-workflow
// restart that's every entry in ws.Steps; for a --step restart it's only
// the target step and its dependency set.
//
// Sub-steps aren't wrapped (no nested Attempts field of their own -- see
// OperationWorkflowStepStatus's doc), so recordStepCompletion never runs
// for them; their attempt history is still computed here, from their
// current status directly, the way top-level steps' used to be before the
// controller took over logging those.
func snapshotAttempts(ws *v2alpha1.OperationWorkflowStatus, affected []v2alpha1.OperationWorkflowStepStatus) {
	if ws.StepAttempts == nil {
		ws.StepAttempts = map[string][]v2alpha1.OperationStepAttempt{}
	}
	for _, s := range affected {
		if len(s.Attempts) > 0 {
			ws.StepAttempts[s.Name] = s.Attempts
		}
		for _, sub := range s.SubStepsStatus {
			// A sub-step still Running/Suspending when a restart snapshots
			// it hasn't actually completed -- recording it here would log a
			// non-terminal snapshot as though it were a finished attempt.
			if !wfTypes.IsStepFinish(sub.Phase, sub.Reason) {
				continue
			}
			recordAttempt(ws, sub.Name, sub)
		}
	}
}
```

**A role's session.** A run started from a role goes on without the session once a step has run. Before that, it is Cancelled when the session ends:

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/session.go
// sessionOver is why op may not start, or start again, or "": that was asked for from a role, and the session has ended
// before any step ran. One that has run a step goes on without the session, and what a parent starts is part of a run that
// has.
func (r *Reconciler) sessionOver(ctx context.Context, op *v2alpha1.Operation) (string, error) {
	who, again := op.CurrentInvoker(), op.Status.Restarted
	byParent := opoperation.IsChild(op) && (again == nil || again.StepSession != "")
	if who == nil || op.Status.FirstStepTime != nil || byParent {
		return "", nil
	}
	open, err := people.SessionOpen(ctx, r.APIReader, who.User, who.Credential, time.Now())
	if err != nil {
		return "", errors.Wrap(err, "find whether the session the Operation was started from is open")
	}
	if open {
		return "", nil
	}
	_, role, _ := sessions.RoleOf(who.User)
	did, next := "started", "start a new Operation"
	if again != nil {
		did, next = "restarted", "restart it"
	}
	by := ""
	if who.Person != "" {
		by = " that " + who.Person + " " + did + " it from"
	}
	return fmt.Sprintf("the session of role %s%s has ended, so it was not run: assume the role again and %s", role, by, next), nil
}

// noteFirstStep records in op that a step has run, once one has in ws since op was last restarted. One that waits at g for
// approval has not.
func noteFirstStep(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, g *approvalGate) {
	if op.Status.FirstStepTime != nil {
		return
	}
	held := map[string]bool{}
	for _, ref := range g.waitingIn(ws, op.Status.Approval) {
		held[ref.Step] = true
	}
	for _, s := range ws.Steps {
		switch s.Phase { //nolint:exhaustive // the rest have run, or run now
		case "", workflowv1alpha1.WorkflowStepPhasePending, workflowv1alpha1.WorkflowStepPhaseSkipped:
			continue
		}
		if !held[s.Name] && ranSince(&s, op.Status.Restarted) {
			now := metav1.Now()
			op.Status.FirstStepTime = &now
			return
		}
	}
}

// ranSince reports whether s, or a step in it, was run after the restart, which leaves the steps before its own as they were.
func ranSince(s *v2alpha1.OperationWorkflowStepStatus, restart *v2alpha1.OperationRestarted) bool {
	if restart == nil {
		return true
	}
	// Both are kept to the second.
	since := func(at metav1.Time) bool { return at.Unix() >= restart.Time.Unix() }
	return since(s.FirstExecuteTime) || since(s.LastExecuteTime) ||
		slices.ContainsFunc(s.SubStepsStatus, func(sub workflowv1alpha1.StepStatus) bool {
			return since(sub.FirstExecuteTime) || since(sub.LastExecuteTime)
		})
}
```

## Approval: which steps wait, for how many

- **`needed` is one number for the whole run**: the most that any held step asks for, its own rules and its children's together.
- **Every held step waits**, not the first alone. With `approval.before` that is the named step, and any dispatch step whose children would have waited. With no `before` it is every top-level step, so nothing runs.
- **Enough approvals open all of them at once.** A later held step doesn't ask again.
- `expiresAfter` is the parent's own. A child covered by its parent has none.
- A child waits for its own approval if its template has `requireDirectGrant`, or once a person restarts it by itself.

```go
// pkg/oam/operation/approval.go
// Held are the top-level steps of spec, which a is of, that wait for approval, and how many people must give it: those its
// template names, and a dispatch step whose children would wait, so that one approval covers them. A child that needs a
// direct grant waits for its own. rules is which of spec's rules apply. Before they are worked out it is nil, and they all do.
func (a *Assessment) Held(spec *v2alpha1.OperationTemplateSpec, rules *v2alpha1.OperationResolvedApproval) ([]string, int32) {
	own, before := int32(0), ""
	if given := spec.Approval; given != nil {
		before = given.Before
		if len(given.Rules) == 0 || given.Count != nil {
			own = ptr.Deref(given.Count, 1)
		}
		for i, rule := range given.Rules {
			if rules == nil || slices.ContainsFunc(rules.Rules, func(m v2alpha1.OperationMatchedRule) bool { return int(m.Rule) == i }) {
				own = max(own, ptr.Deref(rule.Count, 1))
			}
		}
	}
	var held []string
	var needed int32
	for _, s := range spec.Workflow.Steps {
		people := a.dispatched[s.Name].needed
		for _, sub := range s.SubSteps {
			people = max(people, a.dispatched[sub.Name].needed)
		}
		if before == "" || before == s.Name {
			people = max(people, own)
		}
		if people > 0 {
			held, needed = append(held, s.Name), max(needed, people)
		}
	}
	return held, needed
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/approval.go
// approvalGate holds the steps of one reconcile that nobody has approved yet.
type approvalGate struct {
	shut []string
	// unsafe are the top-level steps not to be run twice, true for those that only hold such steps. safeInside are the
	// sub-steps that may be.
	unsafe     map[string]bool
	safeInside map[string]bool
	// cluster is the one whose steps the gate now guards, and starting is told of an unsafe step there before it runs.
	cluster  string
	starting func(step string) error
	needed   int32
	given    int
	// reached are the steps that came to the gate.
	reached []v2alpha1.OperationStepRef
}

// approvalGate is the gate op's steps meet: open to all of them once enough people have approved.
func (r *Reconciler) approvalGate(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget) (*approvalGate, error) {
	spec := &op.Status.Template.Spec
	a, err := opoperation.Assess(op.Status.Template, op.Status.ChildTemplates)
	if err != nil {
		return nil, err
	}
	g := &approvalGate{}
	if !covered(op) {
		matched, err := matchRules(ctx, op, target)
		if err != nil {
			return nil, err
		}
		g.shut, g.needed = a.Held(spec, matched)
	}
	if a := op.Status.Approval; a != nil {
		g.given = len(a.Approvals)
	}
	g.unsafe, g.safeInside = map[string]bool{}, map[string]bool{}
	for _, s := range opoperation.Unrepeatable(spec, a.Repeatable) {
		g.unsafe[s.Name] = len(s.SubSteps) > 0 || s.ForEach != nil
		for _, sub := range s.SubSteps {
			g.safeInside[sub.Name] = s.ForEach == nil && a.Repeatable[sub.Type]
		}
	}
	if g.given >= int(g.needed) {
		g.shut = nil
	}
	return g, nil
}

// covered reports whether whoever approved the Operation that dispatched op approved op with it: not where its template
// takes a grant of its own, nor once a person restarts it by itself.
func covered(op *v2alpha1.Operation) bool {
	return opoperation.IsChild(op) && !opoperation.NeedsDirectGrant(&op.Status.Template.Spec) &&
		(op.Status.Approval == nil || op.Status.Approval.RestartedBy == "")
}

func (g *approvalGate) guard(runners []wfTypes.TaskRunner) []wfTypes.TaskRunner {
	out := slices.Clone(runners)
	for i, r := range runners {
		outer, unsafe := g.unsafe[r.Name()]
		switch {
		case slices.Contains(g.shut, r.Name()):
			out[i] = heldRunner{TaskRunner: r, gate: g}
		case unsafe:
			out[i] = unsafeRunner{TaskRunner: r, gate: g, outer: outer}
		}
	}
	return out
}

// record writes into op what waits at the gate, and Suspends op when nothing else in it is running.
func (g *approvalGate) record(op *v2alpha1.Operation) {
	if op.IsTerminal() {
		return
	}
	a := op.Status.Approval
	var waiting []v2alpha1.OperationStepRef
	busy := false
	for i := range op.Status.Workflows {
		ws := &op.Status.Workflows[i]
		if opoperation.WorkflowOver(ws) || queued(op, i) {
			continue
		}
		held := g.waitingIn(ws, a)
		waiting = append(waiting, held...)
		busy = busy || (ws.Phase != workflowv1alpha1.WorkflowStateSuspending && (len(held) == 0 || len(held) < runningSteps(ws)))
	}
	if len(waiting) == 0 {
		if a != nil && len(a.WaitingFor) > 0 {
			a.WaitingFor, a.ExpiresAt, op.Status.Message = nil, nil, ""
		}
		return
	}
	if a == nil {
		a = &v2alpha1.OperationApprovalStatus{}
		op.Status.Approval = a
	}
	if len(a.WaitingFor) == 0 {
		now := metav1.Now()
		a.Since, a.ExpiresAt = &now, nil
		if after := op.Status.Template.Spec.Approval; after != nil && after.ExpiresAfter != nil {
			a.ExpiresAt = &metav1.Time{Time: now.Add(after.ExpiresAfter.Duration)}
		}
	}
	a.WaitingFor, a.Needed = waiting, g.needed
	op.Status.Message = fmt.Sprintf("%s before %s", g.message(), opoperation.StepNames(op, waiting))
	if !busy {
		op.Status.Phase = v2alpha1.OperationPhaseSuspended
	}
}

// waitingIn are the steps of ws held at g. One still waits when the engine passed it over this time.
func (g *approvalGate) waitingIn(ws *v2alpha1.OperationWorkflowStatus, a *v2alpha1.OperationApprovalStatus) []v2alpha1.OperationStepRef {
	var out []v2alpha1.OperationStepRef
	for _, s := range ws.Steps {
		ref := v2alpha1.OperationStepRef{Cluster: ws.Cluster, Step: s.Name}
		if (s.Phase == workflowv1alpha1.WorkflowStepPhaseRunning || s.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending) &&
			(slices.Contains(g.reached, ref) || (a != nil && slices.Contains(g.shut, s.Name) && slices.Contains(a.WaitingFor, ref))) {
			out = append(out, ref)
		}
	}
	return out
}

// lapsed reports whether op waited for approval longer than its template allows.
func lapsed(op *v2alpha1.Operation) bool {
	return op.AwaitsApproval() && op.Status.Approval.ExpiresAt != nil && !time.Now().Before(op.Status.Approval.ExpiresAt.Time)
}

// untilLapse is how long to leave a waiting op: at most atMost, and not past its lapse.
func untilLapse(op *v2alpha1.Operation, atMost time.Duration) time.Duration {
	if op.AwaitsApproval() && op.Status.Approval.ExpiresAt != nil {
		return min(atMost, max(time.Until(op.Status.Approval.ExpiresAt.Time), time.Second))
	}
	return atMost
}
```

**Approving while another cluster works** is allowed. The rule is whether something waits (`AwaitsApproval`), not the phase. A run with one cluster held and one working is `Running`, with `status.approval.waitingFor` set, and becomes `Suspended` once nothing else moves.

**An approval that lapses** ends the run `Cancelled`. A step in doubt is looked at first: a run with `status.starting` set is `Suspended`, however long its approval has waited.

A start delay runs beside an approval that covers every step, so ten minutes and an approval is not ten minutes after the approval:

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/operation_controller.go
// begin marks op Running on its target, and reports whether it was not before.
func begin(op *v2alpha1.Operation, target *resolvedTarget) (bool, error) {
	was := op.DeepCopy()
	if len(op.Status.Workflows) == 0 {
		for _, cluster := range op.Spec.Clusters {
			ws := v2alpha1.OperationWorkflowStatus{Cluster: cluster}
			if p := target.in(cluster); p != nil {
				var err error
				if ws.Namespace, err = p.Namespace(); err != nil {
					return false, fmt.Errorf("component %s: %w", op.Spec.Target.Name, err)
				}
			}
			op.Status.Workflows = append(op.Status.Workflows, ws)
		}
		if !opoperation.IsChild(op) {
			holdStart(op)
		}
	}
	if opoperation.Exclusive(op, &op.Status.Template.Spec) {
		setCondition(op, v2alpha1.OperationConditionLeaseHeld, true, "Acquired", "")
	}
	if op.Status.Phase == "" || op.Status.Phase == v2alpha1.OperationPhasePending {
		op.Status.Phase, op.Status.Message = v2alpha1.OperationPhaseRunning, ""
		if len(was.Status.Workflows) == 0 && slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool { return ws.Suspend }) {
			op.Status.Message = "waiting to be resumed before its first step"
		}
	}
	if op.Status.StartTime.IsZero() {
		op.Status.StartTime = metav1.Now()
	}
	return !equality.Semantic.DeepEqual(was, op), nil
}

// holdStart has op, which is about to start for the first time, wait before its first step as its template asks.
func holdStart(op *v2alpha1.Operation) {
	spec := &op.Status.Template.Spec
	for i := range op.Status.Workflows {
		op.Status.Workflows[i].Suspend = spec.StartSuspended
	}
	if spec.StartDelay != nil {
		// The API server keeps whole seconds, so the next one.
		op.Status.StartsAt = &metav1.Time{Time: time.Now().Add(spec.StartDelay.Duration).Truncate(time.Second).Add(time.Second)}
	}
}

// untilStart is how long op still waits before its first step. A run whose every step waits for approval at gate asks for
// it while the delay runs out.
func untilStart(op *v2alpha1.Operation, gate *approvalGate) time.Duration {
	if op.Status.StartsAt == nil {
		return 0
	}
	left := time.Until(op.Status.StartsAt.Time)
	if left <= 0 {
		op.Status.StartsAt, op.Status.Phase, op.Status.Message = nil, v2alpha1.OperationPhaseRunning, ""
		return 0
	}
	if len(gate.shut) == len(op.Status.Template.Spec.Workflow.Steps) {
		return 0
	}
	return left
}
```

## Unsafe steps inside groups and loops

The step that does the work is what goes on record. For a sub-step that is its own name, and for a loop's pass the pass's, such as `save-0-dump`. A group or a loop does nothing itself and is never recorded: its runner only wraps the engine it is given, so that what is inside is guarded as it would be outside. In a group, a sub-step that says it is safe is left alone. In a loop, every pass is guarded, since the passes aren't known by name until it runs.

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/approval.go
// unsafeRunner runs a step that is not to be run twice, or one with such steps inside it, whose own runners it wraps. The
// step is put on record before it runs, once its checks have let it that far, and its first failure is its last: the
// engine would try it again, up to wfTypes.MaxWorkflowStepErrorRetryTimes times.
type unsafeRunner struct {
	wfTypes.TaskRunner
	gate *approvalGate
	// outer is a group or loop, which does nothing itself.
	outer bool
}

// Run implements wfTypes.Engine.
func (e unsafeEngine) Run(ctx monitorContext.Context, runners []wfTypes.TaskRunner, dag bool) error {
	out := slices.Clone(runners)
	for i, r := range runners {
		if !e.gate.safeInside[r.Name()] {
			out[i] = unsafeRunner{TaskRunner: r, gate: e.gate}
		}
	}
	return e.Engine.Run(ctx, out, dag)
}
```

Resuming after a stop runs again only the steps in `status.starting`: a loop goes on at the pass it stopped in.

## One run, and one child, from another

A dispatch step is looked at every few seconds, and KubeVela may stop between creating a child and writing that down. What keeps a child from running twice is the **step session**: which run of its parent it is for.

| | |
|---|---|
| Its value | `"0"` for the first run. After a restart that takes in this cluster, the number of that restart among all the run was ever asked: `droppedAttempts` + its place in `attempts` + 1 |
| When it can't be told | `""`, once 50 later requests have pushed the restart off the record. A child is then taken to have run |
| Where a child has it | the annotation on the child, and `stepSession` on the restart it was asked for |

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/dispatch.go
// runOf tells the runs of op in cluster apart: it is the number, in all op was ever asked, of the restart that began this
// one. It is on record before any step runs. Once so much was asked since that the restart is off the record, it is "".
func runOf(op *v2alpha1.Operation, cluster string) string {
	if i := lastRestart(op, cluster); i >= 0 {
		return strconv.FormatInt(op.Status.DroppedAttempts+int64(i)+1, 10)
	}
	if op.Status.DroppedAttempts > 0 {
		return ""
	}
	return firstRun
}

func lastRestart(op *v2alpha1.Operation, cluster string) int {
	for i := len(op.Status.Attempts) - 1; i >= 0; i-- {
		if a := &op.Status.Attempts[i]; a.Action == v2alpha1.OperationActionRestart && a.Refused == "" && (a.Cluster == "" || a.Cluster == cluster) {
			return i
		}
	}
	return -1
}

// ranFor reports whether child was started, or started again, in its parent's run. With no telling which run that is, it
// was: nothing runs twice for want of a record.
func ranFor(child *v2alpha1.Operation, run string) bool {
	return run == "" || child.Annotations[v2alpha1.AnnotationOperationStepSession] == run ||
		slices.ContainsFunc(child.Status.Attempts, func(a v2alpha1.OperationAttempt) bool {
			return a.Action == v2alpha1.OperationActionRestart && a.StepSession == run
		})
}

// startedAs reports whether child is want, or what an earlier run of the step made of it.
func startedAs(child, want *v2alpha1.Operation) bool {
	a, b := opoperation.ParentOf(child), opoperation.ParentOf(want)
	return a != nil && a.UID == b.UID && child.Annotations[v2alpha1.AnnotationOperationStep] == want.Annotations[v2alpha1.AnnotationOperationStep] &&
		equality.Semantic.DeepEqual(child.Spec.Target, want.Spec.Target) && slices.Equal(child.Spec.Clusters, want.Spec.Clusters)
}

// sameWork reports whether child does what want would, whoever either is for.
func sameWork(child, want *v2alpha1.Operation) bool {
	spec := child.Spec.DeepCopy()
	spec.Invoker = want.Spec.Invoker
	return equality.Semantic.DeepEqual(*spec, want.Spec)
}

// refusedRun is why child did not start again for its parent's run, or "".
func refusedRun(child *v2alpha1.Operation, run string) string {
	for i := range child.Status.Attempts {
		if a := &child.Status.Attempts[i]; run != "" && a.Action == v2alpha1.OperationActionRestart && a.StepSession == run && a.Refused != "" {
			return a.Refused
		}
	}
	return ""
}

// askedBy is who op runs for in cluster.
func askedBy(op *v2alpha1.Operation, cluster string) string {
	if i := lastRestart(op, cluster); i >= 0 {
		return op.Status.Attempts[i].By
	}
	return op.Spec.Invoker.User
}
```

For a child of the name that is already there:

```mermaid
flowchart TB
    A{"is it this parent's, from this step,<br/>on this target and cluster? (startedAs)"} -->|no| N["try the name with the hash.<br/>If that is taken too, this child failed"]
    A -->|yes| B{"was it run in this session? (ranFor)"}
    B -->|yes| S["use it as it stands, or fail<br/>if it refused to run again"]
    B -->|no| C{"is it over?"}
    C -->|no| W["wait: the earlier run ends first"]
    C -->|yes| D{"same template, parameters,<br/>clusters? (sameWork)"}
    D -->|yes| R["restart it, forced, for this session"]
    D -->|no| X["delete it, and create it anew"]
```

`sameWork` compares the whole `spec` but for the invoker. Restarting goes back to the same child, so its attempts tell the whole story, and it is deleted only when what it is to do has changed.

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/dispatch.go
// names are what the child of step for component in cluster is called, and called instead when that name is taken. Two
// workflows of one Operation may each act on the same cluster, when the step names it.
func (d *dispatcher) names(step, component, cluster string) (name, otherwise string) {
	if cluster != d.ws.Cluster && d.op.Spec.Removal == nil {
		cluster += "-from-" + d.ws.Cluster
	}
	return opoperation.ChildNames(d.op.Name, step, component, cluster)
}

// choose are the children step is to have, none started: one for each component selected in each cluster it is for, and
// those this same run of the step started before KubeVela stopped, without having it on record.
func (d *dispatcher) choose(step string, what *opoperation.DispatchProperties, live map[string]*v2alpha1.Operation, run string) ([]v2alpha1.OperationChild, error) {
	if !d.target.inApplication() {
		return nil, fmt.Errorf("Application %s is gone, and has no components to dispatch to", d.op.Spec.Target.Name)
	}
	taken := map[string]bool{}
	for _, ws := range d.op.Status.Workflows {
		for _, c := range ws.Children {
			taken[c.Name] = true
		}
	}
	var out []v2alpha1.OperationChild
	for _, cluster := range what.ClustersIn(d.op, d.ws.Cluster) {
		components, err := d.chosenIn(cluster, step, what, live, run)
		if err != nil {
			return nil, err
		}
		for _, component := range components {
			name, otherwise := d.names(step, component, cluster)
			if taken[name] {
				name = otherwise
			}
			taken[name] = true
			out = append(out, v2alpha1.OperationChild{Name: name, Step: step, Template: what.Template, Component: component, Cluster: cluster})
		}
	}
	return out, nil
}

// chosenIn are the components choose has a child for in cluster.
func (d *dispatcher) chosenIn(cluster, step string, what *opoperation.DispatchProperties, live map[string]*v2alpha1.Operation, run string) ([]string, error) {
	if cluster != d.ws.Cluster {
		if _, err := multicluster.GetVirtualCluster(d.ctx, d.Client, cluster); err != nil {
			return nil, fmt.Errorf("cluster %s: %w", cluster, err)
		}
	}
	var out []string
	for _, component := range d.target.app.Spec.Components {
		if want := what.Selector.ComponentType; want != "" && !opoperation.SameType(want, component.Type) {
			continue
		}
		placements, err := opoperation.Placements(d.ctx, d.Client, d.target.app,
			&v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: d.target.app.Name, Name: component.Name})
		if err != nil {
			return nil, err
		}
		at := slices.IndexFunc(placements, func(p opoperation.Placement) bool { return p.Cluster == cluster })
		if at < 0 {
			continue
		}
		if len(what.Selector.MatchLabels) > 0 {
			has, err := d.labelsOf(component.Name, &placements[at])
			if err != nil {
				return nil, err
			}
			if !labels.SelectorFromSet(what.Selector.MatchLabels).Matches(labels.Set(has)) {
				continue
			}
		}
		out = append(out, component.Name)
	}
	var started []string
	for _, child := range live {
		if component := child.Spec.Target.Name; child.Annotations[v2alpha1.AnnotationOperationStep] == step && ranFor(child, run) && slices.Contains(child.Spec.Clusters, cluster) &&
			!slices.Contains(out, component) {
			if name, otherwise := d.names(step, component, cluster); child.Name == name || child.Name == otherwise {
				started = append(started, component)
			}
		}
	}
	slices.Sort(started)
	return append(out, started...), nil
}

// labelsOf are the labels of the main object of component where p says it is.
func (d *dispatcher) labelsOf(component string, p *opoperation.Placement) (map[string]string, error) {
	namespace, err := p.Namespace()
	if err != nil {
		return nil, fmt.Errorf("component %s: %w", component, err)
	}
	if namespace == d.target.app.Namespace {
		namespace = ""
	}
	i := slices.IndexFunc(d.target.appFile.Components, func(c common.ApplicationComponent) bool { return c.Name == component })
	if i < 0 {
		return nil, nil
	}
	_, _, output, _, err := d.target.handler.CheckComponentHealth(d.target.appParser, d.target.appFile)(d.ctx, d.target.appFile.Components[i], nil, p.Recorded, namespace)
	if err != nil {
		return nil, fmt.Errorf("read component %s: %w", component, err)
	}
	if output == nil {
		return nil, nil
	}
	return output.GetLabels(), nil
}

// create creates want for c, under its other name where the first is taken, and returns what is there of it. It returns
// nothing when c is refused, which is c's end.
func (d *dispatcher) create(c *v2alpha1.OperationChild, want *v2alpha1.Operation) (*v2alpha1.Operation, error) {
	_, otherwise := d.names(c.Step, c.Component, c.Cluster)
	for {
		child := want.DeepCopy()
		err := d.Create(d.ctx, child)
		if kerrors.IsAlreadyExists(err) {
			there := &v2alpha1.Operation{}
			if err := d.APIReader.Get(d.ctx, client.ObjectKeyFromObject(want), there); err != nil {
				return nil, err
			}
			if startedAs(there, want) {
				return there, nil
			}
			if want.Name != otherwise {
				want.Name, c.Name = otherwise, otherwise
				continue
			}
			c.Phase, c.Message = v2alpha1.OperationPhaseFailed, "not started: there is another Operation of that name"
			return nil, nil
		}
		if kerrors.IsForbidden(err) || kerrors.IsInvalid(err) || kerrors.IsBadRequest(err) {
			c.Phase, c.Message = v2alpha1.OperationPhaseFailed, "not started: "+err.Error()
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return child, nil
	}
}

// see records in c how child, which is nil when it is gone, stands.
func see(c *v2alpha1.OperationChild, child *v2alpha1.Operation) {
	if child == nil {
		c.Phase, c.Message = v2alpha1.OperationPhaseCancelled, "deleted before it was over"
		return
	}
	if c.Phase, c.Message = child.Status.Phase, child.Status.Message; c.Phase == "" {
		c.Phase = v2alpha1.OperationPhasePending
	}
}

// outcome is what the children of step, once each has been looked at, make of it.
func (d *dispatcher) outcome(step string, failure opoperation.ChildFailure, held error) (message string, waiting bool, err error) {
	children := d.of(step)
	succeeded, open, bad := 0, []string(nil), []string(nil)
	for i := range children {
		switch c := &children[i]; {
		case c.Phase == v2alpha1.OperationPhaseSucceeded:
			succeeded++
		case c.Over():
			bad = append(bad, ended(c))
		case c.Phase == "":
			open = append(open, c.Name+" (not started)")
		default:
			open = append(open, fmt.Sprintf("%s (%s)", c.Name, c.Phase))
		}
	}
	if len(open) > 0 {
		message := fmt.Sprintf("waiting for %d of %d Operations: %s", len(open), len(children), atMost(open, ", "))
		if held != nil {
			message += "; " + held.Error()
		}
		return message, true, nil
	}
	message = fmt.Sprintf("%d of %d Operations succeeded", succeeded, len(children))
	if len(bad) > 0 {
		message += "; " + atMost(bad, "; ")
	}
	if need := failure.Needs(len(children)); succeeded < need {
		return "", false, fmt.Errorf("%s, and %d must", message, need)
	}
	return message, false, nil
}

// end has child terminate, for op.
func (r *Reconciler) end(ctx context.Context, op, child *v2alpha1.Operation) error {
	if child.DeletionTimestamp != nil || child.Status.Request != nil && child.Status.Request.Action == v2alpha1.OperationActionTerminate {
		return nil
	}
	err := r.ask(ctx, child, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: "Operation " + op.Name})
	if kerrors.IsConflict(err) || kerrors.IsNotFound(err) {
		return nil
	}
	return err
}
```

- **`-from-<workflow's cluster>` is added to the cluster** before the name is made, where a step names a cluster that is not its workflow's own.
- **`matchLabels` reads the live main object**, in the child's cluster. One that isn't there has no labels, so it doesn't match. One that can't be read is an error: the step says so, and is tried again if it was only out of reach.
- A child doesn't outlive its step. When a step's timeout passes, its children are ended and what became of them decides the step.

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/dispatch.go
// cutOff ends c, whose step's timeout has passed. One that is over by then keeps how it ended.
func (d *dispatcher) cutOff(c *v2alpha1.OperationChild, child *v2alpha1.Operation, run string) error {
	if c.Over() {
		return nil
	}
	if child == nil && c.Phase == "" || child != nil && !ranFor(child, run) && child.IsTerminal() && child.Status.Request == nil {
		c.Phase, c.Message = v2alpha1.OperationPhaseCancelled, "not started before the step's timeout"
		return nil
	}
	if child == nil || child.Status.Request == nil || child.Status.Request.Action != v2alpha1.OperationActionRestart {
		if see(c, child); c.Over() {
			return nil
		}
	}
	return d.end(d.ctx, d.op, child)
}

// Run implements wfTypes.TaskRunner.
func (t timedRunner) Run(ctx wfContext.Context, options *wfTypes.TaskRunOptions) (workflowv1alpha1.StepStatus, *wfTypes.Operation, error) {
	own := *options
	own.Engine = timedEngine{Engine: options.Engine, dispatcher: t.dispatcher}
	own.PreCheckHooks = slices.Clone(options.PreCheckHooks)
	for i, check := range options.PreCheckHooks {
		own.PreCheckHooks[i] = func(step oamv1alpha1.WorkflowStep, o *wfTypes.PreCheckOptions) (*wfTypes.PreCheckResult, error) {
			result, err := check(step, o)
			if err != nil || !result.Timeout || step.Type != opoperation.DispatchStepType || !timeIsUp(step, options.StepStatus[step.Name]) {
				return result, err
			}
			t.dispatcher.late[step.Name] = true
			return &wfTypes.PreCheckResult{}, nil
		}
	}
	return t.TaskRunner.Run(ctx, &own)
}

// timeIsUp reports whether step's own timeout has passed, and not only that of the group it is in.
func timeIsUp(step oamv1alpha1.WorkflowStep, status workflowv1alpha1.StepStatus) bool {
	timeout, err := time.ParseDuration(step.Timeout)
	return err == nil && !status.FirstExecuteTime.IsZero() && time.Since(status.FirstExecuteTime.Time) > timeout
}
```

## The engine's own records

The engine keeps a ConfigMap for each cluster's workflow, and caches in memory, both by the instance's name. So the name has to differ for each cluster, and for two Operations of the same name one after the other:

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/generator.go
// instanceName is what the engine keeps the state of op's workflow in cluster under: in its caches, and in the name of a
// ConfigMap. The hash keeps apart Operation a in cluster b and Operation a-b.
func instanceName(op *v2alpha1.Operation, cluster string) string {
	sum := sha256.Sum256([]byte(string(op.UID) + "/" + op.Name + "/" + cluster))
	return op.Name[:min(len(op.Name), 200)] + "-" + hex.EncodeToString(sum[:])[:10]
}

// buildWorkflowInstance builds the WorkflowInstance to run in ws's cluster from the
// Operation's resolved (snapshotted) template, carrying forward any
// in-progress WorkflowRunStatus from a previous reconcile of the same
// Operation so the embedded engine can resume mid-workflow rather than
// restart every reconcile.
func buildWorkflowInstance(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus) *wfTypes.WorkflowInstance {
	return &wfTypes.WorkflowInstance{
		WorkflowMeta: wfTypes.WorkflowMeta{
			Name:        instanceName(op, ws.Cluster),
			Namespace:   op.Namespace,
			Annotations: op.Annotations,
			Labels:      op.Labels,
			UID:         op.UID,
			ChildOwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: v2alpha1.SchemeGroupVersion.String(),
					Kind:       v2alpha1.OperationKind,
					Name:       op.Name,
					UID:        op.UID,
					Controller: ptr.To(true),
				},
			},
		},
		Mode:   op.Status.Template.Spec.Workflow.Mode,
		Steps:  op.Status.Template.Spec.Workflow.Steps,
		Status: toEngineStatus(*ws),
	}
}

// toEngineStatus converts ws to the shape the embedded engine understands,
// unwrapping each step back to its plain WorkflowStepStatus -- the engine
// has no notion of our own per-step Attempts history.
func toEngineStatus(ws v2alpha1.OperationWorkflowStatus) workflowv1alpha1.WorkflowRunStatus {
	var steps []workflowv1alpha1.WorkflowStepStatus
	if len(ws.Steps) > 0 {
		steps = make([]workflowv1alpha1.WorkflowStepStatus, len(ws.Steps))
		for i, s := range ws.Steps {
			steps[i] = s.WorkflowStepStatus
		}
	}
	return workflowv1alpha1.WorkflowRunStatus{
		Mode:           ws.Mode,
		Phase:          ws.Phase,
		Message:        ws.Message,
		Suspend:        ws.Suspend,
		SuspendState:   ws.SuspendState,
		Terminated:     ws.Terminated,
		Finished:       ws.Finished,
		ContextBackend: ws.ContextBackend,
		Steps:          steps,
		StartTime:      ws.StartTime,
		EndTime:        ws.EndTime,
	}
}

// operationWorkflowStatusFromEngine converts the embedded engine's own
// status (just returned by ExecuteRunners) back into our shape, wrapping
// each step, reattaching its Attempts history from previous -- either
// carried forward from that same step's own live entry (a step that
// stayed live across this reconcile) or, for a step a restart just
// removed and the engine is only now recreating, from previous's pending
// StepAttempts (see that field's doc on OperationWorkflowStatus) -- and
// recording this step's own completion into Attempts if it just reached a
// terminal phase (see recordStepCompletion).
func operationWorkflowStatusFromEngine(engineStatus workflowv1alpha1.WorkflowRunStatus, previous v2alpha1.OperationWorkflowStatus) v2alpha1.OperationWorkflowStatus {
	attemptsByName := make(map[string][]v2alpha1.OperationStepAttempt, len(previous.Steps)+len(previous.StepAttempts))
	for _, s := range previous.Steps {
		if len(s.Attempts) > 0 {
			attemptsByName[s.Name] = s.Attempts
		}
	}
	for name, attempts := range previous.StepAttempts {
		attemptsByName[name] = attempts
	}

	consumed := make(map[string]bool, len(engineStatus.Steps))
	var steps []v2alpha1.OperationWorkflowStepStatus
	if len(engineStatus.Steps) > 0 {
		steps = make([]v2alpha1.OperationWorkflowStepStatus, len(engineStatus.Steps))
		for i, s := range engineStatus.Steps {
			consumed[s.Name] = true
			steps[i] = v2alpha1.OperationWorkflowStepStatus{
				WorkflowStepStatus: s,
				Attempts:           recordStepCompletion(attemptsByName[s.Name], s),
			}
		}
	}

	// op.Status.Template is a one-time snapshot (never
	// re-resolved after the first reconcile -- see resolveTemplate), so a
	// step name that ever had a pending attempt is guaranteed to reappear
	// in engineStatus.Steps eventually -- but "eventually" isn't "this
	// reconcile": if the workflow suspends, fails, or is otherwise not
	// progressed before that happens, whatever in attemptsByName wasn't
	// just reattached above has to be carried forward here, or it's lost
	// for good the moment this return value replaces op.Status.Workflows.
	var pending map[string][]v2alpha1.OperationStepAttempt
	for name, attempts := range attemptsByName {
		if consumed[name] {
			continue
		}
		if pending == nil {
			pending = make(map[string][]v2alpha1.OperationStepAttempt, len(attemptsByName))
		}
		pending[name] = attempts
	}

	return v2alpha1.OperationWorkflowStatus{
		Cluster:            previous.Cluster,
		Namespace:          previous.Namespace,
		Mode:               engineStatus.Mode,
		Phase:              engineStatus.Phase,
		Message:            engineStatus.Message,
		Suspend:            engineStatus.Suspend,
		SuspendState:       engineStatus.SuspendState,
		Terminated:         engineStatus.Terminated,
		Finished:           engineStatus.Finished,
		ContextBackend:     engineStatus.ContextBackend,
		Steps:              steps,
		StartTime:          engineStatus.StartTime,
		EndTime:            engineStatus.EndTime,
		StepAttempts:       pending,
		Children:           previous.Children,
		Sources:            previous.Sources,
		SourcesRefreshedAt: previous.SourcesRefreshedAt,
	}
}

// recordStepCompletion appends a new attempt to attempts the moment s
// reaches a terminal phase (succeeded, failed, or skipped -- the same
// check the embedded engine itself uses, wfTypes.IsStepFinish, to decide a
// step is done), so every completed execution gets logged exactly once --
// the original run included, not only ones later superseded by a restart.
// s.ID (stable for one execution, see OperationWorkflowStepStatus's doc) is
// what makes "exactly once" possible: a step sitting in the same terminal
// phase across many reconciles has the same ID each time, so comparing
// against the last recorded attempt's ID is enough to avoid duplicates
// without any other bookkeeping.
func recordStepCompletion(attempts []v2alpha1.OperationStepAttempt, s workflowv1alpha1.WorkflowStepStatus) []v2alpha1.OperationStepAttempt {
	if !wfTypes.IsStepFinish(s.Phase, s.Reason) {
		return attempts
	}
	if last := len(attempts) - 1; last >= 0 && attempts[last].ID == s.ID {
		return attempts
	}
	return append(attempts, v2alpha1.OperationStepAttempt{
		AttemptNumber: int64(len(attempts) + 1),
		ID:            s.ID,
		Phase:         s.Phase,
		Message:       s.Message,
		Reason:        s.Reason,
		StartTime:     s.FirstExecuteTime,
	})
}
```

The ConfigMap is `workflow-<instance>-context`, owned by the Operation.

## The definitions a run keeps

`status.definitions` is a JSON list, compressed with zstd, of the definitions the template's steps and sources are pinned to, each with the DefinitionRevision it came from. A child gets the ones its parent kept, and never reads newer ones.

```go
// pkg/oam/operation/definitions.go
// KeptDefinition is a definition as an Operation found it when it started: a step's or a source's.
type KeptDefinition struct {
	Namespace string                          `json:"namespace"`
	Revision  string                          `json:"revision"`
	Step      *v1beta1.WorkflowStepDefinition `json:"step,omitempty"`
	Source    *v1beta1.SourceDefinition       `json:"source,omitempty"`
}

// KeepDefinitions reads the definitions that taken's steps and sources are pinned to, for the Operation's status.
func KeepDefinitions(ctx context.Context, cli client.Reader, taken ...v2alpha1.OperationTemplateSnapshot) (*v2alpha1.OperationDefinitions, error) {
	return keep(taken, func(kind string, key client.ObjectKey) (KeptDefinition, error) {
		rev := &v1beta1.DefinitionRevision{}
		if err := cli.Get(ctx, key, rev); err != nil {
			return KeptDefinition{}, err
		}
		out := KeptDefinition{Namespace: key.Namespace, Revision: key.Name}
		if kind == stepKind {
			def := &rev.Spec.WorkflowStepDefinition
			out.Step = &v1beta1.WorkflowStepDefinition{ObjectMeta: keptMeta(def.ObjectMeta, key.Namespace), Spec: *def.Spec.DeepCopy()}
		} else {
			def := &rev.Spec.SourceDefinition
			out.Source = &v1beta1.SourceDefinition{ObjectMeta: keptMeta(def.ObjectMeta, key.Namespace), Spec: *def.Spec.DeepCopy()}
		}
		return out, nil
	})
}

// PassDefinitions are those of kept that taken's steps and sources are pinned to, for a child that starts with taken.
func PassDefinitions(kept *v2alpha1.OperationDefinitions, taken ...v2alpha1.OperationTemplateSnapshot) (*v2alpha1.OperationDefinitions, error) {
	all, err := ReadDefinitions(kept)
	if err != nil {
		return nil, err
	}
	return keep(taken, func(_ string, key client.ObjectKey) (KeptDefinition, error) {
		def, ok := all[key]
		if !ok {
			return def, fmt.Errorf("the Operation above did not keep DefinitionRevision %s when it started", key)
		}
		return def, nil
	})
}

func keep(taken []v2alpha1.OperationTemplateSnapshot, read func(kind string, key client.ObjectKey) (KeptDefinition, error)) (*v2alpha1.OperationDefinitions, error) {
	var defs []KeptDefinition
	seen := map[client.ObjectKey]bool{}
	add := func(kind string, pins []v2alpha1.OperationStepDefinition) error {
		for _, pin := range pins {
			key := client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}
			if seen[key] {
				continue
			}
			seen[key] = true
			def, err := read(kind, key)
			if err != nil {
				return fmt.Errorf("%s type %s: %w", kind, pin.Type, err)
			}
			defs = append(defs, def)
		}
		return nil
	}
	for i := range taken {
		if err := add(stepKind, taken[i].StepDefinitions); err != nil {
			return nil, err
		}
		if err := add(sourceKind, taken[i].SourceDefinitions); err != nil {
			return nil, err
		}
	}
	if len(defs) == 0 {
		return nil, nil
	}
	out := &v2alpha1.OperationDefinitions{}
	out.SetType(compression.Zstd)
	if err := out.EncodeFrom(defs); err != nil {
		return nil, fmt.Errorf("keep the definitions: %w", err)
	}
	return out, nil
}

// ReadDefinitions is what KeepDefinitions put in an Operation's status.
func ReadDefinitions(kept *v2alpha1.OperationDefinitions) (KeptDefinitions, error) {
	out := KeptDefinitions{}
	if kept == nil {
		return out, nil
	}
	var defs []KeptDefinition
	if err := v1beta1.DecodeCompressedText(kept.CompressedText, &defs); err != nil {
		return nil, fmt.Errorf("read status.definitions: %w", err)
	}
	for _, def := range defs {
		out[client.ObjectKey{Namespace: def.Namespace, Name: def.Revision}] = def
	}
	return out, nil
}

// keptMeta is what a run needs of a definition's metadata.
func keptMeta(m metav1.ObjectMeta, ns string) metav1.ObjectMeta {
	out := metav1.ObjectMeta{Namespace: ns, Name: m.Name, Labels: m.Labels}
	for k, v := range m.Annotations {
		if k == corev1.LastAppliedConfigAnnotation {
			continue
		}
		if out.Annotations == nil {
			out.Annotations = map[string]string{}
		}
		out.Annotations[k] = v
	}
	return out
}
```

The engine's loader reads from an `ApplicationRevision`, so it is handed one made in memory with these step definitions in it:

```go
// pkg/oam/operation/repeat.go
// HoldStepDefinitions holds defs, for the steps of obj, as an ApplicationRevision does, which is where the step loader looks.
func HoldStepDefinitions(obj client.Object, defs map[string]*v1beta1.WorkflowStepDefinition) *v1beta1.ApplicationRevision {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: obj.GetNamespace(), Name: obj.GetName()}}
	rev.Spec.WorkflowStepDefinitions = defs
	return rev
}
```

A definition may be written a moment before KubeVela has recorded its DefinitionRevision. Resolving the type gives `ErrDefinitionNotRecorded` then, and the run is `Pending` and looks again, rather than `Failed`.

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/generator.go
// takeTemplates reads the template op invokes, those it may dispatch and the definitions they all name, as op's status
// keeps them. A child's are the ones its parent took.
func (r *Reconciler) takeTemplates(ctx context.Context, op *v2alpha1.Operation) (*v2alpha1.OperationTemplateSnapshot, []v2alpha1.OperationTemplateSnapshot, *v2alpha1.OperationDefinitions, error) {
	if !opoperation.IsChild(op) {
		tmpl, err := opoperation.TemplateOf(ctx, r.Client, op.Namespace, op)
		if err != nil {
			return nil, nil, nil, errors.Wrapf(err, "resolve operation template %q", op.Spec.Template)
		}
		if access.AccessMode == access.ModeEnforce {
			if why, err := opoperation.TakenAway(ctx, r.Client, tmpl); err != nil {
				return nil, nil, nil, err
			} else if why != "" {
				return nil, nil, nil, errors.New(why)
			}
		}
		taken, below, err := opoperation.Take(ctx, r.Client, tmpl)
		if err != nil {
			return nil, nil, nil, err
		}
		defs, err := opoperation.KeepDefinitions(ctx, r.Client, append([]v2alpha1.OperationTemplateSnapshot{*taken}, below...)...)
		return taken, below, defs, err
	}
	parent, err := r.parentOf(ctx, op)
	if err != nil {
		return nil, nil, nil, errors.Wrap(err, "read the Operation that dispatched it")
	}
	if parent == nil {
		return nil, nil, nil, errors.New("the Operation that dispatched it is gone")
	}
	taken := opoperation.TakenChild(parent.Status.Template, parent.Status.ChildTemplates, op.Spec.Template)
	if taken == nil {
		return nil, nil, nil, errors.Errorf("Operation %s did not take OperationTemplate %s when it started", parent.Name, op.Spec.Template)
	}
	below, err := opoperation.TakenBy(taken, parent.Status.ChildTemplates)
	if err != nil {
		return nil, nil, nil, err
	}
	defs, err := opoperation.PassDefinitions(parent.Status.Definitions, append([]v2alpha1.OperationTemplateSnapshot{*taken}, below...)...)
	return taken.DeepCopy(), below, defs, err
}
```

`TakenAway` is what is asked of a project's templates as a run starts: does the project still have what the template uses. It is in `localdefs.go`, above.

## Sources, and what is sensitive in them

A source is read as KubeVela, since what is read is cached for every other reader. Plain values are pinned in the engine's context for the run. Fields a SourceDefinition marks as sensitive go in a Secret, `workflow-<instance>-sources`, one for each cluster's workflow and owned by the Operation. What is in it is sealed with the ID of the run it was read for, so what an earlier run pinned is not used.

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/sources.go
// expressions are how the engine works out what op's steps in ws's cluster say in $( ). It answers context, steps and
// each itself, from pCtx; the template's sources are read here, with KubeVela's own access, as an Application's are: what
// is read is cached for every other reader, so never as the identity the steps run as.
func (r *Reconciler) expressions(ctx context.Context, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, pCtx process.Context) (*wfTypes.ExpressionOptions, error) {
	tmpl := op.Status.Template
	if len(tmpl.Spec.Sources) == 0 {
		return &wfTypes.ExpressionOptions{}, nil
	}
	kept, err := opoperation.ReadDefinitions(op.Status.Definitions)
	if err != nil {
		return nil, err
	}
	defs, err := sourceDefinitions(tmpl.SourceDefinitions, kept)
	if err != nil {
		return nil, err
	}
	props, types := map[string]map[string]interface{}{}, map[string]string{}
	templates, homes, sensitive := map[string]string{}, map[string]string{}, map[string][]string{}
	for _, s := range tmpl.Spec.Sources {
		values := map[string]interface{}{}
		if s.Properties != nil && len(s.Properties.Raw) > 0 {
			if err := json.Unmarshal(s.Properties.Raw, &values); err != nil {
				return nil, errors.Wrapf(err, "read the properties of source %s", s.Name)
			}
		}
		props[s.Name], types[s.Name] = values, s.Type
		if def := defs[s.Type]; def != nil && def.Spec.Schematic != nil && def.Spec.Schematic.CUE != nil {
			homes[s.Type] = def.Namespace
			templates[s.Type] = def.Spec.Schematic.CUE.Template
			sensitive[s.Type] = sources.ExtractSensitiveOutputPaths(def.Spec.Schematic.CUE.Template)
		}
	}
	cache := application.NewSourceCacheStore(ctx, r.Client, op.Namespace, defs)
	if at := ws.SourcesRefreshedAt; at != nil {
		cache = sources.ReadSince(cache, at.Time)
	}
	given := map[string]interface{}{
		velaprocess.ContextAppNamespace:            op.Namespace,
		velaprocess.ContextAppSources:              props,
		velaprocess.ContextAppSourceTypes:          types,
		velaprocess.ContextAppSourceTemplates:      templates,
		velaprocess.ContextAppSourceNamespaces:     homes,
		velaprocess.ContextAppSourceSensitivePaths: sensitive,
		velaprocess.ContextAppSourceCacheStore:     cache,
	}
	pins := application.NewSourcePins(r.Client, r.APIReader, op, v2alpha1.SchemeGroupVersion.WithKind(v2alpha1.OperationKind), instanceName(op, ws.Cluster))
	opts := sources.StepExpressions(opoperation.StepContext(&tmpl.Spec).Key(), func(string, string) process.Context {
		return newOverlay(pCtx, given)
	}, sourceRecorder(ws), pins)
	delete(opts.Resolvers, propexpr.ContextIdent)
	return &opts, nil
}

// sourceRecorder notes in ws which sources each step read, and what came of it, but never a value.
func sourceRecorder(ws *v2alpha1.OperationWorkflowStatus) func(step, stepType string, statuses map[string]sources.SourceResolutionStatus) {
	var mu sync.Mutex
	return func(step, _ string, statuses map[string]sources.SourceResolutionStatus) {
		mu.Lock()
		defer mu.Unlock()
		for name, st := range statuses {
			i := slices.IndexFunc(ws.Sources, func(s v2alpha1.OperationSourceStatus) bool { return s.Name == name })
			read := len(st.ConsumedFields) > 0 || st.Phase == sources.PhaseFailed
			if i < 0 {
				if !read {
					continue
				}
				ws.Sources = append(ws.Sources, v2alpha1.OperationSourceStatus{Name: name})
				i = len(ws.Sources) - 1
			}
			// One that has its value keeps it for the run, and what was said when it was read.
			if at := &ws.Sources[i]; at.ResolvedAt == nil {
				at.Phase, at.Message = st.Phase, st.Message
				if st.Phase == sources.PhaseResolved {
					now := metav1.Now()
					at.ResolvedAt = &now
				}
			}
			if at := &ws.Sources[i]; read && !slices.Contains(at.ReadBySteps, step) {
				at.ReadBySteps = append(at.ReadBySteps, step)
			}
		}
		slices.SortFunc(ws.Sources, func(a, b v2alpha1.OperationSourceStatus) int {
			if a.Name < b.Name {
				return -1
			}
			return 1
		})
	}
}
```

```go
// pkg/controller/core.oam.dev/v1beta1/application/source_pins.go
// NewSourcePins keeps the sensitive fields of the sources that the workflow called name has read, in a Secret that owner,
// of kind, controls.
func NewSourcePins(cli client.Client, reader client.Reader, owner client.Object, kind schema.GroupVersionKind, name string) sources.SensitivePins {
	return secretPins{client: cli, reader: reader, owner: owner, kind: kind, name: name}
}

// Load returns the fields pinned for run, or nothing when the Secret holds another run's or none.
func (s secretPins) Load(ctx context.Context, run string) (map[string]interface{}, error) {
	secret := &corev1.Secret{}
	if err := s.get(ctx, secret); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if !s.controls(secret) {
		return nil, nil
	}
	var pins sealedPins
	if err := json.Unmarshal(secret.Data[sensitivePinsKey], &pins); err != nil || pins.Run != run {
		return nil, nil //nolint:nilerr // an unreadable pin is resolved again
	}
	return pins.Fields, nil
}

// Save replaces the Secret's fields with run's.
func (s secretPins) Save(ctx context.Context, run string, fields map[string]interface{}) error {
	raw, err := json.Marshal(sealedPins{Run: run, Fields: fields})
	if err != nil {
		return err
	}
	secret := &corev1.Secret{}
	err = s.get(ctx, secret)
	if apierrors.IsNotFound(err) {
		secret = &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:            s.key().Name,
				Namespace:       s.key().Namespace,
				Labels:          s.labels,
				OwnerReferences: []metav1.OwnerReference{oam.RecordOwner(ctx, *metav1.NewControllerRef(s.owner, s.kind))},
			},
			Type: corev1.SecretTypeOpaque,
			Data: map[string][]byte{sensitivePinsKey: raw},
		}
		if err = s.client.Create(ctx, secret); !apierrors.IsAlreadyExists(err) {
			return err
		}
		// Created since it was read: update it as found.
		secret = &corev1.Secret{}
		err = s.get(ctx, secret)
	}
	if err != nil {
		return err
	}
	if !s.controls(secret) {
		return fmt.Errorf("secret %s/%s is not controlled by %s %s/%s", secret.Namespace, secret.Name, s.kind.Kind, s.owner.GetNamespace(), s.owner.GetName())
	}
	secret.Data = map[string][]byte{sensitivePinsKey: raw}
	return s.client.Update(ctx, secret)
}
```

`refreshInputs` sets `sourcesRefreshedAt`, and a cached value from before that is not used.

## What a step can read

The same context is used for a step's expressions and for its definition's template. [The table](README.md#cue-context) says what each field is. This is how it is filled in:

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/generator.go
// buildProcessContext is the context the steps of op read in ws's cluster: about the Operation itself, and about target when there is
// one. Under scope Application there is no one component to read output, outputs, status and the component's own fields
// from, so they are absent.
func buildProcessContext(ctx context.Context, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, target *resolvedTarget) (process.Context, error) {
	params := map[string]interface{}{}
	if r := op.Status.Resolved; r != nil && r.Parameters != nil {
		if err := json.Unmarshal(r.Parameters.Raw, &params); err != nil {
			return nil, errors.Wrap(err, "read status.resolved.parameters")
		}
	}
	// A placement can put the target in a namespace other than its Application's.
	namespace := ws.Namespace
	if namespace == "" {
		namespace = op.Namespace
	}
	data := velaprocess.ContextData{
		Ctx:             ctx,
		Namespace:       namespace,
		AppNamespace:    op.Namespace,
		Cluster:         ws.Cluster,
		CompName:        op.Name,
		OperationName:   op.Name,
		OperationScope:  string(opoperation.Scope(&op.Status.Template.Spec.Attach)),
		OperationParams: params,
		StartTime:       op.Status.StartTime.Format(time.RFC3339),
	}
	if op.Spec.Removal != nil && op.Spec.Removal.Application != nil {
		// Its steps read the same before the Application goes as after.
		data.AppName = op.Spec.Target.Name
	} else if target.inApplication() {
		target.describe(&data)
	}
	left := opoperation.IsLeaving(op)
	if left {
		data.AppName, data.AppRevisionName = op.Spec.Target.ApplicationName(), op.Spec.Removal.Component.Revision
	}
	pCtx := velaprocess.NewContext(data)
	if left {
		pCtx.PushData(velaprocess.ContextComponentName, opoperation.ComponentName(opoperation.LeftOf(op).Name()))
		pCtx.PushData(velaprocess.ContextComponentType, op.Spec.Removal.Component.Type)
	}
	if m := op.Spec.Migration; m != nil {
		pCtx.PushData(velaprocess.ContextMigration, map[string]interface{}{"from": m.From, "to": m.To, "part": m.Part})
	}
	if removed := op.Spec.Removal; removed != nil {
		pCtx.PushData(velaprocess.ContextRemoval, opoperation.RemovalContext(op.Spec.Target, removed))
		if removed.Cluster != nil {
			// Its steps read the same before the cluster goes as after.
			pCtx.PushData(velaprocess.ContextSpokeCluster, opoperation.SpokeClusterContext(op.Spec.Target.Name, removed.Namespace, &removed.Cluster.OperationCluster))
		}
	}
	if up := op.Spec.Upgrade; up != nil {
		pCtx.PushData(velaprocess.ContextUpgrade, opoperation.UpgradeContext(op.Spec.Target, up))
	}
	return pCtx, target.fill(ctx, pCtx, ws)
}

// fillCluster writes the target cluster, as it is now, into pCtx.
func (t *resolvedTarget) fillCluster(ctx context.Context, pCtx process.Context) error {
	sc, err := opoperation.TargetCluster(ctx, t.client, t.cluster.Namespace, t.cluster.Name)
	if err != nil {
		return err
	}
	of, err := fleet.Describe(ctx, t.client, sc)
	if err != nil {
		return err
	}
	pCtx.PushData(velaprocess.ContextSpokeCluster, opoperation.SpokeClusterContext(sc.Name, sc.Namespace, of))
	return nil
}

// describe writes what the Application says of the target into data.
func (t *resolvedTarget) describe(data *velaprocess.ContextData) {
	data.AppName = t.app.Name
	data.AppLabels = t.app.Labels
	data.AppAnnotations = t.app.Annotations
	data.AppRevisionName = t.handler.CurrentAppRevision().Name
	data.Components = t.appFile.Components
	if t.component != nil {
		data.ReplicaKey = t.component.ReplicaKey
	}
}
```

What a template may be written against is declared once, in `pkg/definition/propexpr/context.cue`, as surfaces made of groups. Three are for Operations, and the rest is added to them by scope, with the type of `context.removal`, `context.upgrade` and `context.migration` taken from the template's hook:

```go
package operation

import (
	"context"
	"encoding/json"
	"strings"

	celengine "github.com/kubevela/pkg/cel"

	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/definition/celexpr"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
)

// holdsExpression reports whether s is worked out as its step starts.
func holdsExpression(s string) bool { return strings.Contains(s, "$(") }

// ClusterGiven is the cluster d names, in an Operation given params. It is "" when d names none, and when that depends on
// more than params, so cannot be told before the step starts.
func (d Dispatch) ClusterGiven(params map[string]interface{}) string {
	return clusterGiven(d.Cluster, params)
}

func clusterGiven(name string, params map[string]interface{}) string {
	if !holdsExpression(name) {
		return name
	}
	raw, err := json.Marshal(name)
	if err != nil {
		return ""
	}
	plan, err := celexpr.Vela.PlanJSON(raw)
	if err != nil {
		return ""
	}
	for _, e := range celexpr.Roots {
		for _, r := range plan.Reads(e.Name) {
			if e.Name != propexpr.ContextIdent || len(r.Path) < 2 || r.Path[0] != velaprocess.ContextOperationParams {
				return ""
			}
		}
	}
	given := celengine.ResolverFunc(func(context.Context, []celengine.Read) (interface{}, error) {
		return map[string]interface{}{velaprocess.ContextOperationParams: params}, nil
	})
	out, err := plan.Eval(context.Background(), map[string]celengine.Resolver{propexpr.ContextIdent: given}, celengine.TreeOptions{})
	if err != nil {
		return ""
	}
	cluster, _ := out.(string)
	return cluster
}
```

```cue
// The context registry: every field KubeVela's render context can carry, its
// type, and which call sites offer it.
//
// This file is the source of truth. Go reads it - it does not restate it. A
// surface's readable set is a CUE type here, so the types an expression is
// checked against at admission and the values it is evaluated against at render
// come from one declaration and cannot drift apart.
//
// Adding a field: put it in the group that describes when it exists, and it
// appears on every surface embedding that group. A field that is present in the
// render context but readable nowhere goes in `excluded` with a reason - the
// drift tests require every field to be in one place or the other, so a new one
// upstream forces a decision rather than being silently unavailable.

// #AppIdentity is what every call site knows: which Application, where, and at
// which revision.
#AppIdentity: {
	// +usage=The Application's name
	appName: string
	// +usage=The namespace being rendered for: the Application's, or the one a topology policy places the component in
	namespace: string
	// +usage=The Application's own namespace, wherever the component is placed
	appNamespace: string
	// +usage=Name of the current ApplicationRevision; empty before the first exists
	appRevision: string
	// +usage=Revision ordinal; 0 before the first revision exists
	appRevisionNum: int
	// +usage=Labels on the Application, read by key
	appLabels: [string]: string
	// +usage=Annotations on the Application, read by key
	appAnnotations: [string]: string
}

// #ClusterIdentity is the cluster a render is dispatched to.
//
// Kept separate from #DeliveryIdentity because the two are supplied by different
// mechanisms and a surface can have one without the other - a component gets its
// cluster per placement, while a policy is rendered once for the hub. Every
// surface that embeds this must genuinely assign it: it was briefly absent on
// the policy path, where it rendered "" while the component beside it in the
// same reconcile read "local". TestRenderedPolicySurfaceMatchesTheRender exists
// because of that, and an always-empty field fails it.
#ClusterIdentity: {
	// +usage=The cluster being rendered for
	cluster: string
}

// #DeliveryIdentity is what any render built from the appfile knows about how the
// Application is being delivered. Available even where no cluster is targeted.
#DeliveryIdentity: {
	// +usage=Version of the target cluster. A struct, so never a cache-key segment
	clusterVersion: {
		major:      string
		minor:      int
		gitVersion: string
		platform:   string
	}
	// +usage=The publish version, when set
	publishVersion: string
	// +usage=The workflow being executed, when set
	workflowName: string
}

// #TenancyIdentity is whose render it is. Always set, and empty outside a project. A policy whose properties are
// substituted while the appfile is built does not have it: whose the Application is has not been read by then.
#TenancyIdentity: {
	// +usage=The Tenant the Application's project belongs to
	tenant: {
		name: string
		// The Tenants above it, outermost first, and itself
		path: [...string]
		attributes: [string]: string
	}
	// +usage=The project the Application is in
	project: {
		name: string
		attributes: [string]: string
		environments: [string]: {
			namespace: string
			clusters: [...string]
		}
	}
}

// #ComponentIdentity is what a component or trait render knows about the
// component being rendered.
//
// componentName duplicates context.name in a component's own template, which is
// the point: `name` means the component there, the step in a workflow step, and
// the binding inside a source. A definition that wants the component asks for the
// component.
#ComponentIdentity: {
	// +usage=The component being rendered
	componentName: string
	// +usage=The component's definition type
	componentType: string
	// +usage=Name of the component revision
	revision: string
	// +usage=Replica key, set by the replication policy
	replicaKey: string
}

// #TraitIdentity is the trait being rendered. There is no traitName: a trait has
// no instance name in the API - spec.components[].traits[] carries only a type -
// and inventing one would repeat the context.name ambiguity this scheme removes.
#TraitIdentity: {
	// +usage=The trait's definition type
	traitType: string
}

// #StepIdentity is the workflow step being rendered.
#StepIdentity: {
	// +usage=The step being rendered
	stepName: string
	// +usage=The step's definition type
	stepType: string
}

// #StepRun is what the workflow engine sets as it runs a step, on top of the
// Application's context. There is no stepType: only the properties path pushes it.
#StepRun: {
	// +usage=The step being run
	stepName: string
	// +usage=The step's ID in the workflow status
	stepSessionID: string
}

// #PolicyIdentity is the policy instance being rendered.
#PolicyIdentity: {
	// +usage=The policy's name, from its spec.policies[] entry
	policyName: string
	// +usage=The policy's type
	policyType: string
}

// #PolicyRevisionIdentity is version metadata, available only where a policy
// renders through renderPolicyCUETemplate.
#PolicyRevisionIdentity: {
	policyRevisionName: string
	policyRevisionHash: string
	policyRevision:     int
}

// #PublishedContext is what an Application-scoped policy published via output.ctx,
// wrapped under `custom` by NewContext and carried into every render that follows.
//
// Two things make it unlike every other field. It is absent unless some policy
// set it, and its shape is whatever that policy chose - so it cannot be typed
// beyond `_`. Both are already handled rules rather than special cases: a read
// into an open region must assert its type (`& string`), and a read that may be
// absent must carry a default (`*... | fallback`). Using it needs both.
#PublishedContext: {
	// +usage=Data published by an Application-scoped policy's output.ctx. Absent
	// unless a policy set it, and unshaped - a read needs a type assertion and a default
	custom: _
}

// #OperationIdentity is what every step of an Operation knows about it.
#OperationIdentity: {
	// +usage=The Operation's name
	operationName: string
	// +usage=What the Operation acts on: Component, Application or None
	operationScope: string
	// +usage=The Operation's parameters, with their defaults filled in. Typed at admission by the template's own schema
	operationParams: {...}
	// +usage=When the Operation started, in RFC 3339
	startTime: string
	// +usage=The namespace the Operation is in
	namespace: string
}

// #OperationTarget is the component an Operation acts on, as it is in the step's cluster. It is read again before a step
// that follows another.
#OperationTarget: {
	// +usage=The component acted on
	componentName: string
	// +usage=The component's definition type
	componentType: string
	// +usage=The component's properties
	componentParams: {...}
	// +usage=The component's health in this cluster
	status: {
		healthy: bool
		message: string
		details: {...}
	}
	// +usage=The component's main object as it is now
	output: _
	// +usage=The component's other objects as they are now, by the name its template or trait gives them
	outputs: [string]: _
	// +usage=Replica key, set by the replication policy
	replicaKey: string
}

// labels name each surface in error messages, so a message says "application-
// scoped policy" rather than the key used to look it up.
//
// Both forms are declared because both are needed and neither is derivable:
// "policy" pluralises to "policies", and a message reads either "unavailable in
// workflow steps" or "not readable in workflow step properties" depending on
// what it is saying.
labels: {
	component:               "component"
	trait:                   "trait"
	workflowstep:            "workflow step"
	"workflowstep-template": "workflow step template"
	"policy-default":        "built-in policy"
	"policy-rendered":       "policy"
	"policy-app":            "application-scoped policy"
	operationComponent:      "step of an Operation on a component"
	operationApplication:    "step of an Operation on an Application"
	operationCluster:        "step of an Operation with no target"
	trigger:                 "trigger"
}

plurals: {
	component:               "components"
	trait:                   "traits"
	workflowstep:            "workflow steps"
	"workflowstep-template": "workflow step templates"
	"policy-default":        "built-in policies"
	"policy-rendered":       "policies"
	"policy-app":            "application-scoped policies"
	operationComponent:      "steps of an Operation on a component"
	operationApplication:    "steps of an Operation on an Application"
	operationCluster:        "steps of an Operation with no target"
	trigger:                 "triggers"
}

// surfaces are the call sites. Each is the readable context at that point.
//
// `name` is declared per surface rather than in a group because it genuinely
// means something different at each: the component, the Application, the binding.
// That ambiguity is why the policy surfaces omit it and offer policyName instead.
surfaces: {
	// A ComponentDefinition or TraitDefinition template, and the property
	// expressions substituted immediately before it runs.
	component: {
		#AppIdentity
		#TenancyIdentity
		#DeliveryIdentity
		#ClusterIdentity
		#ComponentIdentity
		#PublishedContext

		// +usage=The component being rendered
		name: string
	}
	// A trait renders against its component's context and adds its own type.
	trait: {
		surfaces.component
		#TraitIdentity
	}

	// A workflow step's properties, substituted before the engine sees them.
	workflowstep: {
		#AppIdentity
		#TenancyIdentity
		#DeliveryIdentity
		#ClusterIdentity
		#PublishedContext
		#StepIdentity

		// +usage=The step being rendered
		name: string
	}

	// A PolicyDefinition with a CUE template, rendered through the same engine a
	// component uses (generatePolicyUnstructuredFromCUEModule). Its context is
	// component-shaped because it is built the same way - but no component
	// identity is pushed, and context.name is the policy. Its cluster is the hub:
	// the render happens once and Dispatch sends the result there.
	"policy-rendered": {
		#AppIdentity
		#TenancyIdentity
		#DeliveryIdentity
		#ClusterIdentity
		#PublishedContext
		#PolicyIdentity

		// +usage=The policy being rendered
		name: string
	}

	// A built-in policy - topology, override and the rest - whose expressions are
	// substituted while the appfile is built, before any render. Narrower than the scoped path because it draws on the
	// Appfile alone - there is no cluster yet, and no policy revision metadata.
	"policy-default": {
		#AppIdentity
		#PolicyIdentity
	}

	// An Application-scoped policy, rendered by renderPolicyCUETemplate. It gets
	// revision metadata and clusterVersion, but no cluster: that render targets
	// no cluster at all.
	"policy-app": {
		#AppIdentity
		#PolicyIdentity
		#PolicyRevisionIdentity

		// A later scoped policy sees what an earlier one published:
		// storeAdditionalContextInCtx merges rather than replaces.
		#PublishedContext
		clusterVersion: {
			major:      string
			minor:      int
			gitVersion: string
			platform:   string
		}
	}

	// A step of an OperationTemplate whose attach.scope is None: its properties, if and forEach.items, substituted as the
	// step starts, in each cluster.
	operationCluster: {
		#OperationIdentity
		#TenancyIdentity
		#ClusterIdentity
	}
	// The same, where attach.scope is Application.
	operationApplication: {
		#OperationIdentity
		#AppIdentity
		#TenancyIdentity
		#ClusterIdentity
	}
	// The same, where attach.scope is Component.
	operationComponent: {
		surfaces.operationApplication
		#OperationTarget
	}

	// A trigger's source properties, resolved each reconcile once the appfile is
	// built, before the trigger is handed to the engine. Its cluster is the hub,
	// where a trigger watches and polls, and there is no delivery to read.
	trigger: {
		#AppIdentity
		#ClusterIdentity
	}
}

// templates are what a definition's template reads, where that is not any
// surface's context: not places a property expression is substituted, so
// they are neither offered for an expression nor valid for a source read.
templates: {
	// A WorkflowStepDefinition template, as the workflow engine runs it: the
	// Application's context (appfile.WorkflowContextData) with the running step
	// added. Unlike surfaces.workflowstep, a step's properties, context.name is the
	// Application, which is how that context is built, and there is no cluster:
	// a step is not placed the way a component is.
	"workflowstep-template": {
		#AppIdentity
		#TenancyIdentity
		#DeliveryIdentity
		#PublishedContext
		#StepRun

		// +usage=The Application; read stepName for the step
		name: string
		// +usage=The pass of a forEach running the step: the item and its index. Set only inside a forEach
		each?: {
			item:  _
			index: int
			// The item's forEach.key, or its index when the loop has none.
			key: *"\(index)" | string
		}
	}
}

// excluded are fields the render context carries that *no* surface offers, each
// with the reason. Being explicit is what makes the drift tests useful.
//
// A field available on some surfaces but not others does not belong here: the
// reason is derivable, and reporting "available on: component, trait" beats prose
// that has to be kept true by hand.
excluded: {
	// +reason=internal plumbing for source resolution, not user-facing context
	appSources: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceTypes: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceTemplates: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceSensitivePaths: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceNamespaces: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceCacheStore: _
	// +reason=internal plumbing for source resolution, not user-facing context
	sourceResolutionStatuses: _
	// +reason=an app-wide list; readable in principle but not yet typed here
	components: _
	// +reason=an app-wide list; readable in principle but not yet typed here
	appComponents: _
	// +reason=an app-wide list; readable in principle but not yet typed here
	appPolicies: _
	// +reason=an app-wide object; readable in principle but not yet typed here
	appWorkflow: _
	// +reason=produced by the render, so it does not exist when properties are substituted
	outputSecretName: _
	// +reason=the properties being substituted; reading them from within is circular
	parameter: _
	// +reason=empty but in a Tenant's plane set up on a destination, whose own expressions are resolved first
	destination: _
	// +reason=the workflow engine's trace span for one reconcile, for its own tracing
	spanID: _
}
```

A step definition's own template isn't checked against a surface: it reads `context` as it runs. `context.startTime` is `status.startTime`, when the run was first taken up. That is before a delay or an approval is waited for, and a restart leaves it as it is.

## What the run says of itself

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/operation_controller.go
// whyFailed is what the workflow ws says of its failure, or else its first step that failed.
func whyFailed(ws *v2alpha1.OperationWorkflowStatus) string {
	if ws.Message != "" {
		return ws.Message
	}
	for i := range ws.Steps {
		if ws.Steps[i].Phase != workflowv1alpha1.WorkflowStepPhaseFailed {
			continue
		}
		at := ws.Steps[i].StepStatus
		for _, sub := range ws.Steps[i].SubStepsStatus {
			if sub.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
				at = sub
				break
			}
		}
		if at.Message == "" {
			return fmt.Sprintf("step %s failed", at.Name)
		}
		return fmt.Sprintf("step %s failed: %s", at.Name, at.Message)
	}
	return ""
}

// conclude gives op the phase its workflows come to, and says who must approve what waits at gate.
func conclude(op *v2alpha1.Operation, gate *approvalGate) {
	var succeeded, failed, stopped []string
	var why string
	running := false
	for i := range op.Status.Workflows {
		switch ws := &op.Status.Workflows[i]; ws.Phase { //nolint:exhaustive // the rest are ways of running
		case workflowv1alpha1.WorkflowStateSucceeded:
			succeeded = append(succeeded, ws.Cluster)
		case workflowv1alpha1.WorkflowStateFailed:
			failed, why = append(failed, ws.Cluster), whyFailed(ws)
		case workflowv1alpha1.WorkflowStateTerminated:
			stopped, why = append(stopped, ws.Cluster), ws.Message
		case workflowv1alpha1.WorkflowStateSuspending:
		default:
			running = running || !queued(op, i)
		}
	}
	all, now := len(op.Status.Workflows), metav1.Now()
	switch {
	case len(succeeded) == all:
		op.Status.Phase, op.Status.CompletionTime = v2alpha1.OperationPhaseSucceeded, &now
	case len(succeeded)+len(failed)+len(stopped) == all:
		op.Status.Phase, op.Status.CompletionTime = v2alpha1.OperationPhaseFailed, &now
		if all == 1 {
			op.Status.Message = why
			return
		}
		var parts []string
		for _, p := range []struct {
			what string
			in   []string
		}{{"failed in ", failed}, {"stopped in ", stopped}, {"succeeded in ", succeeded}} {
			if len(p.in) > 0 {
				parts = append(parts, p.what+strings.Join(p.in, ", "))
			}
		}
		op.Status.Message = strings.Join(parts, "; ")
	case running:
		op.Status.Phase = v2alpha1.OperationPhaseRunning
	default:
		op.Status.Phase = v2alpha1.OperationPhaseSuspended
	}
	gate.record(op)
}

// stopRest ends the clusters op has not run in, since it failed in cluster.
func stopRest(op *v2alpha1.Operation, cluster string) {
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; !opoperation.WorkflowOver(ws) {
			workflowoperation.End(op, ws, workflowv1alpha1.WorkflowStateTerminated, wfTypes.StatusReasonTerminate, "not run, since it failed in "+cluster)
		}
	}
}

// queued reports whether the i-th workflow of op has not started because one before it is not over.
func queued(op *v2alpha1.Operation, i int) bool {
	return op.Status.Workflows[i].Phase == "" && op.Status.Template.Spec.OnClusterFailure == v2alpha1.OperationClusterFailureFailFast &&
		slices.ContainsFunc(op.Status.Workflows[:i], func(ws v2alpha1.OperationWorkflowStatus) bool { return !opoperation.WorkflowOver(&ws) })
}
```

| The run | `status.message` |
|---|---|
| failed, on one cluster | what the cluster's workflow says, or else its first failed step: *step dump failed: AccessDenied* |
| failed, on several | *failed in eu; stopped in us; succeeded in ap*. Why is on each cluster's own `message` |
| waiting for a person | *waiting for 1 approval before Promote Replica* |
| running, or succeeded | nothing |

`Ready` and `Admitted` follow from the phase, and are set as the status is written. `Admitted` says that the webhook had looked and the template was found, so it is the controller that sets it:

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/lease.go
// summarise sets the conditions that follow from the rest of op's status, and drops what it no longer waits for.
func summarise(op *v2alpha1.Operation) {
	if op.Status.Phase != v2alpha1.OperationPhasePending {
		op.Status.WaitsFor = nil
	}
	switch {
	case op.Status.Template != nil:
		setCondition(op, v2alpha1.OperationConditionAdmitted, true, "Checked", "")
	case op.Status.Phase == v2alpha1.OperationPhaseFailed:
		setCondition(op, v2alpha1.OperationConditionAdmitted, false, "Refused", op.Status.Message)
	}
	phase := op.Status.Phase
	if phase == "" {
		phase = v2alpha1.OperationPhasePending
	}
	setCondition(op, v2alpha1.OperationConditionReady, phase == v2alpha1.OperationPhaseSucceeded, string(phase), op.Status.Message)
}

// letGo releases the target of op, which is over, and says so.
func (r *Reconciler) letGo(ctx context.Context, op *v2alpha1.Operation) error {
	held := meta.FindStatusCondition(op.Status.Conditions, v2alpha1.OperationConditionLeaseHeld)
	if held == nil || (held.Status == metav1.ConditionFalse && held.Reason == leaseReleased) {
		return nil
	}
	if err := r.release(ctx, op); err != nil {
		return fmt.Errorf("release the target: %w", err)
	}
	read := op.DeepCopy()
	setCondition(op, v2alpha1.OperationConditionLeaseHeld, false, leaseReleased, "")
	return r.record(ctx, read, op)
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/ttl.go
// sweepTTL deletes op once its TTL (spec.retention.ttlSecondsAfterFinished if
// set, else r.DefaultOperationTTL) has elapsed since CompletionTime. A Failed
// or Cancelled Operation is kept unless spec.retention.onFailure is Delete. Called both
// right after an Operation reaches a terminal phase and on every subsequent
// Reconcile of an already-terminal Operation (the RequeueAfter below is
// what causes that second call).
//
// A restart resets CompletionTime to nil before this ever runs again (see
// pkg/workflow/operation's restartFrom), so a restarted Operation is
// naturally exempt until it goes terminal again.
func (r *Reconciler) sweepTTL(ctx context.Context, op *v2alpha1.Operation) (ctrl.Result, error) {
	if op.Status.CompletionTime == nil {
		return ctrl.Result{}, nil
	}
	ttl := r.DefaultOperationTTL
	onFailure := v2alpha1.OperationFailureRetain
	if ret := op.Spec.Retention; ret != nil {
		if ret.TTLSecondsAfterFinished != nil {
			ttl = time.Duration(*ret.TTLSecondsAfterFinished) * time.Second
		}
		if ret.OnFailure != "" {
			onFailure = ret.OnFailure
		}
	}
	if op.Status.Phase != v2alpha1.OperationPhaseSucceeded && onFailure == v2alpha1.OperationFailureRetain {
		return ctrl.Result{}, nil
	}
	if ttl <= 0 {
		return ctrl.Result{}, nil
	}
	remaining := ttl - time.Since(op.Status.CompletionTime.Time)
	if remaining <= 0 {
		if wanted, err := r.awaited(ctx, op); err != nil || wanted {
			return ctrl.Result{RequeueAfter: childRequeue}, err
		}
		// A resource-version precondition guards against a race with a
		// restart landing between this func's caller reading op (via the
		// APIReader, bypassing the cache) and this delete: without it, the
		// delete would remove op by name regardless of what it has since
		// become, including a freshly-restarted, no-longer-terminal
		// Operation. A conflict here just means exactly that happened --
		// the restart wins, and this stale sweep is a no-op instead of an
		// error.
		err := r.Delete(ctx, op, client.Preconditions{ResourceVersion: &op.ResourceVersion})
		if kerrors.IsConflict(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	return ctrl.Result{RequeueAfter: remaining}, nil
}
```

`triggeredBy` on a step's attempt is in the API and nothing writes it: who asked is in `status.attempts[]`.

## Which clusters, and which namespace

Where a target is comes from what KubeVela applied, not from what its topology says it should: the Application's ResourceTrackers have the cluster and namespace of each of a component's objects. A trait's objects don't count, since a trait may put them elsewhere, and `status.services` settles it where a component's are in more than one namespace. A component in two namespaces of one cluster is refused by `Namespace`.

```go
// pkg/oam/operation/clusters.go
// Placement is where a target is in one cluster.
type Placement struct {
	Cluster string
	// Recorded is the cluster as the Application's trackers write it, which may leave the hub blank.
	Recorded string
	// Namespaces the target Component is in there. Empty for an Application.
	Namespaces []string
}

// Namespace is the one namespace the target Component is in.
func (p Placement) Namespace() (string, error) {
	switch len(p.Namespaces) {
	case 0:
		return "", nil
	case 1:
		return p.Namespaces[0], nil
	}
	return "", fmt.Errorf("it is in more than one namespace of cluster %s (%s), and an Operation runs against one", p.Cluster, strings.Join(p.Namespaces, ", "))
}

// Placements are the clusters target is dispatched to, by name. They are read from what app's trackers record, since
// status.services is empty while app is being updated.
func Placements(ctx context.Context, cli client.Client, app *v1beta1.Application, target *v2alpha1.OperationTarget) ([]Placement, error) {
	trackers, err := appkeeper.NewAppResourceTracker(app).LoadTrackers(ctx, cli)
	if err != nil {
		return nil, fmt.Errorf("find where application %s is dispatched: %w", app.Name, err)
	}
	component := ""
	if target.Kind == v2alpha1.OperationTargetComponent {
		component = target.Name
	}
	found := map[string]*Placement{}
	at := func(recorded, namespace string) {
		cluster := clusterName(recorded)
		p := found[cluster]
		if p == nil {
			p = &Placement{Cluster: cluster}
			found[cluster] = p
		}
		p.Recorded = recorded
		if component != "" && namespace != "" && !slices.Contains(p.Namespaces, namespace) {
			p.Namespaces = append(p.Namespaces, namespace)
		}
	}
	for _, rt := range append(slices.Clone(trackers.History), trackers.Root, trackers.Current) {
		if rt == nil {
			continue
		}
		for _, mr := range rt.Spec.ManagedResources {
			// A trait's resource may be kept on the hub, away from its component.
			if mr.Deleted || mr.Component == "" || (component != "" && mr.Component != component) ||
				(mr.Trait != "" && mr.Trait != definition.AuxiliaryWorkload) {
				continue
			}
			at(mr.Cluster, mr.Namespace)
		}
		// A composition has no resource of its own, only an entry whose path is the component's name.
		for _, e := range rt.Spec.Compositions {
			if e.Orphan || e.Retired != "" || (component != "" && e.Path != component) {
				continue
			}
			at(e.Cluster, e.Namespace)
		}
	}
	out := make([]Placement, 0, len(found))
	for _, p := range found {
		// The status knows the namespace a component is placed in from those its objects choose for themselves.
		var placed []string
		for _, s := range app.Status.Services {
			if component != "" && s.Name == component && clusterName(s.Cluster) == p.Cluster && s.Namespace != "" && !slices.Contains(placed, s.Namespace) {
				placed = append(placed, s.Namespace)
			}
		}
		switch {
		case len(placed) > 0:
			p.Namespaces = placed
		case slices.Contains(p.Namespaces, app.Namespace):
			p.Namespaces = []string{app.Namespace}
		}
		slices.Sort(p.Namespaces)
		out = append(out, *p)
	}
	slices.SortFunc(out, func(a, b Placement) int { return strings.Compare(a.Cluster, b.Cluster) })
	return out, nil
}

// ClusterNames are the clusters of placements.
func ClusterNames(placements []Placement) []string {
	out := make([]string, len(placements))
	for i, p := range placements {
		out[i] = p.Cluster
	}
	return out
}

// SelectClusters splits clusters into those selector allows and those it does not. One the hub does not know is not
// allowed by a selector, and is an error (multicluster.ErrClusterNotExists) without one.
func SelectClusters(ctx context.Context, cli client.Client, selector *metav1.LabelSelector, clusters []string) (allowed, excluded []string, err error) {
	s := labels.Everything()
	if selector != nil {
		if s, err = metav1.LabelSelectorAsSelector(selector); err != nil {
			return nil, nil, fmt.Errorf("invalid operation template clusterSelector: %w", err)
		}
	}
	for _, c := range clusters {
		vc, err := multicluster.GetVirtualCluster(ctx, cli, c)
		if errors.Is(err, multicluster.ErrClusterNotExists) && selector != nil {
			excluded = append(excluded, c)
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("cluster %s: %w", c, err)
		}
		if s.Matches(labels.Set(vc.Labels)) {
			allowed = append(allowed, c)
		} else {
			excluded = append(excluded, c)
		}
	}
	return allowed, excluded, nil
}

// DefaultClusters are where op, of a template with spec, runs when it names no clusters: wherever its target is that the
// template's clusterSelector allows, the target where that is a cluster, or the hub when it has no target or the template runs once. app is the target's Application, or nil.
func DefaultClusters(ctx context.Context, cli client.Client, app *v1beta1.Application, target *v2alpha1.OperationTarget, spec *v2alpha1.OperationTemplateSpec) (allowed, excluded []string, err error) {
	clusters := []string{multicluster.ClusterLocalName}
	if target != nil && target.Kind == v2alpha1.OperationTargetCluster {
		clusters = []string{target.Name}
	} else if target != nil && !spec.Attach.Once() {
		placements, err := Placements(ctx, cli, app, target)
		if err != nil {
			return nil, nil, err
		}
		clusters = ClusterNames(placements)
	}
	if spec.Attach.ClusterSelector == nil {
		return clusters, nil, nil
	}
	return SelectClusters(ctx, cli, spec.Attach.ClusterSelector, clusters)
}
```

What a component's templates see of it is how it was deployed there, with the overrides for that cluster applied:

```go
// pkg/workflow/providers/multicluster/deployed.go
// DeployedComponent is comp of af as the override policies of the last deploy step to put it in namespace of cluster have
// it. ran is how the Application's workflow stands: a step it skipped deployed nothing. A comp that no deploy step puts in
// that namespace may choose one of its own, so the last to put it in the cluster counts, and comp is as it is without one.
func DeployedComponent(ctx context.Context, cli client.Client, af *appfile.Appfile, ran *common.WorkflowStatus, comp common.ApplicationComponent, cluster, namespace string) (common.ApplicationComponent, error) {
	var steps [][]v1beta1.AppPolicy
	overridden := false
	for _, s := range deploySteps(af.WorkflowSteps, ran) {
		spec := &step.DeployWorkflowStepSpec{}
		if s.Properties != nil {
			if err := utils.StrictUnmarshal(s.Properties.Raw, spec); err != nil {
				return comp, errors.Wrapf(err, "read the policies of workflow step %s", s.Name)
			}
		}
		policies, err := selectPolicies(af.Policies, spec.Policies)
		if err != nil {
			return comp, errors.Wrapf(err, "workflow step %s", s.Name)
		}
		overridden = overridden || slices.ContainsFunc(policies, func(p v1beta1.AppPolicy) bool { return p.Type == v1alpha1.OverridePolicyType })
		steps = append(steps, policies)
	}
	if !overridden {
		return comp, nil
	}

	var there, inCluster *common.ApplicationComponent
	for _, policies := range steps {
		placements, err := pkgpolicy.GetPlacementsFromTopologyPolicies(ctx, cli, af.Namespace, policies, resourcekeeper.AllowCrossNamespaceResource)
		if err != nil {
			return comp, err
		}
		namespaces := pkgpolicy.PlacementNamespaces(placements, af.Namespace)[cluster]
		if len(namespaces) == 0 {
			continue
		}
		patched, err := overrideConfiguration(policies, []common.ApplicationComponent{comp})
		if err != nil {
			return comp, err
		}
		i := slices.IndexFunc(patched, func(c common.ApplicationComponent) bool { return c.Name == comp.Name })
		if i < 0 {
			continue
		}
		inCluster = &patched[i]
		if slices.Contains(namespaces, namespace) {
			there = inCluster
		}
	}
	switch {
	case there != nil:
		return *there, nil
	case inCluster != nil:
		return *inCluster, nil
	}
	return comp, nil
}

// deploySteps are the deploy steps among steps, those of a step group included, that ran did not skip.
func deploySteps(steps []wfTypesv1alpha1.WorkflowStep, ran *common.WorkflowStatus) []wfTypesv1alpha1.WorkflowStepBase {
	skipped := map[string]bool{}
	if ran != nil {
		for _, s := range ran.Steps {
			skipped[s.Name] = s.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped
			for _, sub := range s.SubStepsStatus {
				skipped[sub.Name] = sub.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped
			}
		}
	}
	var out []wfTypesv1alpha1.WorkflowStepBase
	for _, s := range steps {
		if skipped[s.Name] {
			continue
		}
		for _, b := range append([]wfTypesv1alpha1.WorkflowStepBase{s.WorkflowStepBase}, s.SubSteps...) {
			if b.Type == step.DeployWorkflowStep && !skipped[b.Name] {
				out = append(out, b)
			}
		}
	}
	return out
}
```

## Clusters that are down

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/operation_controller.go
// disconnected are the clusters of op known to be down, each of which would hold up the others for as long as a request to
// it takes to time out. An Operation on one cluster alone holds nothing up, and may be what repairs it, so it has none.
func (r *Reconciler) disconnected(logCtx monitorContext.Context, op *v2alpha1.Operation) map[string]bool {
	if len(op.Spec.Clusters) < 2 || !utilfeature.DefaultFeatureGate.Enabled(features.EnableClusterInfrastructure) {
		return nil
	}
	clusters, err := planeneeds.Load(logCtx.GetContext(), r.Client)
	if err != nil {
		logCtx.Error(err, "look for disconnected clusters")
		return nil
	}
	down := map[string]bool{}
	for name, sc := range clusters {
		down[name] = sc.Status.Connection == v1beta1.ConnectionStateDisconnected
	}
	return down
}

// goneFrom says why op's target is no longer in cluster, or "".
func (r *Reconciler) goneFrom(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget, cluster string) (string, error) {
	if !target.inApplication() || target.in(cluster) != nil || op.Status.Template.Spec.Attach.Once() {
		return "", nil
	}
	// The cache may not have caught up with what the webhook saw.
	live, err := opoperation.PlacementsOf(ctx, velacache.PastCache(r.Client, r.APIReader), target.app, op)
	if err != nil {
		return "", err
	}
	target.placements = live
	if target.in(cluster) != nil {
		return "", nil
	}
	return fmt.Sprintf("%s %s is not in cluster %s any more", strings.ToLower(string(op.Spec.Target.Kind)), op.Spec.Target.Name, cluster), nil
}
```

It goes by `status.connection` on the `SpokeCluster`, as the Cluster KEP's controller last saw it. A cluster with no `SpokeCluster`, or whose state isn't known, counts as connected, and so does every one with that KEP's gate off. The workflow there ends `failed` with the reason `ClusterDisconnected`.

## When something goes wrong

| What | Then |
|---|---|
| an error that may pass (`Passing`), before or between steps | it is handed back, and controller-runtime tries again with its own backoff, without giving up. The status isn't touched |
| any other, before the first step | the run is `Failed`, with that as its message |
| something isn't there yet: a DefinitionRevision, another run's Lease | the run is `Pending`, says what for, and looks again in 5 seconds |
| the status can't be written after a step has run | it is tried again for as long as 20 seconds, six times from 200ms and doubling, on a context that a shutdown doesn't cancel. An unsafe step that ran and isn't on record is the one thing that must not be lost |

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/operation_controller.go
// fail marks the Operation Failed before any workflow step ran (template or
// target resolution failure) and persists the status.
func (r *Reconciler) fail(ctx context.Context, read, op *v2alpha1.Operation, cause error) (ctrl.Result, error) {
	if lg, ok := ctx.(monitorContext.Context); ok {
		lg.Error(cause, "operation failed before workflow execution")
	}
	op.Status.Phase = v2alpha1.OperationPhaseFailed
	op.Status.Message = cause.Error()
	if op.Status.StartTime.IsZero() {
		op.Status.StartTime = metav1.Now()
	}
	now := metav1.Now()
	op.Status.CompletionTime = &now
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; !opoperation.WorkflowOver(ws) {
			ws.Phase, ws.Message = workflowv1alpha1.WorkflowStateFailed, cause.Error()
		}
	}
	return r.finish(ctx, read, op)
}

// failOrRetry fails op for a cause that trying again will not mend, and hands the rest back to be retried.
func (r *Reconciler) failOrRetry(ctx context.Context, read, op *v2alpha1.Operation, cause error) (ctrl.Result, error) {
	if opoperation.Passing(cause) {
		return ctrl.Result{}, cause
	}
	return r.fail(ctx, read, op, cause)
}

// wait leaves op Pending on why, to be looked at again shortly.
func (r *Reconciler) wait(ctx context.Context, read, op *v2alpha1.Operation, why error) (ctrl.Result, error) {
	if op.Status.Phase != v2alpha1.OperationPhasePending || op.Status.Message != why.Error() {
		op.Status.Phase, op.Status.Message = v2alpha1.OperationPhasePending, why.Error()
		if err := r.record(ctx, read, op); err != nil {
			return ctrl.Result{}, err
		}
	}
	return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
}

// finish writes op's already-set terminal status, sees its children end, and only then releases its target. The result is
// sweepTTL's, so op is looked at again when its TTL is up.
func (r *Reconciler) finish(ctx context.Context, read, op *v2alpha1.Operation) (ctrl.Result, error) {
	endAttempts(op)
	op.Status.StartsAt = nil
	busy, childErr := r.endChildren(ctx, op)
	if !equality.Semantic.DeepEqual(read.Status, op.Status) {
		if err := r.record(ctx, read, op); err != nil {
			return ctrl.Result{}, err
		}
	}
	if childErr != nil || busy {
		return ctrl.Result{RequeueAfter: childRequeue}, childErr
	}
	if err := r.letGo(ctx, op); err != nil {
		return ctrl.Result{}, err
	}
	return r.sweepTTL(ctx, op)
}
```

```go
// pkg/oam/operation/passing.go
// Passing reports whether err is about reaching what KubeVela reads rather than about what was asked of it.
func Passing(err error) bool {
	var several utilerrors.Aggregate
	if errors.As(err, &several) {
		return slices.ContainsFunc(several.Errors(), Passing)
	}
	var network net.Error
	var answered kerrors.APIStatus
	if errors.As(err, &answered) && answered.Status().Code >= http.StatusInternalServerError {
		return true
	}
	return errors.As(err, &network) || errors.Is(err, ErrProjectNotRead) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		kerrors.IsServerTimeout(err) || kerrors.IsTimeout(err) || kerrors.IsTooManyRequests(err) ||
		kerrors.IsServiceUnavailable(err) || kerrors.IsInternalError(err)
}
```

A message that names many children has the first 5 and *and N more*.

## The controls on a workflow

Five step types act on the workflow of the target's Application: suspend, resume, restart, terminate and roll back. What only touches the Application's status is done as the step's account. What takes more, such as deleting revisions, KubeVela does itself for a template in `vela-system`, and as the account for any other, since whoever writes a template elsewhere would have KubeVela's access by it.

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/controls.go
// workflowControl is how a step of op controls the workflow of op's Application. What takes more than the Application's
// status KubeVela does itself, with own, but only for a template of the system namespace: whoever writes any other would
// have its access by it, so theirs does no more than the account it runs as may.
func (r *Reconciler) workflowControl(own context.Context, op *v2alpha1.Operation) oamprovidertypes.ControlWorkflow {
	return func(ctx context.Context, action, step, revision string) (oamprovidertypes.Outcome, error) {
		target := op.Spec.Target
		if !target.OfApplication() {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation runs against no Application"}, nil
		}
		kubevela := own
		if op.Status.Template.Namespace != oam.SystemDefinitionNamespace {
			kubevela = ctx
		}
		message, err := workflowoperation.ControlWorkflow(ctx, kubevela, r.StepClient,
			client.ObjectKey{Namespace: op.Namespace, Name: target.ApplicationName()}, workflowoperation.WorkflowControl{
				Action: workflowoperation.WorkflowAction(action), Step: step, Revision: revision, Run: fmt.Sprintf("%.8s", op.UID)})
		if err != nil && opoperation.Passing(err) {
			return oamprovidertypes.Outcome{}, err
		}
		if err != nil {
			return oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf("%s: %s", action, err)}, nil
		}
		return oamprovidertypes.Outcome{Message: message}, nil
	}
}
```

```go
package operation

import (
	"context"
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/rollout"
)

// WorkflowAction is what an Operation may do to the workflow of the Application it runs against.
type WorkflowAction string

const (
	// WorkflowSuspend stops the workflow where it is, and the rollouts under way, or one step and no rollouts.
	WorkflowSuspend WorkflowAction = "suspend"
	// WorkflowResume has a suspended workflow go on, and its rollouts, or one step and no rollouts.
	WorkflowResume WorkflowAction = "resume"
	// WorkflowRestart runs the workflow again, from the start or from one step.
	WorkflowRestart WorkflowAction = "restart"
	// WorkflowTerminate ends the workflow, as failed.
	WorkflowTerminate WorkflowAction = "terminate"
	// WorkflowRollback puts the Application back to the last revision that succeeded, or to one that is named.
	WorkflowRollback WorkflowAction = "rollback"
)

// WorkflowControl is one thing done to the workflow of an Application.
type WorkflowControl struct {
	Action WorkflowAction
	// Step is the one to suspend, resume or restart from. The whole workflow, if empty.
	Step string
	// Revision is the one to go back to, for a rollback only, as RevisionName takes it. The last that succeeded, if empty.
	Revision string
	// Run tells what asks for this from anything else that does. Asked again by the same, a rollback to Revision is done once.
	Run string
}

// ControlWorkflow does what control says to the workflow of the Application at key, and says what it did. Done again, as after a
// stop, it changes nothing more. What only writes the workflow's status is done with account, and first; what reaches
// past it, to rollouts, revisions, trackers and the workflow's context, with kubevela.
func ControlWorkflow(account, kubevela context.Context, cli client.Client, key client.ObjectKey, control WorkflowControl) (string, error) {
	if control.Step != "" && control.Action != WorkflowSuspend && control.Action != WorkflowResume && control.Action != WorkflowRestart {
		return "", fmt.Errorf("step is given, and %s takes no step", control.Action)
	}
	if control.Revision != "" && control.Action != WorkflowRollback {
		return "", fmt.Errorf("revision is given and the action is %s: only rollback takes a revision", control.Action)
	}
	message := ""
	err := retry.RetryOnConflict(retry.DefaultBackoff, func() (err error) {
		message, err = controlWorkflow(account, kubevela, cli, key, control)
		return err
	})
	return message, err
}

func controlWorkflow(account, kubevela context.Context, cli client.Client, key client.ObjectKey, control WorkflowControl) (string, error) {
	action, step := control.Action, control.Step
	reader := account
	if action == WorkflowRollback || action == WorkflowRestart && step != "" {
		reader = kubevela
	}
	app := &v1beta1.Application{}
	if err := cli.Get(reader, key, app); err != nil {
		return "", err
	}
	workflow, of := app.Status.Workflow, "the workflow of Application "+app.Name
	switch action {
	case WorkflowRollback:
		if control.Revision != "" {
			return rollbackOnce(kubevela, cli, app, control)
		}
		return "rolled Application " + app.Name + " back", NewApplicationWorkflowOperator(cli, nil, app).Rollback(kubevela)
	case WorkflowRestart:
		if step != "" {
			return "restarted " + of + " from step " + step, NewApplicationWorkflowStepOperator(cli, nil, app).Restart(kubevela, step)
		}
		if workflow == nil {
			return of + " is starting already", nil
		}
		return "restarted " + of, NewApplicationWorkflowOperator(cli, nil, app).Restart(account)
	case WorkflowSuspend, WorkflowResume, WorkflowTerminate:
	default:
		return "", fmt.Errorf("there is no action %q", action)
	}

	if workflow == nil {
		return "", fmt.Errorf("the Application %s has no workflow yet", app.Name)
	}
	if action == WorkflowTerminate {
		if workflow.Terminated || workflow.Finished {
			return of + " is over already", nil
		}
		return "terminated " + of, TerminateWorkflow(account, cli, app)
	}
	if workflow.Terminated {
		return "", fmt.Errorf("%s was terminated: restart it instead", of)
	}
	if step != "" {
		return controlStep(account, cli, app, action, step)
	}
	if action == WorkflowSuspend {
		if err := SuspendWorkflow(account, cli, app, ""); err != nil {
			return "", err
		}
		return "suspended " + of, rollout.SuspendRollout(kubevela, cli, app, nil)
	}
	if err := ResumeWorkflow(account, cli, app, ""); err != nil {
		return "", err
	}
	_, err := rollout.ResumeRollout(kubevela, cli, app, nil)
	return "resumed " + of, err
}

// controlStep suspends or resumes one step of the workflow of app, which has one that was not terminated.
func controlStep(ctx context.Context, cli client.Client, app *v1beta1.Application, action WorkflowAction, step string) (string, error) {
	of := fmt.Sprintf("step %s of the workflow of Application %s", step, app.Name)
	phase, found := phaseOf(app.Status.Workflow.Steps, step)
	if !found {
		return "", fmt.Errorf("the workflow of Application %s has no step %s that has started", app.Name, step)
	}
	if action == WorkflowSuspend {
		switch phase {
		case workflowv1alpha1.WorkflowStepPhaseSuspending:
			return of + " is suspended already", nil
		case workflowv1alpha1.WorkflowStepPhaseRunning:
			return "suspended " + of, SuspendWorkflow(ctx, cli, app, step)
		default:
			return "", fmt.Errorf("%s is not running: it is %s", of, phase)
		}
	}
	switch phase {
	case workflowv1alpha1.WorkflowStepPhaseSuspending:
		return "resumed " + of, ResumeWorkflow(ctx, cli, app, step)
	case workflowv1alpha1.WorkflowStepPhasePending:
		return "", fmt.Errorf("%s has not started", of)
	default:
		return of + " is not suspended: it has gone on already", nil
	}
}

func phaseOf(steps []workflowv1alpha1.WorkflowStepStatus, name string) (workflowv1alpha1.WorkflowStepPhase, bool) {
	for _, s := range steps {
		if s.Name == name {
			return s.Phase, true
		}
		for _, sub := range s.SubStepsStatus {
			if sub.Name == name {
				return sub.Phase, true
			}
		}
	}
	return "", false
}

// rollbackOnce puts app back to the revision control names, unless control's run has done so already.
func rollbackOnce(ctx context.Context, cli client.Client, app *v1beta1.Application, control WorkflowControl) (string, error) {
	name := RevisionName(app, control.Revision)
	version := fmt.Sprintf("rollback-%s-%s", strings.TrimPrefix(name, app.Name+"-"), control.Run)
	// One stopped half way has left KubeVela off for the Application, so it is not done.
	if oam.GetPublishVersion(app) == version && oam.GetControllerRequirement(app) == "" {
		return "rolled Application " + app.Name + " back to " + name + " already", nil
	}
	_, err := RollbackTo(ctx, cli, app, name, version)
	if errors.Is(err, ErrAtRevision) {
		return "Application " + app.Name + " is at " + name + " already", nil
	}
	return "rolled Application " + app.Name + " back to " + name, err
}
```

```go
// pkg/workflow/operation/rollback_plan.go
// PlanRollback is what Rollback would do to app: back to its latest revision, or, with a publish version, to the last one
// that succeeded.
func PlanRollback(ctx context.Context, cli client.Client, app *v1beta1.Application) (*RollbackPlan, error) {
	if err := checkRollback(app); err != nil {
		return nil, err
	}
	if oam.GetPublishVersion(app) == "" {
		if app.Status.LatestRevision == nil || app.Status.LatestRevision.Name == "" {
			return nil, fmt.Errorf("the latest revision is not set: %s", app.Name)
		}
		revision := &v1beta1.ApplicationRevision{}
		if err := cli.Get(ctx, types.NamespacedName{Name: app.Status.LatestRevision.Name, Namespace: app.Namespace}, revision); err != nil {
			return nil, fmt.Errorf("failed to get the latest revision: %w", err)
		}
		// Its empty decoded spec would otherwise replace the Application's.
		if err := revision.Spec.DecodeError(); err != nil {
			return nil, fmt.Errorf("the latest revision %s: %w", revision.Name, err)
		}
		return &RollbackPlan{To: revision}, nil
	}

	revs, err := application.GetSortedAppRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to list revisions for application %s/%s", app.Namespace, app.Name)
	}
	plan := &RollbackPlan{}
	for i := len(revs) - 1; i >= 0; i-- {
		rev := revs[i].DeepCopy()
		if rev.Status.Succeeded && oam.GetPublishVersion(rev) != "" {
			plan.To = rev
			break
		}
		plan.Deletes = append(plan.Deletes, rev)
	}
	if plan.To == nil {
		return nil, errors.Errorf("failed to find previous succeeded revision for application %s/%s", app.Namespace, app.Name)
	}
	// Its empty decoded spec would otherwise replace the Application's. Refuse rather than pick an
	// older revision, which would roll back further than asked.
	if err := plan.To.Spec.DecodeError(); err != nil {
		return nil, errors.Wrapf(err, "cannot roll back to revision %s", plan.To.Name)
	}
	return plan, nil
}

// CheckRollbackTo is an error where app may not be put back to a revision that is named: VelaUX deploys the ones it
// manages from its own copy, and would undo it.
func CheckRollbackTo(app *v1beta1.Application) error {
	return velaux.RefuseOwned(app, "revisions")
}

// RollbackTo puts app back to revision, and gives its name in full. An Application with a publish version gets
// publishVersion instead, and runs with the definitions the revision was made with; one without is changed to the
// revision's spec. No revision is deleted.
func RollbackTo(ctx context.Context, cli client.Client, app *v1beta1.Application, revision, publishVersion string) (string, error) {
	if err := CheckRollbackTo(app); err != nil {
		return "", err
	}
	name := RevisionName(app, revision)
	missing := fmt.Errorf("Application %s has no revision %s", app.Name, name) //nolint:staticcheck // a kind starts with a capital
	already := errors.Wrapf(ErrAtRevision, "Application %s is what revision %s has already", app.Name, name)
	if oam.GetPublishVersion(app) != "" {
		if err := checkRollback(app); err != nil {
			return "", err
		}
		_, _, err := kubevelaapp.RollbackApplicationWithRevision(ctx, cli, app.Name, app.Namespace, name, publishVersion)
		switch {
		case errors.Is(err, kubevelaapp.ErrNotMatchRevision):
			return "", missing
		case errors.Is(err, kubevelaapp.ErrRevisionNotChange):
			return "", already
		}
		return name, err
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := cli.Get(ctx, types.NamespacedName{Name: name, Namespace: app.Namespace}, rev); err != nil {
		if apierrors.IsNotFound(err) {
			return "", missing
		}
		return "", errors.Wrapf(err, "failed to get revision %s", name)
	}
	if rev.Labels[oam.LabelAppName] != app.Name {
		return "", missing
	}
	// Its empty decoded spec would otherwise replace the Application's.
	if err := rev.Spec.DecodeError(); err != nil {
		return "", errors.Wrapf(err, "cannot roll back to revision %s", name)
	}
	// Before its workflow is looked at, which a rollback just made has running.
	written := rev.Spec.Application.Spec.AsWritten()
	if equality.Semantic.DeepEqual(app.Spec, written) {
		return "", already
	}
	if err := checkRollback(app); err != nil {
		return "", err
	}
	app.Spec = written
	return name, cli.Update(ctx, app)
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/writestatus.go
// statusWriter is how a step of op records something on op's target. KubeVela writes it, with own: an account that could
// would need the whole of the Application's status, its workflow included. The step has no say in what it is recorded on.
func (r *Reconciler) statusWriter(own context.Context, op *v2alpha1.Operation, cluster string) oamprovidertypes.WriteStatus {
	return func(patch []byte) (oamprovidertypes.Outcome, error) {
		target := op.Spec.Target
		if !target.OfApplication() {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation runs against no Application to write status on"}, nil
		}
		component := ""
		if target.Kind == v2alpha1.OperationTargetComponent {
			component = target.Name
		}
		if op.Status.Template.Spec.Attach.Once() {
			cluster = ""
		}
		err := workflowoperation.RecordStatus(own, r.APIReader, r.Client,
			client.ObjectKey{Namespace: op.Namespace, Name: target.ApplicationName()}, component, cluster, op.Name, patch)
		if err != nil && (opoperation.Passing(err) || kerrors.IsConflict(err)) {
			return oamprovidertypes.Outcome{}, err
		}
		if err != nil {
			return oamprovidertypes.Outcome{Failed: true, Message: err.Error()}, nil //nolint:nilerr // another try would end the same, so the step fails
		}
		return oamprovidertypes.Outcome{}, nil
	}
}
```
