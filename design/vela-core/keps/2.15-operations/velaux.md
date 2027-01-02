# KEP-2.15 in VelaUX

The server's routes and bodies, and the rules the screens go by. [What each screen shows](README.md#addendum-the-screens) is in the KEP, with pictures. The code is VelaUX's prototype, at `5cf510a7d` of `feat/cluster-operations`.

- [How a request is made](#how-a-request-is-made)
- [Routes](#routes)
- [Bodies](#bodies)
- [What a person may do now](#what-a-person-may-do-now)
- [What is wrong, and why](#what-is-wrong-and-why)
- [What each state looks like](#what-each-state-looks-like)
- [The list](#the-list)
- [The restart dialog](#the-restart-dialog)
- [When it reads again](#when-it-reads-again)
- [Setting up a template's access](#setting-up-a-templates-access)
- [What waits, on the page of what is held](#what-waits-on-the-page-of-what-is-held)
- [Files](#files)

## How a request is made

The server reads and acts on the hub **as the person**, so the hub's answer is the one that counts. VelaUX's own permissions are a first check, and decide what is shown. An Operation that is in no environment, one that removes a Tenant, a Project, an addon or a cluster, has no VelaUX permission of its own: it is found, and acted on, by what the hub lets the person do. A VelaUX Administrator is lent a little more. The hub is asked as the person first, and where it refuses, again under their own name in VelaUX's admin group:

| The Operation | An Administrator may also |
|---|---|
| an addon's removal or upgrade | read it, restart it, skip it |
| a cluster's removal, once the cluster has gone | read it. Until then it is on the cluster's page |
| any other | nothing |

A service key and a person limited by the Global Portal are never an Administrator here:

```go
// pkg/server/domain/service/operation_removal.go
// removalAccess is how the person gets at removals, or why they can't at all. A key is for what its permission sets say, and the
// Global Portal may lend less than somebody's platform role, so neither makes an Administrator.
func (o *operationServiceImpl) removalAccess(ctx context.Context) (removalAccess, error) {
	user, err := o.signedIn(ctx)
	if err != nil {
		return removalAccess{}, err
	}
	var by removalAccess
	if own, err := o.themselves(ctx); err == nil {
		by.themselves = own
	}
	if user.IsAdmin() && KeyLimitFrom(ctx) == nil && PortalCeilingFrom(ctx) == "" {
		by.administrator = utils.WithUserInProject(ctx, user.Name, "", []string{model.RoleAdmin})
	}
	if by.themselves == nil && by.administrator == nil {
		return by, bcode.ErrOperationNotExist
	}
	return by, nil
}

// acting is ctx, which has read op, acting on it. What it may ask for on one that is lent depends on the action.
func (by removalAccess) acting(ctx context.Context, op *v2alpha1.Operation) context.Context {
	if by.administrator == nil || !actsOnAddon(op) && !removesCluster(op) {
		return ctx
	}
	return context.WithValue(ctx, lentKey{}, by)
}

// lent is whether an Administrator may read op for being one: that of an addon, and the removal of a cluster that has gone.
// Until then a cluster has it on its own page.
func (o *operationServiceImpl) lent(by removalAccess, op *v2alpha1.Operation) bool {
	if !removesCluster(op) {
		return actsOnAddon(op)
	}
	sc := &v1beta1.SpokeCluster{}
	err := o.KubeClient.Get(by.administrator, client.ObjectKey{Namespace: op.Namespace, Name: op.Spec.Target.Name}, sc)
	if err != nil && !apierrors.IsNotFound(err) && !meta.IsNoMatchError(err) {
		klog.Warningf("failed to find whether the cluster that the operation %s removes has gone: %s", op.Name, err.Error())
		return false
	}
	return err != nil || sc.UID != op.Spec.Removal.UID
}

// askLent asks as the person themselves, and where the hub refuses them, a restart or a skip on an addon as an Administrator.
func (o *operationServiceImpl) askLent(by removalAccess, op *v2alpha1.Operation, request v2alpha1.OperationRequest, opts ...client.SubResourcePatchOption) error {
	addon := actsOnAddon(op)
	err := error(apierrors.NewForbidden(v2alpha1.SchemeGroupVersion.WithResource("operations").GroupResource(), op.Name, errors.New(lentOnly(op))))
	if by.themselves != nil {
		err = o.ask(by.themselves, op, request, opts...)
	}
	if addon && apierrors.IsForbidden(err) && (request.Action == v2alpha1.OperationActionRestart || request.Action == v2alpha1.OperationActionSkip) {
		return o.ask(by.administrator, op, request, opts...)
	}
	return err
}
```

The screens show nothing of this on a hub with no Operations: the capability `operations` is off, and the routes answer 33002. It is on where vela-core's feature gate is, and the hub serves the CRD:

```go
// pkg/server/domain/service/capabilities.go
// runs is whether gate is on and the API server has the kind it is for.
func runs(cli client.Client, gates map[string]string, gate string, kind schema.GroupVersionKind) bool {
	if on, err := strconv.ParseBool(gates[gate]); err != nil || !on {
		return false
	}
	_, err := cli.RESTMapper().RESTMapping(kind.GroupKind(), kind.Version)
	return err == nil
}
```

## Routes

Under `/api/v1`. `{env}` is `-` for a run that is in no environment.

| Route | What it is for | VelaUX's permission |
|---|---|---|
| `GET /operations?project=&env=&status=` | every run in the person's projects | `operation: list` |
| `GET /applications/{appName}/envs/{envName}/leaving?workflowName=` | what a deploy with that workflow, or a recycle with none, takes out of which cluster | the Application's |
| `GET /applications/{appName}/operations` | an Application's | `operation: list` |
| `GET /applications/{appName}/operation_templates` | what may be run on it | `operation: create` |
| `GET .../operation_templates/{envName}/{templateName}?component=` | its form, steps and clusters | `operation: create` |
| `GET`, `POST .../operation_templates/{envName}/{templateName}/access` | what the template's account lacks, and granting it as the person | `operation: create` |
| `POST /applications/{appName}/operations` | run it | `operation: create` |
| `POST .../operations/check` | the same as a server-side dry run | `operation: create` |
| `GET .../operations/{envName}/{operationName}` | one run | `operation: detail` |
| `GET .../{operationName}/logs?cluster=&step=` | a step's logs | `operation: detail` |
| `POST .../{operationName}/{approve, resume, suspend, terminate, restart, skip}` | act on it | `operation:` the action |
| `POST .../{operationName}/check_restart` | what a restart would be told | `operation: restart` |
| `/removals/{operationName}` and the same below it | runs that are in no environment | none |
| `/cluster_infra/{clusters/{clusterName}, pools/{namespace}/{name}, shared/{namespace}/{name}}/operations`, and the same below it | runs on clusters. `shared` can only be read | `cluster: operate` to run or act |
| `POST /addons/{addonName}/upgrade/cancel` | Cancel Upgrade: the addon stays at the version it has | `addon: update` |
| `POST /tenant_settings/{tenantName}/removal/restart?project=` | run the failed removal of a Tenant again, or of one of its projects | none: the hub says |
| `POST /tenant_settings/{tenantName}/upgrade/restart` | the same for its blueprint's upgrade | none: the hub says |

What isn't a route of its own:

| On screen | What it does |
|---|---|
| *`<template>` runs first* in a delete, disable or upgrade dialog | the response for the object has `removalHook` or `upgradeHook`, looked up as the server |
| **Go Back to the Old Type** | is a link to the Application's Revisions page, to deploy the one before |
| The card for a component that is leaving | goes by `status.leaving[]` in the Application's status, and reads the Operation it names for `may` |

## Bodies

An Operation is given to the browser as KubeVela has it, with what VelaUX knows added beside it. Its `spec`, `status` and `metadata` are [as in the API](api.md), so a field added there needs nothing here.

```go
package v1

import (
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// ListOperationOptions narrows the Operations listed. An empty field leaves none out.
type ListOperationOptions struct {
	Project string
	Env     string
	Status  string
}

// ListOperationsResponse is the Operations a person may see.
type ListOperationsResponse struct {
	Operations []*OperationBase `json:"operations"`
	// Unreadable are the environments whose Operations could not be read.
	Unreadable []string `json:"unreadable,omitempty"`
}

// OperationBase is an Operation as KubeVela has it, with where it is in VelaUX and what the person asking may do to it.
type OperationBase struct {
	v2alpha1.Operation `json:",inline"`
	// Env is the environment whose namespace it is in, or empty for one that removes a Tenant, a Project or an addon, or that
	// upgrades an addon.
	Env string `json:"env"`
	// SharedNamespace is whether other environments have that namespace too, with nothing to say which it is for.
	SharedNamespace bool `json:"sharedNamespace,omitempty"`
	// AppName is VelaUX's name for the application it runs against, where that is one of VelaUX's.
	AppName string `json:"appName,omitempty"`
	Project string `json:"project"`
	// TargetAlias is what people call the Tenant it removes, while that is there.
	TargetAlias string `json:"targetAlias,omitempty"`
	// May are the actions the person may ask for now.
	May []v2alpha1.OperationAction `json:"may"`
	// ApprovalRefused is why the person may not give the approval it waits for.
	ApprovalRefused string `json:"approvalRefused,omitempty"`
	// Dropped is whether its application has moved on from the migration it did not finish, by going back to the old type or
	// changing it again, its addon no longer waits for the upgrade, or the cluster of a pool for the change that waited for it.
	Dropped bool `json:"dropped,omitempty"`
	// You is the person's name as KubeVela records it.
	You string `json:"you"`
	// Loops are its forEach steps by cluster, then by step.
	Loops map[string]map[string]PipelineRunLoop `json:"loops,omitempty"`
	// Logged are the names of the steps with logs, by cluster.
	Logged map[string][]string `json:"logged,omitempty"`
}

// OperationStepLogs is what a step logged.
type OperationStepLogs struct {
	Containers []OperationContainerLogs `json:"containers"`
	// URL is where its logs are, where the step says they are at one.
	URL string `json:"url,omitempty"`
}

// OperationContainerLogs are the last lines a container logged. One with no pod is what KubeVela itself logged for the step.
type OperationContainerLogs struct {
	Cluster   string   `json:"cluster,omitempty"`
	Pod       string   `json:"pod,omitempty"`
	Container string   `json:"container,omitempty"`
	Lines     []string `json:"lines"`
	// Unread is why they could not be read, or not all of them.
	Unread string `json:"unread,omitempty"`
}

// OperationActionRequest is how far an action on an Operation goes. All but a resume or suspend of one step is for restarts.
type OperationActionRequest struct {
	// Cluster is the only one to restart, or empty for each.
	Cluster string `json:"cluster,omitempty"`
	// Step is where to restart from, or empty for the start. A loop's item is named as its pass is in the status.
	Step string `json:"step,omitempty"`
	// Only runs that step and none after it.
	Only bool `json:"only,omitempty"`
	// FailedOnly runs again the Operations it started that failed.
	FailedOnly bool `json:"failedOnly,omitempty"`
	// RefreshInputs reads the template's sources again.
	RefreshInputs bool `json:"refreshInputs,omitempty"`
	// Force runs again what KubeVela otherwise would not.
	Force bool `json:"force,omitempty"`
}

// RestartCheck is what KubeVela would say to a restart. An empty one goes ahead.
type RestartCheck struct {
	// Refused is why it can't be done, whether forced or not.
	Refused string `json:"refused,omitempty"`
	// NeedsForce is whether it goes ahead only when forced.
	NeedsForce bool `json:"needsForce,omitempty"`
	// Reason is why it needs force, in KubeVela's words.
	Reason string `json:"reason,omitempty"`
	// Causes are what is in the way, one at a time, where KubeVela says.
	Causes []OperationCause `json:"causes,omitempty"`
}

// OperationCause is one thing in the way of what somebody asked of an Operation.
type OperationCause struct {
	// Type is one of KubeVela's, such as OperationStepNotRepeatable.
	Type    string `json:"type"`
	Cluster string `json:"cluster,omitempty"`
	Step    string `json:"step,omitempty"`
	Message string `json:"message,omitempty"`
}

// ListOperationTemplatesResponse is what a person may run on an application.
type ListOperationTemplatesResponse struct {
	Templates []*OperationTemplateBase `json:"templates"`
	// Unreadable are the environments whose templates could not be read.
	Unreadable []string `json:"unreadable,omitempty"`
}

// OperationTemplateBase is an OperationTemplate the person may run on the application in one of its environments.
type OperationTemplateBase struct {
	// ID is the template's name with the namespace it is in: <home>.<name>.
	ID string `json:"id"`
	// Env is the environment it may be run in.
	Env string `json:"env"`
	// Name is what an Operation there calls it.
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Impact is the highest among its steps: safe, disruptive or irreversible.
	Impact string `json:"impact,omitempty"`
	// Approval is who a run waits for, if anybody.
	Approval *v2alpha1.OperationApproval `json:"approval,omitempty"`
	// StartSuspended is whether a run waits for somebody to start it.
	StartSuspended bool `json:"startSuspended,omitempty"`
	// StartDelay is how long a run waits before its first step, such as 30s.
	StartDelay string `json:"startDelay,omitempty"`
	// SuspendTargetReconciliation is whether KubeVela leaves the target as the steps make it until a run is over.
	SuspendTargetReconciliation bool `json:"suspendTargetReconciliation,omitempty"`
	// RunOnce is whether it runs once, on the hub, whichever clusters the application is in.
	RunOnce bool `json:"runOnce,omitempty"`
	// Targets are what of the application it may be run on.
	Targets []OperationTemplateTarget `json:"targets"`
}

// OperationTemplateTarget is one component a template may be run on, or the whole application where it names none.
type OperationTemplateTarget struct {
	Component string `json:"component,omitempty"`
	Type      string `json:"type,omitempty"`
}

// OperationTemplateDetail is what running a template takes.
type OperationTemplateDetail struct {
	OperationTemplateBase `json:",inline"`
	// UISchema is the form of its parameters.
	UISchema schema.UISchema `json:"uiSchema,omitempty"`
	// Parallel is whether the steps run at the same time, but for those that wait for others.
	Parallel bool `json:"parallel,omitempty"`
	// Steps are what a run does.
	Steps []views.OperationTemplateStep `json:"steps"`
	// Clusters are those the target is in.
	Clusters []OperationCluster `json:"clusters"`
	// Account is the template's own ServiceAccount, as <namespace>/<name>, or empty where its steps run as the project or as
	// whoever starts it.
	Account string `json:"account,omitempty"`
}

// OperationAccessState is how far access that was granted has got.
type OperationAccessState string

const (
	// OperationAccessApplying is access KubeVela has yet to give
	OperationAccessApplying OperationAccessState = "Applying"
	// OperationAccessReady is access KubeVela has given
	OperationAccessReady OperationAccessState = "Ready"
	// OperationAccessFailed is access KubeVela couldn't give
	OperationAccessFailed OperationAccessState = "Failed"
)

// OperationAccess is what gives a template's account its access in an environment's namespace.
type OperationAccess struct {
	// Account is the ServiceAccount, as <namespace>/<name>.
	Account   string `json:"account"`
	Namespace string `json:"namespace"`
	// Application is the one that gives the access, as <namespace>/<name>.
	Application string `json:"application"`
	// Rules are all the account may do in Namespace afterwards.
	Rules []v2alpha1.OperationAccess `json:"rules"`
	// Added are those of Rules the Application doesn't have yet. It gives AlsoIn the same rules, so they get these too.
	Added  []v2alpha1.OperationAccess `json:"added,omitempty"`
	AlsoIn []string                   `json:"alsoIn,omitempty"`
	// MayGrant is whether the person may have VelaUX do it. Otherwise YAML is for somebody who may, and Why is why not.
	MayGrant bool   `json:"mayGrant"`
	Why      string `json:"why,omitempty"`
	YAML     string `json:"yaml"`
	// Revision stands for all of the above, for a grant to be of what the person saw.
	Revision string `json:"revision"`
	// State is empty until the Application gives all of Rules in Namespace.
	State   OperationAccessState `json:"state,omitempty"`
	Message string               `json:"message,omitempty"`
}

// GrantOperationAccessRequest asks for the access the person was shown.
type GrantOperationAccessRequest struct {
	Revision string `json:"revision" validate:"required"`
}

// OperationCluster is a cluster an Operation may run in.
type OperationCluster struct {
	Name  string `json:"name"`
	Alias string `json:"alias,omitempty"`
	// Labels are only those the platform shows to projects.
	Labels map[string]string `json:"labels,omitempty"`
	// Disconnected is set where KubeVela knows the cluster is down, so a run on several clusters fails there at once.
	Disconnected bool `json:"disconnected,omitempty"`
}

// RunOperationRequest asks for an Operation on an application.
type RunOperationRequest struct {
	// Env is empty for one on clusters.
	Env      string `json:"env,omitempty"`
	Template string `json:"template" validate:"required"`
	// Component is the one to run it on, or empty for the whole application.
	Component string `json:"component,omitempty"`
	// Clusters are those to run it in, or empty for each the target is in that the template allows.
	Clusters   []string               `json:"clusters,omitempty"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
	// TTLSeconds is how long to keep its record once it is over: 0 for always, or nothing for the hub's default.
	TTLSeconds *int32 `json:"ttlSeconds,omitempty" validate:"omitempty,min=0"`
	// DeleteFailed is whether a record is deleted on time where the run failed too.
	DeleteFailed bool `json:"deleteFailed,omitempty"`
}

// OperationCheck is what KubeVela would say to an Operation. One with no Refused goes ahead.
type OperationCheck struct {
	// Refused is why it can't be run.
	Refused string `json:"refused,omitempty"`
	// OnlyParameters is whether nothing but its parameters is wrong.
	OnlyParameters bool `json:"onlyParameters,omitempty"`
	// Lacks is set where it can't be run because of what its account may not do.
	Lacks *OperationLacks `json:"lacks,omitempty"`
	// Warnings are what KubeVela says of one that goes ahead.
	Warnings []string `json:"warnings,omitempty"`
	// Clusters are where it would run.
	Clusters []string `json:"clusters,omitempty"`
}

// OperationLacks is what the account an Operation's steps run as may not do.
type OperationLacks struct {
	// RunsAs and Namespace are empty where KubeVela names neither.
	RunsAs    string   `json:"runsAs,omitempty"`
	Namespace string   `json:"namespace,omitempty"`
	Access    []string `json:"access"`
}
```

`impact` is `safe`, `disruptive` or `irreversible`, and may come capitalised. The browser goes by either.

**What a deploy takes out.** The server renders the Application as it would deploy it, compares that with what is deployed, and has KubeVela say what leaves and which template is for each: the same function its garbage collection uses. Where that can't be worked out, the dialog says *What this takes out of a cluster is not known.* and the person may still deploy.

```go
// pkg/server/interfaces/api/dto/v1/types.go
// LeavingComponent is a component that a deployment, or a recycling, takes out of a cluster.
type LeavingComponent struct {
	Component string `json:"component"`
	Type      string `json:"type"`
	Cluster   string `json:"cluster"`
	// Namespace is the one it leaves, where it stays in another of the cluster.
	Namespace string `json:"namespace,omitempty"`
	// Template is the OperationTemplate that runs before it goes, and Step the step in which it does.
	Template string `json:"template,omitempty"`
	Step     string `json:"step,omitempty"`
	// Refused is why KubeVela can't tell which template to run, which has the component wait where it is.
	Refused string `json:"refused,omitempty"`
}

// ListLeavingComponentsResponse is what a deployment, or a recycling, takes out of which cluster.
type ListLeavingComponentsResponse struct {
	Components []LeavingComponent `json:"components"`
}
```

```go
// pkg/server/domain/service/application.go
// ListLeavingComponents are the components that deploying app with a workflow takes out of a cluster, or recycling it from the
// env where no workflow is named, and what runs first.
func (c *applicationServiceImpl) ListLeavingComponents(ctx context.Context, app *model.Application, envName, workflowName string) (*apisv1.ListLeavingComponentsResponse, error) {
	out := &apisv1.ListLeavingComponentsResponse{Components: []apisv1.LeavingComponent{}}
	was, err := c.GetApplicationCRInEnv(ctx, app, envName)
	if err != nil {
		return nil, err
	}
	if was == nil || was.DeletionTimestamp != nil {
		return out, nil
	}
	var now *v1beta1.Application
	if workflowName != "" {
		if now, err = c.renderOAMApplication(ctx, app, workflowName, envName, ""); err != nil {
			return nil, err
		}
	}
	leaving, err := tenancy.Leaving(ctx, c.KubeClient, was, now)
	if err != nil {
		return nil, bcode.ErrLeavingUnknown.SetMessage(err.Error())
	}
	for _, l := range leaving {
		out.Components = append(out.Components, apisv1.LeavingComponent{Component: l.Component, Type: l.Type, Cluster: l.Cluster,
			Namespace: l.Namespace, Template: l.Template, Step: l.Step, Refused: l.Refused})
	}
	return out, nil
}
```

```go
// pkg/server/infrastructure/datastore/tenancy/removal.go
// LeavingComponent is a component that leaves a cluster, and Namespace the one it leaves where it stays in another there.
type LeavingComponent struct {
	Component, Type, Cluster, Namespace string
	// RemovalHook is what runs before it goes, or empty.
	RemovalHook
	// Refused is why KubeVela can't tell which template to run, which has the component wait where it is.
	Refused string
}

// Leaving are the components of was that leave a cluster once it is now, or once it is deleted where now is nil, with what runs
// first. It is read as VelaUX, as removalHook is.
func Leaving(ctx context.Context, cli client.Client, was, now *v1beta1.Application) ([]LeavingComponent, error) {
	leavers, err := multicluster.Leavers(utils.AsVelaUXAdmin(ctx), cli, was, now)
	if err != nil {
		return nil, err
	}
	out := make([]LeavingComponent, 0, len(leavers))
	for _, l := range leavers {
		c := LeavingComponent{Component: l.Component, Type: l.Type, Cluster: l.Cluster, Namespace: l.Namespace}
		// KubeVela runs nothing before a component of its own Applications goes.
		if was.Namespace != types.DefaultKubeVelaNS {
			c.Refused = l.Refused
			if l.Template != nil {
				c.RemovalHook = RemovalHook{Template: l.Template.Name, Step: stepTitle(l.Template, oamoperation.RemoveStepType)}
			}
		}
		out = append(out, c)
	}
	return out, nil
}

func hookOf(tmpl *v2alpha1.OperationTemplate, err error, kind v2alpha1.OperationTargetKind, name string) *RemovalHook {
	if err != nil {
		if !meta.IsNoMatchError(err) {
			klog.Warningf("failed to find what runs before %s %s is removed: %s", kind, name, err.Error())
		}
		return nil
	}
	if tmpl == nil {
		return nil
	}
	return &RemovalHook{Template: tmpl.Name, Step: stepTitle(tmpl, oamoperation.RemoveStepType)}
}

// stepTitle is what people call the last step of tmpl that is of kind.
func stepTitle(tmpl *v2alpha1.OperationTemplate, kind string) string {
	title := ""
	for _, step := range tmpl.Spec.Workflow.Steps {
		if step.Type != kind {
			continue
		}
		if title = step.Name; step.Meta != nil && step.Meta.Alias != "" {
			title = step.Meta.Alias
		}
	}
	return title
}
```

What is held says so in the response for the object itself:

| Response | Being removed | Being upgraded | What would run |
|---|---|---|---|
| an addon (`AddonBaseStatus`, `AddonStatusResponse`) | `removal` | `upgrade` | `removalHook`, and `upgradeHook` on `DetailAddonResponse`. `AddonPlanResponse.upgrade` for a version |
| an Application's status | `removal` | | `removalHook` |
| a Tenant's settings (`TenantSettings`) | `removal`, and `projectRemovals` by project | `upgrade` | `childHook` for a Tenant below it, `projectHook` for a project |
| a Tenant in a list (`TenantChild`) | `removal` | `upgrade` | |
| what follows a Tenant blueprint (`TenantFollows`) | | `upgrade` | `upgradeHook`, on `BlueprintForm` |
| a cluster (`FleetCluster`) | `removal` | `upgrade` | `removalHook`, and `upgradeHook` on each `BlueprintRevisionChoice` |
| a pool's member (`ClusterPoolMember`) | `removal` | `upgrade` | |

```go
// pkg/server/interfaces/api/dto/v1/types.go
// AddonUpgrade is an upgrade that waits for an Operation. Until that lets it go the addon stays at from.
type AddonUpgrade struct {
	// State is Waiting, Running or Failed.
	State   string    `json:"state"`
	From    string    `json:"from"`
	To      string    `json:"to"`
	Started time.Time `json:"started"`
	// Reason is what it is Waiting for.
	Reason string `json:"reason,omitempty"`
	// Operation is the Operation it waits for, by name, once KubeVela has made it.
	Operation string `json:"operation,omitempty"`
	CanOpen   bool   `json:"canOpen,omitempty"`
}

// UpgradeHook is an OperationTemplate that runs before an addon, or the blueprint of a Tenant or a cluster, moves between two versions, with the step in which it does.
type UpgradeHook struct {
	Template string `json:"template"`
	Step     string `json:"step"`
	From     string `json:"from"`
	To       string `json:"to"`
}

// AddonUpgradeCheck is what an upgrade asks the user to accept.
type AddonUpgradeCheck struct {
	// From and To are the versions the addon's upgrade rules compare.
	From       string                 `json:"from"`
	To         string                 `json:"to"`
	Boundaries []AddonUpgradeBoundary `json:"boundaries"`
	// Definitions are the definitions the upgrade leaves out that
	// Applications use.
	Definitions []AddonUpgradeDefinition `json:"definitions,omitempty"`
}

// Removal is how the removal of a Tenant, a Project, an addon or an Application that somebody deleted stands. Until it is Going, all of it is as it was.
type Removal struct {
	// State is Going, Waiting, Running or Failed.
	State   string    `json:"state"`
	Deleted time.Time `json:"deleted"`
	// Reason is what it is Waiting for.
	Reason string `json:"reason,omitempty"`
	// Operation is the Operation it waits for, by name.
	Operation  string `json:"operation,omitempty"`
	CanOpen    bool   `json:"canOpen,omitempty"`
	CanRestart bool   `json:"canRestart,omitempty"`
	// RestartRefused is that KubeVela could not run it again when somebody last asked
	RestartRefused bool `json:"restartRefused,omitempty"`
}

// RemovalHook is an OperationTemplate that runs before a Tenant, a Project, an addon, an Application or a cluster is removed, with the step in which that goes.
type RemovalHook struct {
	Template string `json:"template"`
	Step     string `json:"step"`
}

// TenantUpgrade is a Tenant's move to a later version of its blueprint that waits for an Operation. Until that lets it go the Tenant stays at from.
type TenantUpgrade struct {
	// State is Waiting, Running or Failed.
	State string `json:"state"`
	From  string `json:"from"`
	// To is empty where nothing says which version it moves to.
	To      string    `json:"to,omitempty"`
	Started time.Time `json:"started"`
	// Reason is what it is Waiting for.
	Reason string `json:"reason,omitempty"`
	// Operation is the Operation it waits for, by name.
	Operation  string `json:"operation,omitempty"`
	CanOpen    bool   `json:"canOpen,omitempty"`
	CanRestart bool   `json:"canRestart,omitempty"`
	// RestartRefused is that KubeVela could not run it again when somebody last asked
	RestartRefused bool `json:"restartRefused,omitempty"`
}
```

```go
// pkg/server/interfaces/api/dto/v1/cluster_infra.go
// ClusterUpgrade is a cluster's move to a later version of its blueprint that waits for an Operation. Until that lets it go the
// cluster stays at From.
type ClusterUpgrade struct {
	// State is Waiting, Running or Failed.
	State   string    `json:"state"`
	From    string    `json:"from"`
	To      string    `json:"to"`
	Started time.Time `json:"started"`
	// Reason is what it waits for, where that is no Operation of its own.
	Reason string `json:"reason,omitempty"`
	// Operation is the one it waits for, by name.
	Operation string `json:"operation,omitempty"`
}
```

`state` comes from the reason of the condition KubeVela sets, and from nothing the person has to be able to read:

```go
// pkg/server/infrastructure/datastore/tenancy/removal.go
// removal is how the removal of target, which is o, stands for the person c acts as, or nil if nobody has deleted it.
func (s *Store) removal(ctx context.Context, c client.Client, o client.Object, target v2alpha1.OperationTarget) *Removal {
	deleted := o.GetDeletionTimestamp()
	if deleted == nil {
		return nil
	}
	var reason, message string
	if held := meta.FindStatusCondition(*kvtenancy.RemovalConditions(o), kvtenancy.ConditionRemovalHeld); held != nil && held.Status == metav1.ConditionTrue {
		reason, message = held.Reason, held.Message
	}
	r := standing(o, target, reason, message)
	if r.Operation == "" {
		return r
	}
	r.CanOpen = s.may(ctx, c, "get", "operations", types.DefaultKubeVelaNS, r.Operation)
	if r.State == RemovalFailed && !r.RestartRefused {
		key, resource := oamoperation.TargetKey("", &target), "tenants"
		if target.Kind == v2alpha1.OperationTargetProject {
			resource = "projects"
		}
		r.CanRestart = s.may(ctx, c, "delete", resource, key.Namespace, key.Name) && s.may(ctx, c, "patch", resource, key.Namespace, key.Name)
	}
	return r
}

func removalOf(app *v1beta1.Application, target v2alpha1.OperationTarget) *Removal {
	if app.DeletionTimestamp == nil {
		return nil
	}
	var reason, message string
	if held := app.Status.GetCondition(kvtenancy.ConditionRemovalHeld); held.Status == corev1.ConditionTrue {
		reason, message = string(held.Reason), held.Message
	}
	return standing(app, target, reason, message)
}

// standing is how the removal of o, which is target, stands where KubeVela holds it for reason, or for none.
func standing(o client.Object, target v2alpha1.OperationTarget, reason, message string) *Removal {
	r := &Removal{State: stateOf(reason), Deleted: o.GetDeletionTimestamp().Time, RestartRefused: reason == kvtenancy.RemovalRestartRefused}
	switch r.State { //nolint:exhaustive // the rest wait for an Operation
	case RemovalGoing:
		return r
	case RemovalWaiting:
		r.Reason = message
		return r
	}
	if o.GetAnnotations()[kvtenancy.AnnotationRestartRemoval] != "" {
		// Somebody has asked for it to run again, and KubeVela has yet to take that up.
		r.State, r.RestartRefused = RemovalRunning, false
	}
	r.Operation = oamoperation.NewRemoval("", target, v2alpha1.OperationRemoved{UID: o.GetUID()}).Name
	return r
}

// stateOf is how what KubeVela holds for reason stands, or for none.
func stateOf(reason string) RemovalState {
	switch reason {
	case "":
		return RemovalGoing
	case kvtenancy.RemovalWaitingForOperation:
		return RemovalRunning
	case kvtenancy.RemovalOperationFailed, kvtenancy.RemovalRestartRefused:
		return RemovalFailed
	}
	return RemovalWaiting
}
```

```go
// pkg/server/infrastructure/datastore/tenancy/upgrade.go
// AddonUpgrade is the upgrade that the addon app waits in, or nil. It is read as VelaUX: whoever may see an addon is told which
// version is installed, and need not be able to read what says so. What the person may do about it is not said.
func AddonUpgrade(ctx context.Context, cli client.Client, app *v1beta1.Application) (*Upgrade, error) {
	held := app.Status.GetCondition(oamoperation.ConditionUpgradeHeld)
	resting := app.Status.Phase == common.ApplicationRunning
	if app.DeletionTimestamp != nil || (held.Status != corev1.ConditionTrue && !resting) {
		return nil, nil
	}
	ctx = utils.AsVelaUXAdmin(ctx)
	move, err := oamoperation.FindMove(ctx, cli, app, app.Labels[oam.LabelAddonVersion])
	if err != nil || move == nil {
		return nil, err
	}
	up := &Upgrade{State: RemovalRunning, From: move.From, To: move.To, Started: held.LastTransitionTime.Time}
	if held.Status != corev1.ConditionTrue {
		// Somebody has just asked for it, and KubeVela has yet to take it up.
		if AddonUpgradeHook(ctx, cli, app, move.To) == nil {
			return nil, nil
		}
		up.Started = time.Now()
		return up, nil
	}
	if up.State = stateOf(string(held.Reason)); up.State == RemovalWaiting {
		up.Reason = held.Message
		return up, nil
	}
	op, err := oamoperation.CurrentUpgrade(ctx, cli, app, move)
	if err != nil {
		return nil, err
	}
	if op != nil {
		up.Operation, up.Started = op.Name, op.CreationTimestamp.Time
	}
	return up, nil
}

// upgradeHeld is what KubeVela says holds the upgrade of t, or nil.
func upgradeHeld(t *v1alpha1.Tenant) *metav1.Condition {
	held := meta.FindStatusCondition(t.Status.Conditions, kvtenancy.ConditionUpgradeHeld)
	if held == nil || held.Status != metav1.ConditionTrue || t.DeletionTimestamp != nil || t.Status.Blueprint == nil {
		return nil
	}
	return held
}

// upgrade is how the upgrade of the Tenant t stands for the person c acts as, or nil if none is held.
func (s *Store) upgrade(ctx context.Context, c client.Client, h *hub, t *v1alpha1.Tenant) *TenantUpgrade {
	up := s.heldUpgrade(ctx, t, func() string { return s.upgradesTo(ctx, h, t) })
	if up == nil || up.Operation == "" {
		return up
	}
	up.CanOpen = s.may(ctx, c, "get", "operations", types.DefaultKubeVelaNS, up.Operation)
	if up.State == RemovalFailed && !up.RestartRefused {
		up.CanRestart = s.may(ctx, c, "update", "tenants", "", t.Name) && s.may(ctx, c, "patch", "tenants", "", t.Name)
	}
	return up
}

// heldUpgrade is how the upgrade of t stands, or nil if none is held. to is the version it moves to while no Operation says so.
func (s *Store) heldUpgrade(ctx context.Context, t *v1alpha1.Tenant, to func() string) *TenantUpgrade {
	held := upgradeHeld(t)
	if held == nil {
		return nil
	}
	up := &TenantUpgrade{Upgrade: Upgrade{State: stateOf(held.Reason), From: versionIn(t.Status.Blueprint),
		Started: held.LastTransitionTime.Time}, RestartRefused: held.Reason == kvtenancy.RemovalRestartRefused}
	if up.State == RemovalWaiting {
		up.Reason, up.To = held.Message, to()
		return up
	}
	op, err := TenantUpgradeOperation(ctx, s.Client, t)
	if err != nil {
		klog.Warningf("failed to find the operation that upgrades Tenant %s: %s", t.Name, err.Error())
	}
	if op == nil {
		up.To = to()
		return up
	}
	if t.Annotations[kvtenancy.AnnotationRestartUpgrade] != "" {
		// Somebody has asked for it to run again, and KubeVela has yet to take that up.
		up.State, up.RestartRefused = RemovalRunning, false
	}
	up.Operation, up.To, up.Started = op.Name, op.Spec.Upgrade.To, op.CreationTimestamp.Time
	return up
}
```

## What a person may do now

`may` on a run is what the buttons go by. Each action is asked about three ways, the cheapest first: do KubeVela's rules allow it as the run stands (the same `Check` the webhook uses), do VelaUX's roles, and does **the hub**, which is asked once for all of them with an [`OperationReview`](api.md#operationreview). Nobody is shown a button KubeVela would refuse. The hub's own admission policies are not in the answer, so a click may still be refused by one, in that policy's words.

```go
// pkg/server/domain/service/operation.go
// fillMay sets what the person may ask of base now: what KubeVela's rules allow as it stands, less what VelaUX's roles leave
// out, less what the hub says it would refuse them.
func (o *operationServiceImpl) fillMay(ctx context.Context, base *apisv1.OperationBase) {
	op := &base.Operation
	base.You, _ = ctx.Value(&apisv1.CtxKeyUser).(string)
	var may []v2alpha1.OperationAction
	for _, action := range OperationActions {
		request := v2alpha1.OperationRequest{Action: action, By: base.You, Force: action == v2alpha1.OperationActionRestart}
		if op.Status.Request != nil && action != v2alpha1.OperationActionTerminate {
			continue
		}
		if action == v2alpha1.OperationActionSkip && (base.Dropped || targetWent(op)) {
			// Nothing waits for it any more.
			continue
		}
		if action == v2alpha1.OperationActionRestart && base.Dropped && op.Spec.Upgrade != nil {
			// It would do what comes before the upgrade, and fail there.
			continue
		}
		if err := workflowoperation.Check(op, &request, nil); err != nil {
			if action == v2alpha1.OperationActionApprove && op.AwaitsApproval() {
				base.ApprovalRefused = err.Error()
			}
			continue
		}
		if o.allows(ctx, base, string(action)) {
			may = append(may, action)
		}
	}
	if len(may) == 0 {
		return
	}
	said, answered, err := o.review(ctx, op, nil)
	if err != nil {
		klog.Warningf("failed to find what %s may ask of the operation %s: %s", base.You, op.Name, err.Error())
		return
	}
	if !answered {
		o.tryEach(ctx, base, may)
		return
	}
	for _, action := range may {
		switch answer := said[action]; {
		case answer.Allowed:
			base.May = append(base.May, action)
		case action == v2alpha1.OperationActionApprove:
			base.ApprovalRefused = answer.Reason
		}
	}
}

// review is what the hub says whoever ctx acts as may ask of op: everything, or only request. answered is false where it
// doesn't say, and then only a dry run tells.
func (o *operationServiceImpl) review(ctx context.Context, op *v2alpha1.Operation, request *v2alpha1.OperationRequest) (said map[v2alpha1.OperationAction]reviewed, answered bool, err error) {
	if by, ok := ctx.Value(lentKey{}).(removalAccess); ok {
		return o.reviewLent(by, op, request)
	}
	actions, answered, err := workflowoperation.Review(ctx, o.KubeClient, op, request)
	if err != nil || !answered {
		return nil, false, err
	}
	said = map[v2alpha1.OperationAction]reviewed{}
	for _, a := range actions {
		said[v2alpha1.OperationAction(a.Action)] = reviewed{a}
	}
	return said, true, nil
}

// allows is whether VelaUX's own roles let the person take action on base. They say nothing of one that is in no
// project: the hub decides that, by whoever it is asked as. On clusters, they say who may operate on each.
func (o *operationServiceImpl) allows(ctx context.Context, base *apisv1.OperationBase, action string) bool {
	if _, ok := clusterPlaceFrom(ctx); ok {
		return o.onEach(ctx, &base.Operation, actionOperate)
	}
	if inNoEnvironment(&base.Operation) {
		return true
	}
	ok, err := o.RBACService.Allows(ctx, resourceOperation, func(name string) string {
		switch name {
		case ResourceMaps["project"].pathName:
			return base.Project
		case "appName":
			return base.AppName
		case "operationName":
			return base.Name
		}
		return ""
	}, action)
	if err != nil {
		klog.Warningf("failed to check whether %s may %s the operation %s: %s", base.You, action, base.Name, err.Error())
	}
	return ok && err == nil
}
```

A hub that can't answer is asked with a dry run of each action instead. The buttons are the same, but each one the person may not use leaves a refusal in the hub's audit log every time the page refreshes. [What to leave out when reading it](README.md#what-you-may-do-with-a-run).

```go
// pkg/server/domain/service/operation.go
// tryEach sets which of may a dry run as the person allows, for a hub that doesn't say. Each that it refuses is in the hub's
// audit log as a refusal.
func (o *operationServiceImpl) tryEach(ctx context.Context, base *apisv1.OperationBase, may []v2alpha1.OperationAction) {
	op := &base.Operation
	// KubeVela decides an approval and a skip each apart from the other actions, which go together, save that an Administrator
	// may restart the Operation of an addon, whatever else they may do.
	var refused, asked bool
	for _, action := range may {
		request := v2alpha1.OperationRequest{Action: action, Force: action == v2alpha1.OperationActionRestart}
		switch action { //nolint:exhaustive // the rest go together
		case v2alpha1.OperationActionApprove:
			if err := o.ask(ctx, op, request, client.DryRunAll); err != nil {
				base.ApprovalRefused = refusalOf(err)
				continue
			}
		case v2alpha1.OperationActionSkip, v2alpha1.OperationActionRestart:
			if o.ask(ctx, op, request, client.DryRunAll) != nil {
				continue
			}
		default:
			if !asked {
				refused, asked = o.ask(ctx, op, request, client.DryRunAll) != nil, true
			}
			if refused {
				continue
			}
		}
		base.May = append(base.May, action)
	}
}
```

`approvalRefused` is why the person may not give an approval that is waited for, and is shown where the button would be. `dropped` is a run that nothing waits for any more.

## What is wrong, and why

| Code | HTTP | Said |
|---|---|---|
| 33001 | 404 | there is no such Operation, or you may not see it |
| 33002 | 404 | this hub doesn't run Operations |
| 33003 | 400 | KubeVela refused this. The message is KubeVela's own |
| 33004 | 404 | there is no such Operation to run here, or you may not run it |
| 33005 | 403 | you may not set up this access |
| 33006 | 409 | this has changed since you looked. Look at it again |
| 33007 | 404 | this Operation has no account of its own |
| 33008 | 400 | it can't be restarted from here. Ask a hub admin to look at its Operation |
| 33009 | 403 | only somebody who may delete it can restart its removal |
| 33010 | 404 | this step has no logs |
| 33011 | 403 | only somebody who may change the Tenant can restart its upgrade |

A refusal has its reasons apart in the API server's `details.causes`, [each with a type](implementation.md#conditions-and-reasons). The server reads the cluster and the step out of each, and `check_restart` gives them to the browser, which puts the steps' titles in place of their names. A cause of a type it doesn't know has it show KubeVela's sentence whole.

```go
// pkg/server/domain/service/operation.go
// CheckRestart is what KubeVela would say to a restart, which nothing comes of.
func (o *operationServiceImpl) CheckRestart(ctx context.Context, appName, envName, name string, request v2alpha1.OperationRequest) (*apisv1.RestartCheck, error) {
	ctx, base, err := o.find(ctx, appName, envName, name)
	if err != nil {
		return nil, err
	}
	request.Action, request.Force = v2alpha1.OperationActionRestart, false
	said, answered, err := o.review(ctx, &base.Operation, &request)
	switch answer := said[request.Action]; {
	case err != nil:
		return nil, asRefusal(err)
	case answered && !answer.Allowed:
		return &apisv1.RestartCheck{Refused: answer.Reason, Causes: answer.causes()}, nil
	case answered:
		return &apisv1.RestartCheck{NeedsForce: answer.NeedsForce, Reason: answer.Reason, Causes: answer.causes()}, nil
	}
	unforced := o.ask(ctx, &base.Operation, request, client.DryRunAll)
	if unforced == nil {
		return &apisv1.RestartCheck{}, nil
	}
	if !isRefusal(unforced) {
		return nil, asRefusal(unforced)
	}
	request.Force = true
	forced := o.ask(ctx, &base.Operation, request, client.DryRunAll)
	if forced == nil {
		return &apisv1.RestartCheck{NeedsForce: true, Reason: refusalOf(unforced), Causes: causesOf(unforced)}, nil
	}
	if !isRefusal(forced) {
		return nil, asRefusal(forced)
	}
	return &apisv1.RestartCheck{Refused: refusalOf(forced), Causes: causesOf(forced)}, nil
}

// causesOf are what KubeVela says is in the way of what it refused, one at a time, or nothing where it doesn't say.
func causesOf(err error) []apisv1.OperationCause {
	var status apierrors.APIStatus
	if !errors.As(err, &status) || status.Status().Details == nil {
		return nil
	}
	var out []apisv1.OperationCause
	for _, c := range status.Status().Details.Causes {
		cause := apisv1.OperationCause{Type: string(c.Type), Message: c.Message}
		if ref, ok := oamoperation.StepOf(c); ok {
			cause.Cluster, cause.Step = ref.Cluster, ref.Step
		} else if cluster, ok := strings.CutPrefix(c.Field, "status.workflows["); ok {
			cause.Cluster = strings.TrimSuffix(cluster, "]")
		}
		out = append(out, cause)
	}
	return out
}

// isRefusal is whether KubeVela or the API server turned a request down, rather than failing to answer it.
func isRefusal(err error) bool {
	return apierrors.IsForbidden(err) || apierrors.IsInvalid(err) || apierrors.IsBadRequest(err)
}

// asRefusal is err as the person is told of it.
func asRefusal(err error) error {
	switch {
	case isRefusal(err):
		return bcode.ErrOperationRefused.SetMessage(refusalOf(err))
	case apierrors.IsNotFound(err):
		return bcode.ErrOperationNotExist
	}
	return err
}

// refusalOf is why KubeVela refused something, in its own words, without what the API server puts around them.
func refusalOf(err error) string {
	message := err.Error()
	var status apierrors.APIStatus
	if errors.As(err, &status) {
		message = status.Status().Message
	}
	if _, after, ok := strings.Cut(message, "denied the request: "); ok {
		message = after
	}
	if _, after, ok := strings.Cut(message, "status.request: Forbidden: "); ok {
		message = after
	}
	return message
}
```

`check_restart` asks the hub about that one restart. Refused, it can't be done. Allowed only with force, the dialog asks the person to tick a box. Where the hub can't answer, it tries twice with a dry run: as asked, and then forced.

## What each state looks like

| `status` | Badge | Buttons, of those in `may` |
|---|---|---|
| no phase, or `Pending` | Pending | Terminate, or Cancel if it hasn't begun |
| `Running` | Running | Suspend, Terminate |
| `Suspended`, with `starting` | **Needs Checking** | Run the Step Again, Terminate |
| `Suspended`, with `startsAt` | Starting Soon, with a countdown | Start Now, Cancel |
| `Suspended`, with `approval.waitingFor` | Waiting for Approval | Approve, Terminate |
| `Suspended`, no step run yet | Ready to Start | Start, Cancel |
| `Suspended`, otherwise | Suspended | Resume, Terminate |
| `Succeeded` | Succeeded | Restart |
| `Failed`, `Cancelled` | Failed, Cancelled | Restart, and Skip while something waits for it |

A run with a request that KubeVela has yet to carry out shows that button as loading. What it is waiting for, and its main button, are at the top of the page. The rest are in the header.

## The list

Runs are in the order they were made, the newest first, with a child under the run that started it. The filter keeps a row with all it started. A folded row says how many runs are under it and the worst state among them, in this order: Failed, Needs Checking, Waiting for Approval, Ready to Start, Suspended, Cancelled, Starting Soon, Running, Pending, Succeeded. That is what went wrong, then what waits for somebody, then what isn't over.

```ts
import type { Tone } from '../../components/StatusBadge';
import { parentOf, state } from './model';
import type { Operation } from './types';

// Folded is an Operation with those its steps started.
export type Folded = { op: Operation; children: Folded[] };

export const keyOf = (op: Operation) => `${op.metadata.namespace}/${op.metadata.name}`;

// folded puts each Operation under the one that started it, both in the order given. One whose parent is not in the list
// stands by itself.
export function folded(operations: Operation[]): Folded[] {
  const all = new Map(operations.map((op) => [keyOf(op), { op, children: [] } as Folded]));
  const top: Folded[] = [];
  all.forEach((row) => {
    const parent = parentOf(row.op);
    const over = parent && all.get(`${row.op.metadata.namespace}/${parent.name}`);
    const same = over && (!parent?.uid || !over.op.metadata.uid || parent.uid === over.op.metadata.uid);
    (over && same ? over.children : top).push(row);
  });
  return top;
}

// matching are the rows a filter asks for, in the order of the list, each with all it started. One under a row that is asked
// for stays there.
export function matching(operations: Operation[], is: (op: Operation) => boolean): Folded[] {
  const pick = (rows: Folded[]): Folded[] => rows.flatMap((r) => (is(r.op) ? [r] : pick(r.children)));
  const picked = new Map(pick(folded(operations)).map((r) => [r.op, r]));
  return operations.flatMap((op) => picked.get(op) || []);
}

// The states from the worst: what went wrong, then what waits for somebody, then what is not over.
const order = [
  'Failed',
  'Needs Checking',
  'Waiting for Approval',
  'Ready to Start',
  'Suspended',
  'Cancelled',
  'Starting Soon',
  'Running',
  'Pending',
  'Succeeded',
];

export type Inside = { count: number; worst: number; tone: Tone; label: string };

// inside sums up all that row started, those further down too: how many there are, the worst state, and how many are in it.
export function inside(row: Folded): Inside | undefined {
  const under = (r: Folded): Operation[] => r.children.flatMap((c) => [c.op, ...under(c)]);
  const states = under(row).map(state);
  const label = order.find((l) => states.some((s) => s.label === l));
  const worst = states.filter((s) => s.label === label);
  return worst.length ? { count: states.length, worst: worst.length, ...worst[0] } : undefined;
}

export type Row = Folded & { depth: number };

// rowsOf are the rows to show: those at the top, and what is under each open one.
export const rowsOf = (rows: Folded[], open: Set<string>, depth = 0): Row[] =>
  rows.flatMap((row) => [
    { ...row, depth },
    ...(open.has(keyOf(row.op)) ? rowsOf(row.children, open, depth + 1) : []),
  ]);
```

## The restart dialog

It opens on the least that is likely to put the run right: the children that failed, or else the step that failed, or else all of it.

```ts
import { isOver, itemsOf, stepsOf, stepTitle, templateOf, templateSteps, titleAt } from './model';
import type { ActionRequest, Operation, OperationCause, OperationWorkflow } from './types';

export type Scope = 'failed' | 'step' | 'only' | 'all';

// Choice is what somebody has picked in the restart dialog.
export interface Choice {
  scope: Scope;
  // cluster is the only one to restart, or empty for all of them.
  cluster: string;
  step: string;
  // part is the loop's pass or the group's step to restart from, or empty for the whole of step.
  part: string;
  refresh: boolean;
  // sure is whether they agreed to run again what KubeVela warns of.
  sure: boolean;
}

export interface Option {
  value: string;
  label: string;
}

// requestOf is what c asks KubeVela for.
export function requestOf(c: Choice): ActionRequest {
  const named = c.scope === 'step' || c.scope === 'only';
  return {
    ...(c.cluster && { cluster: c.cluster }),
    ...(named && { step: c.part || c.step }),
    ...(c.scope === 'only' && { only: true }),
    ...(c.scope === 'failed' && { failedOnly: true }),
    ...(c.refresh && { refreshInputs: true }),
    ...(c.sure && { force: true }),
  };
}

const workflowsIn = (op: Operation, cluster: string): OperationWorkflow[] =>
  (op.status.workflows || []).filter((w) => !cluster || w.cluster === cluster);

export const failedChildren = (op: Operation) =>
  !!op.status.workflows?.some((w) => w.children?.some((c) => c.phase === 'Failed'));

// firstChoice is the least that is likely to put op right.
export function firstChoice(op: Operation): Choice {
  const workflows = op.status.workflows || [];
  const failed = workflows.filter((w) => w.status === 'failed');
  const step = failed[0]?.steps.find((s) => s.phase === 'failed');
  return {
    scope: failedChildren(op) ? 'failed' : step ? 'step' : 'all',
    cluster: failed.length === 1 && clusterChoices(op).length > 0 ? failed[0].cluster : '',
    step: step?.name || workflows[0]?.steps[0]?.name || '',
    part: step?.subSteps?.find((s) => s.phase === 'failed')?.name || '',
    refresh: false,
    sure: false,
  };
}

// needsApproval is whether a restart may have to be approved again. status.approval also records who restarted a run that
// needs none.
export const needsApproval = (op: Operation) => !!op.status.template?.spec.approval || !!op.status.approval?.needed;

// clusterChoices are the clusters op may be restarted in one at a time: KubeVela takes that only once the run is over.
export const clusterChoices = (op: Operation): string[] =>
  op.spec.clusters.length > 1 && isOver(op) ? workflowsIn(op, '').map((w) => w.cluster) : [];

// stepsToRestart are the steps reached in cluster, or in any.
export function stepsToRestart(op: Operation, cluster: string): Option[] {
  const reached = new Set(workflowsIn(op, cluster).flatMap((w) => w.steps.map((s) => s.name)));
  return templateSteps(op)
    .filter((s) => reached.has(s.name))
    .map((s) => ({ value: s.name, label: stepTitle(op, s.name) }));
}

const noted = (label: string, phase?: string) =>
  phase === 'failed' || phase === 'skipped' ? `${label}, ${phase}` : label;

// partsOf are the parts of step that may be restarted by themselves, for a loop or a group.
export function partsOf(
  op: Operation,
  cluster: string,
  step: string
): { label: string; every: string; parts: Option[] } | undefined {
  const template = templateSteps(op).find((s) => s.name === step);
  if (!template?.forEach && !template?.subSteps?.length) {
    return undefined;
  }
  const parts = new Map<string, string>();
  const add = (name: string, label: string) => !parts.has(name) && parts.set(name, label);
  workflowsIn(op, cluster).forEach((w) => {
    const reached = new Set(w.steps.find((s) => s.name === step)?.subSteps?.map((s) => s.name));
    const now = stepsOf(op, w).find((s) => s.name === step);
    if (!now) {
      return;
    }
    if (!template.forEach) {
      now.subSteps?.forEach((s) => reached.has(s.name) && add(s.name, noted(s.alias || s.name, s.phase)));
      return;
    }
    itemsOf(now, template).forEach((item) =>
      item.passes.forEach((p) => {
        if (reached.has(p.name)) {
          const of = template.subSteps ? templateOf(op, w, p.name) : undefined;
          add(
            p.name,
            noted(`${item.label} (item ${item.index})${of ? `: ${of.meta?.alias || of.name}` : ''}`, p.phase)
          );
        }
      })
    );
  });
  return {
    label: template.forEach ? 'Item' : 'Step in the Group',
    every: template.forEach ? 'Every Item' : 'All of Them',
    parts: Array.from(parts).map(([value, label]) => ({ value, label })),
  };
}

// Obstacles are what is in the way of a restart: the clusters it has succeeded in, the steps nothing says are safe to run
// twice, and why a step can't run alone.
export interface Obstacles {
  done: string[];
  unsafe: string[];
  alone: string[];
}

// obstaclesOf is what KubeVela's causes come to, or nothing where it gives none or one that isn't known here: its sentence
// has it all then.
export function obstaclesOf(op: Operation, causes: OperationCause[] = []): Obstacles | undefined {
  const out: Obstacles = { done: [], unsafe: [], alone: [] };
  const unsafe = new Map<string, string[]>();
  for (const { type, cluster = '', step, message = '' } of causes) {
    const title = step && titleAt(op, { cluster, step });
    if (type === 'OperationSucceeded') {
      out.done.push(cluster);
    } else if (type === 'OperationStepNotRepeatable' && title) {
      unsafe.set(title, [...(unsafe.get(title) || []), cluster]);
    } else if (type === 'OperationStepNotAlone') {
      // KubeVela begins it with the step's name.
      out.alone.push(title && message.startsWith(`${step} `) ? title + message.slice(step.length) : sentence(message));
    } else {
      return undefined;
    }
  }
  unsafe.forEach((clusters, title) =>
    out.unsafe.push(clusters.length < op.spec.clusters.length ? `${title} (${clusters.join(', ')})` : title)
  );
  return causes.length ? out : undefined;
}

export const sentence = (words: string) => words.charAt(0).toUpperCase() + words.slice(1);

// messageOf is KubeVela's word on op as a sentence. One that begins with the name of what it runs on keeps that as it is.
export function messageOf(op: Operation): string {
  const { target } = op.spec;
  const message = op.status.message || '';
  return [target?.name, target?.application].some((n) => n && message.startsWith(`${n} `))
    ? message
    : sentence(message);
}

// clusterMessage is KubeVela's word on one cluster's run, empty where the Operation's own message already says it.
export const clusterMessage = (op: Operation, w: OperationWorkflow): string =>
  w.message && !op.status.message?.includes(w.message) ? sentence(w.message) : '';
```

## When it reads again

The list reads again 10 seconds after the last answer, and a run's page after 5, or 1 while a request waits to be carried out. The list does so only while a run in it is going (`going`: it isn't over, or something was asked of it) and the page is on screen. A failed read keeps what was shown, says it is out of date, and is tried again.

```ts
import { useEffect, useMemo, useRef, useState } from 'react';

// Failure is why a call failed: the server's code and message, or neither where it was not reached.
export type Failure = { code?: number; message?: string };

export const failureOf = (e: any): Failure => ({ code: e?.BusinessCode, message: e?.Message });

// Polled is what was last read, and why the latest read failed, if it did.
export type Polled<T> = { data?: T; failure?: Failure };

type PollerOptions<T> = {
  load: () => Promise<T>;
  // every is how long to rest between reads, in milliseconds.
  every: number | ((data?: T) => number);
  // going is whether data may still change.
  going: (data: T) => boolean;
  // gone is whether a failure means there is nothing to read any more.
  gone?: (failure: Failure) => boolean;
  visible: () => boolean;
  onChange: (state: Polled<T>) => void;
};

// createPoller reads at once, then every so often while what it read may change and the page is on screen. A failed read
// keeps what was read before, and is tried again.
export function createPoller<T>(o: PollerOptions<T>) {
  let state: Polled<T> = {};
  let run = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let stopped = false;

  const wanted = () =>
    !stopped && (state.failure ? !o.gone?.(state.failure) : state.data !== undefined && o.going(state.data));
  const schedule = () => {
    clearTimeout(timer);
    if (wanted() && o.visible()) {
      timer = setTimeout(read, typeof o.every === 'function' ? o.every(state.data) : o.every);
    }
  };
  const settle = (id: number, next: Polled<T>) => {
    // An answer overtaken by a later read is dropped.
    if (id === run && !stopped) {
      state = next;
      o.onChange(state);
      schedule();
    }
  };
  function read(): Promise<void> {
    clearTimeout(timer);
    const id = ++run;
    return o.load().then(
      (data) => settle(id, { data }),
      (e) => {
        const failure = failureOf(e);
        settle(id, { data: o.gone?.(failure) ? undefined : state.data, failure });
      }
    );
  }
  return {
    read,
    // shown is to be called when the page comes back on screen.
    shown: () => {
      if (wanted()) {
        read();
      }
    },
    // hidden is to be called when the page leaves the screen.
    hidden: () => clearTimeout(timer),
    stop: () => {
      stopped = true;
      clearTimeout(timer);
    },
  };
}

type Options<T> = Pick<PollerOptions<T>, 'load' | 'every' | 'going' | 'gone'>;

// usePolled polls for as long as the component shows, afresh for each key. With no key it waits for one.
export function usePolled<T>(
  key: string | undefined,
  options: Options<T>
): Polled<T> & { reload: () => Promise<void> } {
  const [state, setState] = useState<{ key?: string } & Polled<T>>({});
  const latest = useRef(options);
  latest.current = options;
  const poller = useRef<ReturnType<typeof createPoller>>();
  useEffect(() => {
    if (key === undefined) {
      return undefined;
    }
    const p = createPoller<T>({
      load: () => latest.current.load(),
      every: latest.current.every,
      going: (data) => latest.current.going(data),
      gone: (failure) => !!latest.current.gone?.(failure),
      visible: () => document.visibilityState === 'visible',
      onChange: (next) => setState({ key, ...next }),
    });
    poller.current = p;
    const onVisibility = () => (document.visibilityState === 'visible' ? p.shown() : p.hidden());
    document.addEventListener('visibilitychange', onVisibility);
    p.read();
    return () => {
      document.removeEventListener('visibilitychange', onVisibility);
      p.stop();
    };
  }, [key]);
  const reload = useMemo(() => () => poller.current?.read() || Promise.resolve(), []);
  // What was read for another key is not this one's.
  return state.key === key ? { data: state.data, failure: state.failure, reload } : { reload };
}
```

The words and colours, a step's own state and what a step waits for are all in one file with no React in it:

```ts
import moment from 'moment';

import type { WorkflowStepStatus } from '@velaux/data';

import { groupMode, stepEdges } from '../../components/PipelineGraph/dependencies';
import { loopLanes, withLoops } from '../../components/PipelineGraph/loop';
import type { Lane } from '../../components/PipelineGraph/loop';
import { stepStatus } from '../../components/PipelineGraph/status';
import type { Tone } from '../../components/StatusBadge';
import { placeOf } from './place';
import { noEnvironment } from './types';
import type {
  Impact,
  Loop,
  Operation,
  OperationPhase,
  OperationWorkflow,
  Point,
  StepMode,
  StepRef,
  StepStatus,
  TemplateStep,
} from './types';

// cutOff are the steps KubeVela stopped during, so nobody knows whether they finished. While the run goes on, those it has
// started are only running.
export const cutOff = (op: Operation): StepRef[] => (op.status.phase === 'Suspended' && op.status.starting) || [];

// state is how an Operation stands in the words the screens use: its phase, or what a held one waits for.
export function state(op: Operation): { tone: Tone; label: string } {
  const s = op.status;
  switch (s.phase) {
    case 'Suspended':
      if (cutOff(op).length) {
        return { tone: 'failed', label: 'Needs Checking' };
      }
      if (s.startsAt) {
        return { tone: 'suspended', label: 'Starting Soon' };
      }
      if (s.approval?.waitingFor?.length) {
        return { tone: 'suspended', label: 'Waiting for Approval' };
      }
      if (!begun(op)) {
        return { tone: 'suspended', label: 'Ready to Start' };
      }
      return { tone: 'suspended', label: 'Suspended' };
    case 'Pending':
      return { tone: 'neutral', label: 'Pending' };
    default:
      return { tone: phaseTone(s.phase), label: s.phase || 'Pending' };
  }
}

export function phaseTone(phase?: OperationPhase): Tone {
  switch (phase) {
    case 'Succeeded':
      return 'healthy';
    case 'Failed':
      return 'failed';
    case 'Running':
      return 'progressing';
    case 'Suspended':
      return 'suspended';
    default:
      return 'neutral';
  }
}

export const impactTone = (i?: Impact): Tone =>
  i === 'Irreversible' ? 'failed' : i === 'Disruptive' ? 'suspended' : 'healthy';

const ranks: Impact[] = ['Safe', 'Disruptive', 'Irreversible'];

// worstImpact is the strongest impact of steps; a step that names none is Safe.
export const worstImpact = (steps: TemplateStep[]): Impact =>
  steps.reduce<Impact>((worst, s) => {
    const i = s.meta?.impact || 'Safe';
    return ranks.indexOf(i) > ranks.indexOf(worst) ? i : worst;
  }, 'Safe');

export const templateSteps = (op: Operation) => op.status.template?.spec.workflow.steps || [];

export const stepTitle = (op: Operation, name: string) =>
  templateSteps(op).find((s) => s.name === name)?.meta?.alias || name;

export const workflowMode = (op: Operation): StepMode => op.status.template?.spec.workflow.mode?.steps || 'StepByStep';

// subStepMode is how a group's steps run: as the group says, else as the workflow does.
export const subStepMode = (op: Operation, group?: TemplateStep): StepMode =>
  groupMode(group?.mode, undefined, op.status.template?.spec.workflow.mode?.subSteps);

// specOf is steps as PipelineGraph and its loops read them.
export const specOf = (steps: TemplateStep[]): any[] =>
  steps.map((s) => ({ ...s, alias: s.meta?.alias, subSteps: s.subSteps && specOf(s.subSteps) }));

// drawnStep is a step as it was written, with what came of it.
export const drawnStep = (step: TemplateStep, status?: StepStatus & { loop?: Loop }): WorkflowStepStatus =>
  ({
    ...status,
    id: step.name,
    name: step.name,
    alias: step.meta?.alias,
    type: step.type,
    loop: step.forEach && { mode: step.forEach.mode || 'StepByStep', ...status?.loop },
    subSteps: step.forEach
      ? (status?.subSteps || []).map((p) => ({ ...p, id: p.name }))
      : step.subSteps?.map((sub) =>
          drawnStep(
            sub,
            status?.subSteps?.find((s) => s.name === sub.name)
          )
        ),
  } as WorkflowStepStatus);

// stepsOf are a cluster's steps as the template has them, with what came of those the run has reached.
export const stepsOf = (op: Operation, w: OperationWorkflow): WorkflowStepStatus[] => {
  const steps = withLoops(w.steps, op.loops?.[w.cluster]);
  return templateSteps(op).map((step) =>
    drawnStep(
      step,
      steps.find((s) => s.name === step.name)
    )
  );
};

export type Item = Lane<WorkflowStepStatus>;

export const itemsOf = (step: WorkflowStepStatus, template?: TemplateStep): Item[] =>
  loopLanes(step, template && specOf([template])[0]) as Item[];

const longest = <T extends { name: string }>(steps: T[]) =>
  steps.reduce<T | undefined>((best, s) => (!best || s.name.length > best.name.length ? s : best), undefined);

// templateOf is the template's step behind name, whether that is a step, a group's sub-step or a loop's pass. Passes are
// named <loop>-<item>[-<sub-step>], and one loop's name may begin another's, so the loop that has run the pass is
// preferred, then the longer name.
export function templateOf(op: Operation, w: OperationWorkflow, name: string): TemplateStep | undefined {
  const steps = templateSteps(op);
  const own = steps.concat(...steps.map((s) => (s.forEach ? [] : s.subSteps || []))).find((s) => s.name === name);
  if (own) {
    return own;
  }
  const ran = w.steps.find((s) => s.subSteps?.some((p) => p.name === name))?.name;
  const loop =
    steps.find((s) => s.forEach && s.name === ran) ||
    longest(steps.filter((s) => s.forEach && name.startsWith(`${s.name}-`)));
  return loop?.subSteps ? longest(loop.subSteps.filter((s) => name.endsWith(`-${s.name}`))) : loop;
}

// stepNamed is a step of a cluster, a group's sub-step or a loop's pass, as it stands now.
export function stepNamed(op: Operation, w: OperationWorkflow, name: string): WorkflowStepStatus | undefined {
  const within = (s: WorkflowStepStatus) =>
    s.loop
      ? itemsOf(
          s,
          templateSteps(op).find((t) => t.name === s.name)
        ).flatMap((i) => i.passes)
      : ((s.subSteps || []) as WorkflowStepStatus[]);
  return stepsOf(op, w)
    .flatMap((s) => [s, ...within(s)])
    .find((s) => s.name === name);
}

const over = (s: { phase?: string }) => ['succeeded', 'skipped', 'failed'].includes(s.phase || '');

// waitingOn names what each step not yet started waits for. Steps in order wait for the one before, which needs no saying.
export function waitingOn(
  steps: WorkflowStepStatus[],
  template: TemplateStep[],
  mode: StepMode
): Map<string, string[]> {
  const waits = new Map<string, string[]>();
  if (mode !== 'DAG') {
    return waits;
  }
  const byName = new Map(steps.map((s) => [s.name, s]));
  stepEdges(steps, template, mode).forEach(({ from, to }) => {
    const before = byName.get(from);
    const step = byName.get(to);
    if (before && step && !over(before) && (!step.phase || step.phase === 'pending')) {
      waits.set(to, [...(waits.get(to) || []), before.alias || before.name]);
    }
  });
  return waits;
}

// titleAt is the title of a step in a cluster. A loop's pass keeps its own name, which says which item it is for.
export function titleAt(op: Operation, ref: StepRef): string {
  const w = op.status.workflows?.find((one) => one.cluster === ref.cluster);
  const loop = w?.steps.find((s) => s.subSteps?.some((p) => p.name === ref.step));
  const step =
    (w && templateOf(op, w, ref.step)) ||
    templateSteps(op)
      .flatMap((s) => s.subSteps || [])
      .find((s) => s.name === ref.step);
  return loop && step?.name !== ref.step ? ref.step : step?.meta?.alias || ref.step;
}

// attemptTitle is the step an action was for: a loop's pass by its item, and its step where the loop has several.
export function attemptTitle(op: Operation, name: string): string {
  for (const w of op.status.workflows || []) {
    for (const loop of stepsOf(op, w).filter((s) => s.loop)) {
      const template = templateSteps(op).find((s) => s.name === loop.name);
      const item = itemsOf(loop, template).find((i) => i.passes.some((p) => p.name === name));
      if (item) {
        const sub = template?.subSteps && templateOf(op, w, name);
        return `${loop.alias || loop.name}: ${item.label}${sub ? `, ${sub.meta?.alias || sub.name}` : ''}`;
      }
    }
  }
  const step = templateSteps(op)
    .flatMap((s) => [s, ...(s.subSteps || [])])
    .find((s) => s.name === name);
  return step?.meta?.alias || name;
}

export type ItemState = 'failed' | 'running' | 'waiting' | 'skipped' | 'succeeded';

// itemState is how an item's passes stand as one. A step its condition left out does not keep an item from succeeding.
export function itemState(item: Item): ItemState {
  const phases = item.passes.map((p) => p.phase || 'pending');
  if (phases.includes('failed')) {
    return 'failed';
  }
  if (phases.every((p) => p === 'skipped')) {
    return 'skipped';
  }
  if (phases.every((p) => p === 'succeeded' || p === 'skipped')) {
    return 'succeeded';
  }
  return phases.every((p) => p === 'pending') ? 'waiting' : 'running';
}

export const isHeld = (op: Operation, cluster: string, step: string) =>
  isIn(op.status.approval?.waitingFor, cluster, step);
const isIn = (refs: StepRef[] | undefined, cluster: string, step: string) =>
  !!refs?.some((w) => w.cluster === cluster && w.step === step);

// badgeOf is a step's status, in the list and on the graph alike.
export function badgeOf(op: Operation, cluster: string, step: { name: string; phase?: string }) {
  if (isHeld(op, cluster, step.name)) {
    return { tone: 'suspended' as Tone, label: 'Waiting for Approval' };
  }
  if (isIn(cutOff(op), cluster, step.name)) {
    return { tone: 'failed' as Tone, label: 'Needs Checking' };
  }
  if (isIn(op.status.starting, cluster, step.name)) {
    return stepStatus({ ...step, phase: 'running' });
  }
  if (step.phase === 'suspending') {
    return { tone: 'suspended' as Tone, label: 'Suspended' };
  }
  return !step.phase || step.phase === 'pending' ? { tone: 'neutral' as Tone, label: 'Not Started' } : stepStatus(step);
}

// duration is a stretch of time in its two largest units.
export function duration(ms: number): string {
  const s = Math.max(0, Math.round(ms / 1000));
  const units: Array<[number, string]> = [
    [86400, 'd'],
    [3600, 'h'],
    [60, 'm'],
    [1, 's'],
  ];
  const at = units.findIndex(([n]) => s >= n);
  if (at < 0) {
    return '0s';
  }
  const [n, u] = units[at];
  const next = units[at + 1];
  const rest = next ? Math.floor((s % n) / next[0]) : 0;
  return `${Math.floor(s / n)}${u}${rest ? ` ${rest}${next[1]}` : ''}`;
}

// begun is whether any step has run.
export const begun = (op: Operation) => !!op.status.workflows?.some((w) => w.steps.some((s) => s.phase));

export const isOver = (op: Operation) => ['Succeeded', 'Failed', 'Cancelled'].includes(op.status.phase || '');

// going is whether op may still change by itself, or is about to do what somebody asked.
export const going = (op: Operation) => !isOver(op) || !!op.status.request;

export const ago = (t?: string, now = Date.now()) => (t ? `${duration(now - Date.parse(t)).split(' ')[0]} ago` : '-');

export const took = (from?: string, to?: string, now = Date.now()) =>
  from ? duration((to ? Date.parse(to) : now) - Date.parse(from)) : '-';

export const clock = (t?: string) => (t ? moment(t).format('HH:mm') : '-');

// when is a time of day, with the date where it is not today.
export const when = (t?: string, now = Date.now()) =>
  t && !moment(t).isSame(now, 'day') ? moment(t).format('D MMM HH:mm') : clock(t);

// person is a user as people know them: KubeVela's own account reads as KubeVela.
export const person = (user?: string) =>
  !user ? '-' : user.startsWith('system:serviceaccount:vela-system:') ? 'KubeVela' : user;

// asker is who asked for something: where they were in a role, whose account asks for them, the person and the role.
export const asker = (who?: { user?: string; person?: string }) => {
  const role = who?.user?.match(/^system:serviceaccount:[^:]+:vela-role-(.+)$/)?.[1];
  return role ? `${who?.person ? `${who.person} in ` : ''}role ${role}` : person(who?.user);
};

// removerOf is who removed what op removes, where that is known.
export const removerOf = (op: Operation) => op.status.removedBy || op.spec.removal?.removedBy;

// operationLink is an Operation's page, under its application where it has one, or what else it is on.
export const operationLink = (op: Pick<Operation, 'appName' | 'env' | 'on'>, name: string) =>
  op.on
    ? `${placeOf(op.on)}/operations/${name}`
    : `${op.appName ? `/applications/${op.appName}` : ''}/operations/${op.env || noEnvironment}/${name}`;

// points are what the screens call each point in a cluster's life.
export const points: Record<Point, string> = {
  join: 'When It Joins',
  beforeUpdate: 'Before an Update',
  afterUpdate: 'After an Update',
  beforeRemove: 'Before Removal',
};

// skippedLabel is what marks a run that was skipped.
export const skippedLabel = (op: Operation) => (op.spec.pool ? 'Skipped' : 'Hook Skipped');

// parentOf is the Operation a step of which started op, if one did.
export const parentOf = (op: Operation) =>
  op.metadata.ownerReferences?.find((o) => o.controller && o.kind === 'Operation');

// inNoEnvironment is whether op removes or upgrades what is in none: only an application is in one, with its components.
export const inNoEnvironment = ({ spec }: Pick<Operation, 'spec'>) =>
  !!spec.upgrade || (!!spec.removal && !['Application', 'Component'].includes(spec.target?.kind || ''));

// environmentOf is the environment an Operation is for, where that is known.
export const environmentOf = (op: Operation) => (op.sharedNamespace || !op.env ? '-' : op.env);

// workflowState is how one cluster's workflow stands, in the words state uses.
export function workflowState(op: Operation, w: OperationWorkflow): { tone: Tone; label: string } {
  if (['succeeded', 'failed', 'terminated'].includes(w.status)) {
    return w.status === 'terminated' ? { tone: 'neutral', label: 'Cancelled' } : stepStatus({ phase: w.status });
  }
  if (op.status.phase === 'Suspended') {
    return state(op);
  }
  if (w.suspend || w.status === 'suspending') {
    return { tone: 'suspended', label: 'Suspended' };
  }
  const started = w.status || (op.status.starting?.some((s) => s.cluster === w.cluster) && 'running');
  return started ? stepStatus({ phase: started }) : { tone: 'neutral', label: 'Not Started' };
}

// removeStep is the type of the step in which a removal lets its target go.
const removeStep = 'remove-target';

// upgradeStep is the type of the step in which an addon, or a Tenant's blueprint, moves to its new version.
const upgradeStep = 'upgrade-target';

// moveStep is the type of the step in which a migration applies the new type.
const moveStep = 'migrate-component';

// changeSteps are the types of the steps that make the change a hook is for, which goes ahead when the run is skipped.
const changeSteps = [removeStep, upgradeStep, moveStep];

// targetName is what people call what op runs on, or the part of it that op migrates or removes.
export const targetName = (op: Operation) =>
  op.spec.migration?.part || op.spec.removal?.component?.part || op.targetAlias || op.spec.target?.name || '';

const reached = (phase?: string) => !!phase && phase !== 'pending' && phase !== 'skipped';

// targetWent is whether a removal or an upgrade has let its target go, whatever came after. A step held for approval says it is
// running, and hasn't.
export const targetWent = (op: Operation) =>
  !!op.status.workflows?.some((w) =>
    w.steps.some(
      (s) => [removeStep, upgradeStep].includes(s.type) && reached(s.phase) && !isHeld(op, w.cluster, s.name)
    )
  );

// hasMoved is whether a migration has put its target on the new type, whatever came after.
export const hasMoved = (op: Operation) =>
  !!op.status.workflows?.some((w) => w.steps.some((s) => s.type === moveStep && s.phase === 'succeeded'));

// notDone are the titles of the steps that have not succeeded, with the clusters where that is only some of them. A step that
// its own condition left out is not among them, unless the run had failed or stopped by then.
export function notDone(op: Operation): string[] {
  const clusters = op.spec.clusters;
  return templateSteps(op)
    .filter((step) => !changeSteps.includes(step.type))
    .flatMap((step) => {
      const without = clusters.filter((cluster) => {
        const steps = op.status.workflows?.find((w) => w.cluster === cluster)?.steps || [];
        const at = steps.findIndex((s) => s.name === step.name);
        const phase = steps[at]?.phase;
        const leftOut = phase === 'skipped' && !!step.if && !steps.slice(0, at).some((s) => s.phase === 'failed');
        return phase !== 'succeeded' && !leftOut;
      });
      const title = step.meta?.alias || step.name;
      return without.length === 0
        ? []
        : [without.length < clusters.length ? `${title} (${without.join(', ')})` : title];
    });
}
```

## Setting up a template's access

A template that names an account and lists what it needs (`runAs.requires`) can be run only where the account has that. Where it hasn't, the run dialog offers to give it: an Application, made and deployed **as the person**, with a component that holds the ServiceAccount's Role and binding. The person sees every rule first. Somebody who may not grant it gets the YAML for somebody who may. `revision` is a hash of what was shown, and a grant is refused (33006) if it has changed since.

```go
// pkg/server/domain/service/operation_access.go
// access works out the access and does something with it, as the person. KubeVela writes the Application's status at any time,
// so both are done again where one of those writes came between.
func (o *operationServiceImpl) access(ctx context.Context, app *model.Application, envName, id, component string,
	do func(context.Context, *accessGrant, *apisv1.OperationAccess) error) (told *apisv1.OperationAccess, err error) {
	err = retry.RetryOnConflict(retry.DefaultRetry, func() error {
		found, err := o.runnable(ctx, app, envName, id, component)
		if err != nil {
			return err
		}
		account, requires, err := accountOf(found.view)
		if err != nil {
			return err
		}
		if account.Name == "" || len(requires) == 0 {
			return bcode.ErrOperationNoAccount
		}
		as := asThemselves(ctx)
		grant, err := o.accessGrant(as, account, found.env.Namespace, requires)
		if err != nil {
			return err
		}
		if told, err = grant.told(); err != nil {
			return err
		}
		return do(as, grant, told)
	})
	switch {
	case err == nil:
		return told, nil
	case apierrors.IsAlreadyExists(err), apierrors.IsConflict(err), apierrors.IsNotFound(err):
		return nil, bcode.ErrOperationAccessChanged
	case isRefusal(err):
		return nil, bcode.ErrOperationAccessRefused.SetMessage(refusalOf(err))
	}
	return nil, err
}

// accountOf is the ServiceAccount a template names, with what its steps need, or nothing where it names none.
func accountOf(view *views.OperationTemplate) (types.NamespacedName, []v2alpha1.OperationAccess, error) {
	if view.Spec.RunAs == nil {
		return types.NamespacedName{}, nil, nil
	}
	runAs := &v2alpha1.OperationRunAs{}
	if err := json.Unmarshal(view.Spec.RunAs.Raw, runAs); err != nil {
		return types.NamespacedName{}, nil, err
	}
	if runAs.ServiceAccountName == "" {
		return types.NamespacedName{}, nil, nil
	}
	return types.NamespacedName{Namespace: view.Spec.Home, Name: runAs.ServiceAccountName}, runAs.Requires, nil
}

func accessApplicationName(account string) string {
	name := "operation-access-" + account
	if len(name) <= maxApplicationName {
		return name
	}
	sum := fmt.Sprintf("-%x", sha256.Sum256([]byte(name)))[:9]
	return strings.TrimRight(name[:maxApplicationName-len(sum)], "-.") + sum
}

func (o *operationServiceImpl) accessGrant(ctx context.Context, account types.NamespacedName, namespace string, requires []v2alpha1.OperationAccess) (*accessGrant, error) {
	g := &accessGrant{account: account, namespace: namespace, requires: requires, rules: requires, added: requires}
	g.app = &v1beta1.Application{
		TypeMeta: metav1.TypeMeta{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: v1beta1.ApplicationKind},
		ObjectMeta: metav1.ObjectMeta{Namespace: account.Namespace, Name: accessApplicationName(account.Name),
			// VelaUX doesn't list what comes from within the system as one of its applications.
			Labels: map[string]string{operationAccessLabel: "true", velatypes.LabelSourceOfTruth: velatypes.FromInner}},
	}
	if err := g.compose(map[string]interface{}{"serviceAccountName": account.Name}, nil, nil); err != nil {
		return nil, err
	}
	if !actsAsPerson(ctx) {
		g.unseen, g.why = true, "VelaUX doesn't act as you on this hub, so a hub admin has to do this"
		return g, nil
	}
	if err := o.seeAccess(ctx, g); err != nil {
		if !apierrors.IsForbidden(err) {
			return nil, err
		}
		g.unseen = true
	}
	switch {
	case g.foreign:
		return g, nil
	case account.Namespace != velatypes.DefaultKubeVelaNS:
		g.why = fmt.Sprintf("The account is in %s. VelaUX only sets up those in %s", account.Namespace, velatypes.DefaultKubeVelaNS)
		return g, nil
	}
	err := g.write(ctx, o.KubeClient, client.DryRunAll)
	switch {
	case err == nil && g.unseen:
		g.why = "You may not see all that is there already, so a hub admin has to do this"
	case err == nil:
	case isRefusal(err) && strings.Contains(err.Error(), "denied the request: "):
		g.why = refusalOf(err)
	case apierrors.IsForbidden(err):
		g.why = fmt.Sprintf("You may not change Applications in %s", account.Namespace)
	case apierrors.IsAlreadyExists(err) && g.unseen:
		g.why = "You may not see all that is there already, so a hub admin has to do this"
	case isRefusal(err):
		g.why = refusalOf(err)
	default:
		return nil, err
	}
	return g, nil
}

// seeAccess works out what is there already, which it says nothing of where the person may not see it.
func (o *operationServiceImpl) seeAccess(ctx context.Context, g *accessGrant) error {
	was := &v1beta1.Application{}
	err := o.KubeClient.Get(ctx, client.ObjectKeyFromObject(g.app), was)
	if client.IgnoreNotFound(err) != nil {
		return err
	}
	if err == nil {
		if why := foreignApplication(was, g.account.Name); why != "" {
			g.leave(fmt.Sprintf("The Application %s/%s %s", was.Namespace, was.Name, why))
		} else if err := g.extend(was); err != nil {
			return err
		}
	}
	role := "operation-" + g.account.Name
	for _, one := range []struct {
		kind, namespace, name string
		obj                   client.Object
	}{
		{"ServiceAccount", g.account.Namespace, g.account.Name, &corev1.ServiceAccount{}},
		{"Role", g.namespace, role, &rbacv1.Role{}},
		{"RoleBinding", g.namespace, role, &rbacv1.RoleBinding{}},
	} {
		err := o.KubeClient.Get(ctx, types.NamespacedName{Namespace: one.namespace, Name: one.name}, one.obj)
		if apierrors.IsNotFound(err) {
			g.noAccount = g.noAccount || one.kind == "ServiceAccount"
			continue
		}
		if err != nil {
			return err
		}
		if !ownedBy(one.obj, g.app) {
			g.leave(fmt.Sprintf("The %s %s/%s is there already, and VelaUX didn't make it", one.kind, one.namespace, one.name))
		}
	}
	return nil
}

// foreignApplication is why app isn't VelaUX's to change, or empty where it is.
func foreignApplication(app *v1beta1.Application, account string) string {
	labels, annotations := app.Labels, app.Annotations
	for _, by := range []struct{ mark, tool string }{
		{labels["kustomize.toolkit.fluxcd.io/name"], "Flux"},
		{labels["helm.toolkit.fluxcd.io/name"], "Flux"},
		{labels["argocd.argoproj.io/instance"], "Argo CD"},
		{annotations["argocd.argoproj.io/tracking-id"], "Argo CD"},
		{annotations["meta.helm.sh/release-name"], "Helm"},
		{labels["app.kubernetes.io/instance"], "another tool"},
		{labels["app.kubernetes.io/managed-by"], "another tool"},
		{labels[oam.LabelAppName], "another Application"},
	} {
		if by.mark != "" {
			return fmt.Sprintf("is managed by %s, so change it there", by.tool)
		}
	}
	switch {
	case len(app.OwnerReferences) > 0:
		return "belongs to something else"
	case labels[operationAccessLabel] != "true":
		return "is there already, and VelaUX didn't make it"
	case !app.DeletionTimestamp.IsZero():
		return "is being deleted"
	}
	if len(app.Spec.Components) == 1 && app.Spec.Components[0].Type == operationPermissions && len(app.Spec.Policies) == 0 && app.Spec.Workflow == nil {
		if p, err := permissionsOf(app); err == nil && p.ServiceAccountName == account {
			return ""
		}
	}
	return "has been changed by hand"
}

// extend has the grant change was rather than make an Application.
func (g *accessGrant) extend(was *v1beta1.Application) error {
	has, err := permissionsOf(was)
	if err != nil {
		return err
	}
	properties := map[string]interface{}{}
	if raw := was.Spec.Components[0].Properties; raw != nil {
		if err := json.Unmarshal(raw.Raw, &properties); err != nil {
			return err
		}
	}
	g.was, g.app = was, was.DeepCopy()
	return g.compose(properties, has.Namespaces, has.Rules)
}

// compose sets the Application's one component to properties, with the namespace and what is needed there added to those it
// has.
func (g *accessGrant) compose(properties map[string]interface{}, namespaces []string, rules []v2alpha1.OperationAccess) error {
	g.added = nil
	for _, r := range g.requires {
		if !covered(r, rules) {
			g.added = append(g.added, r)
		}
	}
	g.rules = append(slices.Clone(rules), g.added...)
	g.alsoIn = slices.DeleteFunc(slices.Clone(namespaces), func(ns string) bool { return ns == g.namespace })
	g.given = len(g.added) == 0 && slices.Contains(namespaces, g.namespace)
	if !slices.Contains(namespaces, g.namespace) {
		namespaces = append(slices.Clone(namespaces), g.namespace)
	}
	properties["namespaces"], properties["rules"] = namespaces, g.rules
	raw, err := json.Marshal(properties)
	if err != nil {
		return err
	}
	if len(g.app.Spec.Components) == 0 {
		g.app.Spec.Components = []common.ApplicationComponent{{Name: "account", Type: operationPermissions}}
	}
	g.app.Spec.Components[0].Properties = &runtime.RawExtension{Raw: raw}
	return nil
}

// covered is whether rules already allow all that r does.
func covered(r v2alpha1.OperationAccess, rules []v2alpha1.OperationAccess) bool {
	has := func(of []string, one string) bool { return slices.Contains(of, one) || slices.Contains(of, "*") }
	names := r.ResourceNames
	if len(names) == 0 {
		names = []string{""}
	}
	for _, group := range r.APIGroups {
		for _, resource := range r.Resources {
			for _, verb := range r.Verbs {
				for _, name := range names {
					if !slices.ContainsFunc(rules, func(a v2alpha1.OperationAccess) bool {
						return has(a.APIGroups, group) && has(a.Resources, resource) && has(a.Verbs, verb) &&
							(len(a.ResourceNames) == 0 || (name != "" && slices.Contains(a.ResourceNames, name)))
					}) {
						return false
					}
				}
			}
		}
	}
	return true
}

// write makes the change, as whoever ctx acts as. One to an Application that has changed since it was read is refused.
func (g *accessGrant) write(ctx context.Context, cli client.Client, opts ...client.PatchOption) error {
	app := g.app.DeepCopy()
	if g.was != nil {
		return cli.Patch(ctx, app, client.MergeFromWithOptions(g.was, client.MergeFromWithOptimisticLock{}), opts...)
	}
	create := make([]client.CreateOption, 0, len(opts))
	for _, opt := range opts {
		o, ok := opt.(client.CreateOption)
		if !ok {
			return errors.New("not an option to create with")
		}
		create = append(create, o)
	}
	return cli.Create(ctx, app, create...)
}

// told is the grant as the person is shown it.
func (g *accessGrant) told() (*apisv1.OperationAccess, error) {
	out := &apisv1.OperationAccess{Account: g.account.String(), Namespace: g.namespace, Application: g.app.Namespace + "/" + g.app.Name,
		Rules: g.rules, Added: g.added, AlsoIn: g.alsoIn, MayGrant: g.why == "", Why: g.why}
	var err error
	if g.foreign {
		// The Application would be refused what somebody else made, so this adds to it and changes none of it.
		out.Application, out.Rules, out.Added, out.AlsoIn = "", g.requires, nil, nil
		out.YAML, err = g.bindingYAML()
	} else {
		out.YAML, err = g.applicationYAML()
		if g.was != nil && g.given {
			out.State, out.Message = accessState(g.was)
		}
	}
	if err != nil {
		return nil, err
	}
	uid := ""
	if g.was != nil {
		uid = string(g.was.UID)
	}
	out.Revision = fmt.Sprintf("%x", sha256.Sum256([]byte(uid+"\n"+out.YAML)))
	return out, nil
}

// accessState is how far KubeVela has got with app as it now is.
func accessState(app *v1beta1.Application) (apisv1.OperationAccessState, string) {
	if app.Status.ObservedGeneration != app.Generation {
		return apisv1.OperationAccessApplying, ""
	}
	switch app.Status.Phase { //nolint:exhaustive // any other is on its way to one of these
	case common.ApplicationRunning:
		return apisv1.OperationAccessReady, ""
	case common.ApplicationWorkflowFailed, common.ApplicationWorkflowTerminated:
		message := ""
		if w := app.Status.Workflow; w != nil {
			message = w.Message
			for _, s := range w.Steps {
				if s.Message != "" {
					message = s.Message
				}
			}
		}
		return apisv1.OperationAccessFailed, message
	}
	return apisv1.OperationAccessApplying, ""
}
```

## What waits, on the page of what is held

Two pages say that something waits, and both draw it with `Card`, from `held.tsx`: a title, how long, a line or two, and buttons.

**On the run's own page**, one card is above the steps, for what the run needs from somebody now. `holding` picks it, and the order is what matters:

```tsx
// packages/velaux-ui/src/pages/Operations/held.tsx
// holding is the card for what op needs from somebody now, or undefined while it goes on by itself or is over and fine.
export function holding(op: Operation): React.ComponentType<Props> | undefined {
  const s = op.status;
  if (isOver(op) && s.skipped) {
    return Skipped;
  }
  // One that was cancelled still holds the change it is for.
  const cancelled = s.phase === 'Cancelled';
  if (op.spec.removal && (s.phase === 'Failed' || (cancelled && !targetWent(op)))) {
    return Unremoved;
  }
  if (op.spec.upgrade && (s.phase === 'Failed' || (cancelled && !op.dropped && !targetWent(op)))) {
    return Unupgraded;
  }
  if (s.phase === 'Failed' || (cancelled && (op.spec.migration || op.spec.pool) && !op.dropped)) {
    return Failed;
  }
  if (isOver(op)) {
    return undefined;
  }
  if (cutOff(op).length) {
    return Interrupted;
  }
  if (s.phase === 'Suspended' && s.startsAt) {
    return Countdown;
  }
  if (s.approval?.waitingFor?.length) {
    return Approval;
  }
  if (s.phase === 'Suspended') {
    return begun(op) ? Suspended : Ready;
  }
  return !s.phase || s.phase === 'Pending' ? Pending : undefined;
}
```

| Card | Buttons |
|---|---|
| `Unremoved`, `Unupgraded` | Restart, Skip |
| `Failed`, for a migration, a pool's Operation or any other run | Restart, Skip where it is for a change, and for a migration a link, Go Back to the Old Type |
| `Interrupted` | Run the Step Again, Terminate |
| `Countdown` | Cancel, Start Now |
| `Approval` | Approve and Terminate, or why this person may not approve |
| `Ready`, `Suspended`, `Pending` | as in the table above |
| `Skipped` | none. It says who, and that the steps that did not run were not done |

**On the page of what is held**, a Tenant, a project, an addon, an Application or a cluster, the card goes by `state` in [the body](#bodies), and not by the run, which the person may not be able to read:

| `state` | Says | Offers |
|---|---|---|
| `Waiting` | `reason`, and that everything still works as before | Open Operation, with `canOpen` |
| `Running` | the same, until its Operation lets it go | the same |
| `Failed` | that it goes once the Operation succeeds or is skipped | Open Operation. Without `canOpen` but with `canRestart`, Restart. An addon's upgrade has Cancel Upgrade as well |
| `Going` (a removal only) | that it is going | nothing |

```ts
// packages/velaux-ui/src/pages/TenantSettings/Removal.tsx
// nextStep is what somebody can do about a removal or an upgrade whose Operation failed.
export const nextStep = (r: Pick<Removal, 'canOpen' | 'canRestart' | 'restartRefused'>) => {
  if (r.canOpen) {
    return 'Restart or skip its Operation.';
  }
  if (r.restartRefused) {
    return 'It could not be restarted. Ask a hub admin.';
  }
  return r.canRestart ? 'Restart it, or ask a hub admin.' : 'Ask a hub admin.';
};
```

A component that leaves a cluster is the exception: its card is on the Application's page, where the person can read the run, so Restart and Skip are on it.

**Skip asks first.** The dialog says what happens now (*orders is removed now, without the steps that have not succeeded:*), lists those steps (`notDone`), and has a box to tick. What has been let go (`targetWent`) can't be skipped any more. A migration whose component has moved (`hasMoved`) still can, and the component stays on its new type.

## Files

| File in `packages/velaux-ui/src/pages/Operations/` | Has |
|---|---|
| `index.tsx`, `list.tsx`, `listed.tsx`, `fold.ts` | the lists. `fold.ts` puts a run's children under it |
| `run.tsx`, `drawer.tsx`, `access.tsx`, `offers.ts` | choosing a template, its form, giving its account access |
| `detail.tsx`, `state.tsx`, `steps.tsx`, `graph.tsx`, `logs.tsx` | one run |
| `actions.tsx`, `acting.tsx`, `restart.tsx`, `restarts.ts`, `skip.tsx` | acting on it |
| `held.tsx` | `Card`, and what a run needs from somebody now |
| `migration.tsx`, `migrations.ts`, `pauses.tsx` | on an Application's page: a component changing type, and what a run has it leave alone |
| `model.ts`, `types.ts`, `place.ts` | the rules with no React in them, and where a run's page is |

Its tests, all of which run with no hub: `_test/` beside them, `pkg/server/domain/service/operation*_test.go`, `*removal*_test.go` and `addon_upgrade*_test.go`. [Tests](tests.md#in-velaux) has them by name.
