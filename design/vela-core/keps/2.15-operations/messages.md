# KEP-2.15 messages

What a person is told, word for word, by file. It is what the prototype says at commit `65df55234` of `feat/cluster-operations`, taken from its code: refusals, warnings, conditions and what a run says of itself. `%s` and its like are filled in as it is written. [Building it](implementation.md) says when each comes up.

The rules they keep to: say what is wrong and then what to do about it; name the object, with its kind; say nothing of the target to somebody who may not see it; and where a program has to tell cases apart, give it a [cause](implementation.md#conditions-and-reasons) rather than have it read the words.

**`pkg/oam/operation/ask.go`**

```text
%s may not operate on cluster %s for %s
read Application %s, which it migrates a component of: %w
```

**`pkg/oam/operation/cluster.go`**

```text
no SpokeCluster %s in %s%w
read SpokeCluster %s: %w
invalid clusterSelector: %w
```

**`pkg/oam/operation/clusters.go`**

```text
it is in more than one namespace of cluster %s (%s), and an Operation runs against one
find where application %s is dispatched: %w
invalid operation template clusterSelector: %w
cluster %s: %w
```

**`pkg/oam/operation/conditions.go`**

```text
"it is not CUE: " + err.Error()
there is no step %q
a step's status has no %q
the step has no input from %q
the template has no parameter %q
it is a %s, and has to be true or false
```

**`pkg/oam/operation/definitions.go`**

```text
the Operation above did not keep DefinitionRevision %s when it started
%s type %s: %w
keep the definitions: %w
read status.definitions: %w
```

**`pkg/oam/operation/dispatch.go`**

```text
onChildFailure is continue, failFast or {threshold: <n>}, not %s
onChildFailure: threshold must be 0 or more, not %d
"cannot be read: " + err.Error()
"cannot dispatch: " + fmt.Sprintf(format, args...)
a template of scope None has no components to dispatch to
a cluster has no components of its own to dispatch to
a removal or an upgrade is of no component, and has none to dispatch to
template must be written in the step, since its author is asked about it
template must be written out, not come from an expression, since its author is asked about it
selector needs a componentType or matchLabels
onMissing is Fail or Skip, not %q
%s is both in parameters and in inheritParameters
inheritParameters: this template declares no parameter %s
dispatches OperationTemplate %s, and there is none in %s
step %s: read OperationTemplate %s: %w
dispatches OperationTemplate %s, whose scope is %s: only one of scope Component can be dispatched
dispatches OperationTemplate %s, a hook, which only KubeVela starts
dispatches one template too many: at most %d can be reached from one
dispatches OperationTemplate %s, which the Operation above did not take when it started
read status.resolved.parameters: %w
write the parameters: %w
```

**`pkg/oam/operation/hold.go`**

```text
the Operation %s/%s has the name of the one that removes it, and is another: delete it
OperationTemplate %s holds the removal, and its Operation cannot be created: %w
the Operation %s/%s has the name of the one that upgrades it, and is another: delete it
OperationTemplate %s holds the upgrade, and its Operation cannot be created: %w
"waits for Operation " + name + " to run again"
Operation %s did not succeed, and KubeVela could not restart it: a hub admin has to restart or skip it
Operation %s did not succeed: restart it, or skip it to go on without it
"waits for Operation " + name
```

**`pkg/oam/operation/hook.go`**

```text
"a migration needs a " + MigrateStepType + " step, or the component would never move"
"a component moves once: there is a " + MigrateStepType + " step already"
"a removal needs a " + RemoveStepType + " step, which says when the target goes"
"it goes once: there is a " + RemoveStepType + " step already"
"an upgrade needs an " + UpgradeStepType + " step, which says when the new version is rolled out"
"it is rolled out once: there is an " + UpgradeStepType + " step already"
it names one change: give migrate, remove or upgrade
"a hook is the platform's: it is found in " + oam.SystemDefinitionNamespace + " only"
whoever waits long enough would go on without the approval the template asks for
the change says where it runs: a migration in every cluster the component is in, and a removal or an upgrade in the hub
nobody invokes it: KubeVela runs it for the change
"nobody gives it its parameters, so each needs a default: " + err.Error()
step.typ + " is for a template with attach.hook." + step.field
```

**`pkg/oam/operation/identity.go`**

```text
the namespace's project could not be read
serviceAccountName is not used here: the OperationsRunAsInvoker feature gate runs every Operation as its invoker
serviceAccountName does not go with mode Invoker
mode Invoker needs the AuthenticateOperation feature gate
the Operation names no invoker to run as
the template names no runAs.serviceAccountName, and no --default-operation-service-account is configured (operations.defaultServiceAccount in the chart)
comes to %d combinations of verb, group, resource and name, over the limit of %d
```

**`pkg/oam/operation/leaving.go`**

```text
"a component of type " + strings.Join(types, " or ")
list the Operations in %s: %w
"component " + p.Component + " is about to leave"
the Operation %s/%s has the name of the one that removes it, and is another: delete it
OperationTemplate %s holds the removal, and its Operation cannot be created: %w
find where Application %s is dispatched: %w
look for %s in cluster %s: %w
%s is no longer to be removed from cluster %s: Application %s has it there again
```

**`pkg/oam/operation/migration.go`**

```text
it is a component type without a version: gcp-storage/v1/bucket for a crate's, or a name such as webservice
writtenOut + "; only the line may be a pattern, as in aws-storage/v[1-2]/bucket"
%s matches no line, which is written as v1, v1beta1 or v1alpha1
it is the type the component has already
it is for scope Component
attach.hook.migrate names the definition itself
more than one OperationTemplate in %s migrates %s to %s: %s
list OperationTemplates in %s: %w
find what Application %s has recorded of its parts: %w
%s is no longer to be migrated to %s
part + " is no longer to be removed"
get the ApplicationRevision that is rolled out: %w
read ApplicationRevision %s: %w
has no such component
%s is no longer to be migrated to %s: Application %s %s
```

**`pkg/oam/operation/parameters.go`**

```text
parameters are not an object: %w
the template takes no parameters, but was given %s
parameters.cue does not compile: %w
parameters.cue declares no parameter block
parameters.cue must declare parameter as a struct
empty disjunction
%s is not allowed: it takes %v
```

**`pkg/oam/operation/removal.go`**

```text
an Application it matches
a cluster it matches
a template of scope %s runs when one is removed or upgraded: give attach.hook.remove or attach.hook.upgrade
a template of scope %s runs when one is removed: give attach.hook.remove
attach.hook.remove is for scope Component, Application, Cluster, Tenant, Project or Addon
it is for scope Addon
say which addon's removal it is
a removal runs in no project, so it has none to run as
say which types it is for: one for every type would hold every component
"the Application, or all of it that is to go, is gone after the " + RemoveStepType + " step, and has no components to dispatch to"
OperationTemplate %s: %w
more than one OperationTemplate in %s is for the removal of %s: %s
list OperationTemplates in %s: %w
list the Operations in %s: %w
```

**`pkg/oam/operation/repeat.go`**

```text
step type %s: DefinitionRevision %s/%s, which it started with, is gone
source type %s
```

**`pkg/oam/operation/selector.go`**

```text
invalid operation template selector: %w
application %q does not match operation template's selector
application %q does not have annotation %s=%q the operation template asks for
application %q is missing required component type %q
```

**`pkg/oam/operation/target.go`**

```text
spec.target must be omitted for attach.scope %q
spec.target is required for attach.scope %q
operation template is %q-scoped, cannot be invoked against a target of kind %q
component %q not found in application %q%w
operation template does not allow component type %q (allowed: %v)
```

**`pkg/oam/operation/types.go`**

```text
"a component can't change from %s to %s, as no migration covers it. Put it back to %s, or have an OperationTemplate in %s " + "with attach.hook.migrate from %s to %s"
find which definition type %s is: %w
find what Application %s has dispatched: %w
list the revisions of Application %s: %w
read ApplicationRevision %s: %w
```

**`pkg/oam/operation/upgrade.go`**

```text
say which addon's upgrade it is
say which blueprint's upgrade it is
attach.hook.upgrade is for scope Addon, Tenant or Cluster
it is for scope Addon
it is for scope Tenant or Cluster
an upgrade runs in no project, so it has none to run as
not a constraint on versions such as ">=1.4.0, <2.0.0": %w
%s has version %q, which cannot be compared: %w
%s moves to version %q, which cannot be compared: %w
list OperationTemplates in %s: %w
OperationTemplate %s: %w
more than one OperationTemplate in %s is for the upgrade of %s from %s to %s: %s
list the revisions of Application %s: %w
list the Operations of %s: %w
end Operation %s, which is no longer wanted: %w
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/approval.go`**

```text
waiting for %d %s
not run yet, as its start could not be recorded: %s
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/controls.go`**

```text
the Operation runs against no Application
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/dispatch.go`**

```text
an Operation without a target has no components to dispatch to
no dispatch-operations step of OperationTemplate %s named OperationTemplate %s when the Operation started
no component of Application %s %s%s %s
missing + ": nothing to do"
%d must succeed, and there are only %d to start
start Operation %s: %w
not started before the step's timeout
c.Name + " (not started)"
waiting for %d of %d Operations: %s
%d of %d Operations succeeded
%s, and %d must
was cancelled
Application %s is gone, and has no components to dispatch to
cluster %s: %w
component %s: %w
read component %s: %w
"not run again: " + why
to be run again
not started: there is another Operation of that name
"not started: " + err.Error()
deleted before it was over
list the Operations it started: %w
not started, since its step was over
not run again, since its step was over
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/generator.go`**

```text
application %q is another than the one that was deleted%w
target application %q is not there%w
get target application %q
get ApplicationRevision %q, which has the component as it was
parse ApplicationRevision %q
parse application %q
create app handler for target application
prepare current app revision for target application
resolve operation template %q
read the Operation that dispatched it
the Operation that dispatched it is gone
Operation %s did not take OperationTemplate %s when it started
read status.resolved.parameters
%s is no longer to be migrated to %s
%s is no longer to be removed
find what component %s is in cluster %s
read component %s
read the properties of component %s
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/hook.go`**

```text
did not succeed within %s
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/lease.go`**

```text
release the target: %w
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/migration.go`**

```text
the Operation migrates no component
%s to be applied as %s
"waits for " + what + " and healthy: " + at.Message
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/operation_controller.go`**

```text
start reconcile operation
end reconcile operation
get operation
the Operation names no invoker, so it was created while KubeVela's webhook was not asked, and nobody checked it
the Operation names no clusters, so it was created while KubeVela's webhook was not asked, and nobody checked where it may run
waiting for operation %s, which has the same target
%w in cluster %s
starts at %s: terminate it to cancel, or resume it to start now
not run, since the cluster is disconnected
run operation
end the Operations of steps that are over
look for disconnected clusters
execute operation workflow
%s %s is not in cluster %s any more
"not run, since it failed in " + cluster
step %s failed
step %s failed: %s
succeeded in 
component %s: %w
waiting to be resumed before its first step
deleted before it was over
operation failed before workflow execution
--default-operation-ttl-seconds must be >= 0, got %d
make the client that Operations' steps act through: %w
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/reach.go`**

```text
--access-mode=enforce would refuse an Operation's step
the Operation names no invoker
%s may not operate on Application %s in %s
%s may not run OperationTemplate %s/%s for %s
nobody can be asked about a %s
nobody started it, so it may not reach cluster %s, which what it changes is not in
nobody started it, so it may not operate on Application %s, which it does not change
nobody started it, so it may not run OperationTemplate %s/%s, which its own does not dispatch
read the Operation that dispatched it: %w
the Operation that dispatched it is not there
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/removal.go`**

```text
the Operation removes nothing
look for %s %s: %w
waits for %s %s to go
look for Application %s: %w
waits for %s to go from cluster %s: %s is still there
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/request.go`**

```text
KubeVela stopped while %s ran, and cannot tell whether it finished: look, then resume to run it again, or terminate
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/session.go`**

```text
find whether the session the Operation was started from is open
start a new Operation
the session of role %s%s has ended, so it was not run: assume the role again and %s
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/sources.go`**

```text
source type %s
read the properties of source %s
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/start.go`**

```text
record the parameters
find who the steps run as
status.definitions does not hold DefinitionRevision %s/%s, which the Operation started with
the Operation started as %s and would go on as %s: KubeVela's settings or the namespace's project changed
read the namespace's project
find who the steps run as in other clusters
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/upgrade.go`**

```text
the Operation upgrades nothing
look for addon %s: %w
addon %s is being removed, or was
addon %s is to be at version %s now, not %s
waits for version %s of addon %s to be rolled out: its Application is %s
look for Tenant %s: %w
Tenant %s is being removed, or was
Tenant %s follows blueprint %s no more
waits for Tenant %s to move to version %s of blueprint %s
Tenant %s is on %s now, not on version %s
waits for version %s of blueprint %s to be set up for Tenant %s%s
look for cluster %s: %w
cluster %s is being removed, or was
cluster %s is on blueprint %s no more
cluster %s is not to be on version %s now
waits for cluster %s to be sent version %s of blueprint %s
waits for version %s of blueprint %s to be healthy on cluster %s%s
```

**`pkg/controller/core.oam.dev/v2alpha1/operation/writestatus.go`**

```text
the Operation runs against no Application to write status on
```

**`pkg/workflow/operation/approval.go`**

```text
operation %s does not wait for approval
an approval is for the whole run, so it names no step
operation %s waited for approval until %s, and is over
operation %s does not say who created it, so nobody may approve it
nobody can be named for %s, so its approval does not count: assume the role again
migrates the component whose type was changed by
migrates a part of the component that was last changed by
was created by
was restarted by
operation %s %s %s, and nobody can be named for that, so nobody may approve it: create it again
operation %s %s %s, so somebody else must approve it
operation %s %s
%s has approved operation %s already, and it needs %d people
"is for the move to version " + up.To + " by"
removes what nobody is on record for deleting, so nobody may approve it until somebody who can be named deletes that again
removes what was removed by
did + " " + by.User + ", and nobody can be named for that, so nobody may approve it until somebody who can be named " + does + " again"
did + " " + who + ", so somebody else must approve it"
not approved by %s
```

**`pkg/workflow/operation/controls.go`**

```text
step is given, and %s takes no step
revision is given and the action is %s: only rollback takes a revision
"the workflow of Application " + app.Name
of + " is starting already"
there is no action %q
the Application %s has no workflow yet
of + " is over already"
%s was terminated: restart it instead
step %s of the workflow of Application %s
the workflow of Application %s has no step %s that has started
of + " is suspended already"
%s is not running: it is %s
%s has not started
of + " is not suspended: it has gone on already"
```

**`pkg/workflow/operation/operation.go`**

```text
the workflow in application is not running
Successfully suspend workflow: %s

step can not be empty
can not suspend a terminated workflow
Successfully suspend workflow %s from step %s 

can not find step %s
can not resume a terminated workflow
workflow %s is not suspended.

Successfully resume workflow: %s

Successfully resume workflow %s from step %s 

Successfully rollback workflow to the latest revision: %s

failed to extract revision number from revision %s
failed to list resource trackers for application %s/%s
cannot find resource tracker for previous revision %s, unable to rollback
previous revision %s is being recycled, unable to rollback
Find succeeded application revision %s (PublishVersion: %s) to rollback.

failed to rollback application spec to revision %s (PublishVersion: %s)
Application spec rollback successfully.

failed to rollback application status to revision %s (PublishVersion: %s)
Application status rollback successfully.

failed to update application generation in resource tracker
failed to resume application to restart
Successfully rollback app.

failed to clean up outdated revisions
Application outdated revision cleaned up.

Successfully restart workflow: %s

failed to parse appfile: %w
Successfully restart workflow %s from step %s

Successfully terminate workflow: %s

```

**`pkg/workflow/operation/operation_v2alpha1.go`**

```text
force applies to a restart only
failedOnly applies to a restart only
refreshInputs applies to a restart only
only applies to a restart only
only runs one step again, so it takes a step
only and failedOnly do not go together
only a restart may name a cluster: a %s is for the whole run
operation %s does not run in cluster %s
operation %s is %s: one cluster is restarted once the run is over
operation %s is already %s
a terminate ends the whole run, so it names no step
operation %s is %s, and only a Running one can be suspended
operation %s is %s, and only a Suspended one can be resumed
operation %s goes on as a whole after KubeVela stopped during a step, so a resume names no step
operation %s waits for approval, not to be resumed
operation %s was skipped, and what waited for it has gone on
operation %s has migrated %s to %s, and the type it had is gone
operation %s has Succeeded, and pool %s has gone on
operation %s has removed %s %s
operation %s has upgraded %s %s to %s
operation %s is %s: terminate or suspend it before restarting it
unknown action %q
nothing waits for operation %s
a skip is of the whole run, so it names no step
operation %s has Succeeded, and what waited for it has gone on
operation %s was skipped already
operation %s has run no step %s%s
operation %s cannot run step %s alone%s: %s. Restart from it instead
operation %s started no other Operation%s that did not succeed
operation %s started %s, not over yet: terminate it, or wait, before restarting it
"it has Succeeded in " + strings.Join(done, ", ")
it has Succeeded
this runs %s again, and no definition says that is safe (idempotent: true)
"no definition says step " + ref.Step + " is safe to run again"
restarting operation %s needs force: %s
 has not finished
 was skipped when it failed
operation %q has not started a workflow yet
step %s is not running
step %s is not suspended
operation %q has not resolved a template yet
step %s not found
```

**`pkg/workflow/operation/review.go`**

```text
the hub did not say what may be asked of an Operation
```

**`pkg/workflow/operation/rollback_plan.go`**

```text
can not rollback a running workflow
the latest revision is not set: %s
failed to get the latest revision: %w
the latest revision %s: %w
failed to list revisions for application %s/%s
failed to find previous succeeded revision for application %s/%s
cannot roll back to revision %s
nothing to roll back
Application %s has no revision %s
Application %s is what revision %s has already
failed to get revision %s
```

**`pkg/workflow/operation/status.go`**

```text
patch is not an object: %s
merge patch: %w
status.operationStatus of Application %s would take %d bytes, and may take %d
```

**`pkg/workflow/operation/trigger.go`**

```text
the workflow has not run yet
%s is not a workflow action
```

**`pkg/webhook/core.oam.dev/v2alpha1/operation/child.go`**

```text
metadata: Forbidden: only KubeVela writes what says that another Operation dispatched this one
metadata.ownerReferences: Forbidden: the Operation that dispatched it is not there
Operation %s did not take OperationTemplate %s when it started
Operation %s, which this one is part of, holds it until it is over
metadata.ownerReferences: Forbidden: Operation %s is over
metadata.labels[%s]: Forbidden: it is not Operation %s's
metadata.labels[%s]: Forbidden: KubeVela's mutating webhook did not record it
metadata.labels[%s]: Forbidden: it would have %d Operations above it, and this hub allows %d (--operation-max-depth)
spec.invoker: Forbidden: it is not Operation %s's
spec.target: Forbidden: it is not in the Application Operation %s runs against
```

**`pkg/webhook/core.oam.dev/v2alpha1/operation/migration.go`**

```text
only KubeVela migrates a component, when its type changes
it is a component's, and an Application's rollout starts it
"Application " + op.Spec.Target.ApplicationName() + " does not own it"
OperationTemplate %s does not migrate %s to %s
```

**`pkg/webhook/core.oam.dev/v2alpha1/operation/mutating.go`**

```text
spec.invoker: Forbidden: KubeVela writes it from the request, which is %s's; leave it out
metadata.labels[%s]: Forbidden: KubeVela writes it from attach.scope, which is %s, not %s; leave it out
```

**`pkg/webhook/core.oam.dev/v2alpha1/operation/operation.go`**

```text
spec is immutable; create another Operation instead
spec.pool: Forbidden: one that migrates, removes, upgrades or was dispatched by another is not for a pool
OperationTemplate %s is a hook: KubeVela runs it when %s
OperationTemplate %s/%s cannot run: %s
this Operation will wait for %s, which has the same target
this Operation will wait before %s until approved by %d other than %s
this Operation may wait before %s until approved by up to %d other than %s
"--access-mode=enforce would refuse " + r.Error()
a component changes to the type it migrates to
no OperationTemplate %s in %s or %s
OperationTemplate %s/%s runs as %s, which may not in %s: %s
"it runs in cluster " + target.Name + ", its target, and in no other: leave clusters out"
no Application %s in %s
what + " runs once, in the hub, for the whole Application: leave clusters out"
what + " is not dispatched to any cluster yet"
OperationTemplate %s does not run in cluster %s: its clusterSelector is %s
the clusterSelector of OperationTemplate %s, %s, matches no cluster %s is in
KubeVela's mutating webhook did not record where it runs
%s is not in cluster %s, only in %s
this Operation does not run in %s, where %s also is: the template's clusterSelector is %s
%s may not %s OperationTemplate %s/%s: no role they hold grants %s on operationtemplates %s in %s
OperationTemplate refused, answered as not found
%s may not %s on Application %s in %s
%s may not operate on cluster %s, which Application %s is in, for %s
its step %s %s cluster %s, and %s may not operate on it for %s
it dispatches OperationTemplate %s/%s, which takes a grant of its own, and no role %s holds grants invoke on operationtemplates %s in %s
```

**`pkg/webhook/core.oam.dev/v2alpha1/operation/pool.go`**

```text
pool %s has no cluster %s
it runs on the cluster it is for, and on no other
pool %s has no such Operation at %s: KubeVela writes this, for those in the pool's spec.operations
```

**`pkg/webhook/core.oam.dev/v2alpha1/operation/removal.go`**

```text
only KubeVela writes it, when a component leaves a cluster, or an Application, a cluster, a Tenant, a Project or an addon is deleted
it is of a component, an Application, a cluster, a Tenant, a Project or an addon
it goes with a target of kind Component
it is not a part of %s
"it runs in the Application's own namespace, and what is in " + oam.SystemDefinitionNamespace + " is the platform's own"
it runs in the SpokeCluster's own namespace
"it runs in " + oam.SystemDefinitionNamespace + ", which outlives the target"
a component leaves one cluster at a time
a cluster's removal runs in that cluster
a removal runs in the hub
it goes with a target of kind Addon
it goes with a target of kind Application
it goes with a target of kind Cluster
Application %s is not there
%s %s is not being deleted
OperationTemplate %s is not for the removal of a component of type %s
OperationTemplate %s is not for the removal of %s %s
OperationTemplate %s is not for cluster %s
%s may not %s %s %s
```

**`pkg/webhook/core.oam.dev/v2alpha1/operation/status.go`**

```text
find who KubeVela is: %w
find who KubeVela is: the API server gave no name
status.request.by: Forbidden: KubeVela writes it from the request, which is %s's; leave it out
status.request.person: Forbidden: KubeVela writes who is behind a role; leave it out
status.request.invoker: Forbidden: KubeVela writes who a restarted run goes on for; leave it out
status: Forbidden: KubeVela writes it; to act on the Operation set status.request
KubeVela clears it once done
KubeVela's mutating webhook did not record who asked
KubeVela's mutating webhook did not record who is behind the role
KubeVela's mutating webhook did not record who the restarted run goes on for
KubeVela writes it, when an Operation restarts one it dispatched
%s asked to %s and KubeVela has not done it yet
%s may not %s Operation %s: no role they hold lets them
operation %s would go on as %s, which may not in %s: %s
"the Operation that dispatched " + at.Name + " is gone"
"the component because " + who + " changed its type"
m.Part + " because " + who + " changed the component it is in"
operation %s is part of %s, which migrates %s, so somebody else must approve it
operation %s is part of %s, which %s
```

**`pkg/webhook/core.oam.dev/v2alpha1/operation/template.go`**

```text
it is for scope Application
a template with runOnce runs in the hub
it is for scope Component or Application
this hub keeps no ApplicationRevisions (--optimize-disable-application-revision), which say what type a component had
OperationTemplate %s migrates the same type to the same one
OperationTemplate %s runs when %s is removed
this hub keeps no ApplicationRevisions (--optimize-disable-application-revision), which say what version an addon had
OperationTemplate %s is for some of the same upgrades of %s
OperationTemplate %s is for the removal of every %s too, so each one that is deleted is held until one of the two is gone or says which it is for
%s may not use ServiceAccount %s/%s: no role they hold grants use on it
dispatches this same template, which would never end
a template that it dispatches dispatches this one again, which would never end
dispatches OperationTemplate %s/%s, and %s may not invoke it: no role they hold grants invoke on operationtemplates %s in %s
OperationTemplate refused, answered as not found
dispatches OperationTemplate %s, and there is none in %s or %s
step %s dispatches OperationTemplate %s, which has an Irreversible step: whoever invokes this one needs operate-irreversible for it, so say so with meta.impact on the step
WorkflowStepDefinition %s does not run in Operations
%s may not use WorkflowStepDefinition %s: they cannot get it
it is inside step %s, which waits as a whole: name that
%s may not use SourceDefinition %s: they cannot get it
```

**`pkg/webhook/core.oam.dev/v2alpha1/operation/upgrade.go`**

```text
only KubeVela writes it, when an addon, or the blueprint of a Tenant or a cluster, moves to a later version
it is of an addon, a Tenant or a cluster, and nothing else happens to it
it goes with a target of kind Tenant
it goes with a target of kind Cluster
it runs in the SpokeCluster's own namespace
a cluster's upgrade runs in that cluster
"it runs in " + oam.SystemDefinitionNamespace + ", where the platform's own are"
an upgrade runs in the hub
%s is not moving to version %s
OperationTemplate %s is not for the upgrade of %s from %s to %s
OperationTemplate %s is not for cluster %s
```

**`pkg/webhook/core.oam.dev/v1beta1/clusterremoval/clusterremoval.go`**

```text
find what the removal of cluster %s waits for: %w
cluster %s/%s is held: %s. Taking its finalizer %s off would let it go at once, and no role %s holds grants skip on OperationTemplate %s/%s
"--access-mode=enforce would refuse this: " + why
```

**`pkg/webhook/core.oam.dev/v1beta1/application/held_removal.go`**

```text
find what the removal of Application %s waits for: %w
application %s/%s is held: %s. Taking its finalizer off would let it go at once, with its resources left behind, and no role %s holds grants skip on OperationTemplate %s/%s
```

**`pkg/workflow/providers/operation/operation.go`**

```text
vela/operation.#Dispatch works in a step of an Operation only
vela/operation.#Dispatch: the step has no name
vela/operation.#ControlWorkflow works in a step of an Operation only
vela/operation.#WriteStatus works in a step of an Operation only
vela/operation.#MigrateComponent works in a step of an Operation only
vela/operation.#RemoveTarget works in a step of an Operation only
vela/operation.#UpgradeTarget works in a step of an Operation only
```

**`pkg/workflow/providers/access/access.go`**

```text
vela/access works in a step of an Operation only
```

**`pkg/auth/stepuser.go`**

```text
ask whether the step may reach cluster %s: %w
start it again from a role that has it
give that account the access, or have the template run as its invoker (runAs.mode Invoker), who may assume a role that has it
the Operation acts as %s %s, without the access this step needs there: %s
```

**`pkg/auth/review.go`**

```text
could not review whether %s may %s %s %s/%s: %w
```

**`pkg/controller/core.oam.dev/v1beta1/application/removal.go`**

```text
find what the removal of Application %s waits for: %w
say what the removal of Application %s waits for: %w
read namespace %s: %w
"namespace " + app.Namespace + " is being deleted, and nothing can run in it"
"waits for Operation " + strings.Join(names, ", ") + " to be over"
```

**`pkg/controller/core.oam.dev/v1beta1/application/leaving.go`**

```text
list the Application's revisions: %w
find what the removal of %s from cluster %s waits for: %w
deleting what an Application's component had without looking for an Operation: its ApplicationRevision is gone
%s is still in cluster %s: %s
 (and %d more in status.leaving)
```

**`pkg/controller/core.oam.dev/v1beta1/application/migration.go`**

```text
list the Application's revisions: %w
find what the Application has dispatched: %w
list the Application's migrations: %w
"not applied: " + operation.NoMigration(e.from, e.to)
not applied, since what it had before may need migrating: %s
from %s to %s
"is to be migrated " + what
cannot be migrated %s: %s
waits for Operation %s, which was migrating it to %s, to end
is applied as %s, and waits for Operation %s to finish
was not migrated %s: Operation %s is %s%s. Restart it, skip it, or go back to %s
waits for Operation %s, which waits for approval, to migrate it %s
waits for Operation %s, which is Suspended (%s), to migrate it %s
waits for Operation %s to migrate it %s
it was half way from %s to %s when it was changed to %s. Go back to either and let that finish first
ApplicationRevision %q, which it was applied for, is not there to say which type it was
read ApplicationRevision %s: %w
there is an Operation %s already, which is not the migration
the workflow is done and no longer applies what %s migrates, which has yet to end
tell Operation %s how %s stands: %w
```

**`pkg/controller/core.oam.dev/v1beta1/application/pause.go`**

```text
find the Operations that run on the Application: %w
read Operation %s, which runs on the Application: %w
"left as it is until Operation " + op.Name + " is over"
%s%s is left as it is until Operation %s is over
```

**`pkg/controller/core.oam.dev/v1beta1/application/addon_upgrade.go`**

```text
find what the upgrade of addon %s waits for: %w
say what the upgrade of addon %s waits for: %w
apply the definitions of version %s of addon %s: %w
```

**`pkg/controller/tenancy/upgrade.go`**

```text
find what the upgrade of Tenant %s waits for: %w
"waits for Tenant " + p.Name + " to be upgraded first"
```

**`pkg/controller/clusterblueprint/removal.go`**

```text
find what the removal of cluster %s waits for: %w
read namespace %s: %w
"namespace " + sc.Namespace + " is being deleted, and nothing can run in it"
"deletion blocked: " + hold.Message
```

**`pkg/controller/clusterblueprint/upgrade.go`**

```text
find what the upgrade of cluster %s waits for: %w
```

**`pkg/controller/clusterrollout/operations.go`**

```text
"Operation " + hold.Operation + " did not succeed"
```

**`pkg/oam/fleet/upgrade.go`**

```text
"waits for Operation " + op.Namespace + "/" + op.Name + ", of its upgrade to " + up.From
waits for the cluster to be connected
```

**`pkg/tenancy/restart.go`**

```text
find who is asking: %w
```

**`pkg/addon/staged.go`**

```text
write down the definitions of the new version: %w
the definitions of %s are too large to keep until its upgrade goes ahead: %d bytes compressed, and a Secret holds %d
keep the definitions of %s until its upgrade goes ahead: %w
delete the definitions kept for an earlier upgrade: %w
the definitions of version %s are gone, which were kept until its upgrade went ahead: enable the addon again
read the definitions kept for the upgrade: %w
read Secret %s: %w
record the parameters of the new version: %w
delete Secret %s, which has been applied: %w
it is not what the addon was enabled with: enable the addon again
%w: Operation %s has let version %s go ahead
read what is installed from ApplicationRevision %s: %w
put addon %s back to version %s: %w
list the revisions of Application %s: %w
```

**`pkg/crate/operations.go`**

```text
%s: an OperationTemplate goes in its line's operations/ folder, such as v1/operations/
read operations dir: %w
%s is not read; operations/ does not recurse into sub-folders
decode %s: %w
%s: the line already has an operation %s
%s holds a %v; operations/ takes OperationTemplates only
operation template in %s has an empty metadata.name
operation template in %s has invalid metadata.name %q: %s
operation template in %s has metadata.name %q longer than %d characters; crate references use it as a label value
%s has placement annotation %q; an operation stays on the hub, so the annotation is ignored
```

**`pkg/crate/service/operations.go`**

```text
render crate %s: operation %s: %w
render crate %s: %w
%s again, which would never end
```

**`references/cli/operation.go`**

```text
Run operations, such as a backup or a failover, against Applications and their components.
"Run operations against Applications and their components, and follow them. An OperationTemplate says what is " + "done; an Operation is one run of it. `vela op list` says which you may run, and `vela op history` which have."
operation %q not found in namespace %q
get operation
another request took its place, see `vela operation status %s`
why + "\nRestart it all the same?"
End an Operation's run.
End an Operation's run where it stands. The Operation is Cancelled, and what its steps have done stays done.
vela operation terminate restart-abc123
failed to get k8s client
terminate operation
Approve an Operation that waits for it.
"Let an Operation go on past the steps it waits for approval of. Nobody approves an Operation they created " + "or restarted, and it takes the approve verb on its template. See what it has done and what it waits for with " + "`vela operation status`."
vela operation approve failover-abc123
approve operation
Let a change go on without the Operation it waits for.
"Let what waits for an Operation, such as a component's change of type, go on without it. A run that is not over is " + "ended first, wherever it has got to, and none of it is undone. It takes the skip verb on the template, which nobody " + "holds by default, and the Operation keeps a record of who skipped it."
vela operation skip shop-files-abc123
Operation %s is %s. Go on without it?
skip operation
Restart an Operation's workflow.
"Restart an Operation's workflow, either from the beginning or from a specific step " + "with --step. Running again what has Succeeded, or a step whose definition does not say it is idempotent, " + "needs --force. Once the run is over, --cluster restarts it in one cluster and leaves the others as they are. " + "--failed-only leaves alone those of the Operations it started that Succeeded. --step with --only runs that step and leaves the ones after it as they are. " + "The parameters stay as they were; what a source was read as stays too when restarting from a step, unless --refresh-inputs."
vela operation restart restart-abc123
vela operation restart restart-abc123 --step backup
vela operation restart restart-abc123 --cluster eu-central-1
vela operation restart nightly-abc123 --failed-only
vela operation restart restart-abc123 --step backup --only --refresh-inputs
--only needs --step, the one step to run again
restart operation
restart from this step onward, instead of the whole workflow
restart even though the Operation Succeeded or a step is not safe to run again; asks first unless --yes
restart from the first step that started Operations of which some did not succeed, or from --step, and of those only the ones that did not
run the step --step names again and no other; every other step must be over, and what follows it must not have failed with it
read the template's sources anew, instead of keeping what the run or KubeVela's cache holds of them
restart in this cluster only, instead of every cluster the Operation runs in
Resume a suspended Operation's workflow.
Resume a suspended Operation's workflow, either entirely or from a specific step with --step.
vela operation resume restart-abc123
resume operation
resume from this step, instead of the whole workflow
Suspend a running Operation's workflow.
Suspend a running Operation's workflow, either entirely or from a specific step with --step.
vela operation suspend restart-abc123
suspend operation
suspend from this step, instead of the whole workflow
Show the status of an Operation.
"Print how an Operation is getting on, cluster by cluster when it runs in several. --cluster shows the steps in one, " + "--step all there is on one step, and --tree everything at once."
"vela operation status restart-abc123\nvela operation status restart-abc123 --cluster eu-central-1\n" + "vela operation status restart-abc123 --tree"
show the steps in this cluster only
show this step only, with every pass of a loop and every Operation it started
show the clusters, their steps and the Operations those started as a tree
Target: %s %s%s

Started by: %s

Pool: %s, %s of %s

Removed by: nobody is on record
Removed by: %s

Version changed by: %s

Skipped by: %s

Skipped: it did not succeed within its template's timeout
Approvals: %d of %d

Approve by: %s

Attempt history:
```

**`references/cli/operation_run.go`**

```text
the Application to run against, or that the component is in
the component to run against, by its name in the Application
--%s must not be empty
--component %s needs --app, the Application it is in
%s runs against an Application: name it with --app, without --component
%s is not run by hand: KubeVela runs it when a Tenant is removed or its blueprint upgraded
%s is not run by hand: KubeVela runs it when a Project is removed
%s is not run by hand: KubeVela runs it when its addon is removed or upgraded
%s is not run by hand: KubeVela runs it when a cluster is deleted or its blueprint upgraded
%s runs against one cluster: name it with --%s
%s runs against nothing in particular: leave out --app and --component
%s runs against a component: name it with --app and --component
list operation templates
read what %s attaches to
List the operations you may run.
"List the operations you may run against an Application (--app), against one of its components (--app with " + "--component), on a cluster, a pool or shared infrastructure (--cluster-target, --pool, --shared), or, with none of " + "them, those that run against nothing in particular."
vela op list --app payments --component payments-db
vela op list --app payments
vela op list --pool web
vela op list
failed to get k8s client
get application %q
There is no operation you may run in %s%s.

 without a target: --app and --component list those for one
 against %s %s
list clusters
--clusters takes names split by commas, or a label selector, got %q
--clusters %s: none of the clusters %s deploys to has a label %s that you may see; give the clusters' names instead
no cluster matches --clusters %s
%s %s is in none of the clusters --clusters %s matches (%s)
read the parameters in %s
--%s takes key=value, got %q
--on-failure is %s or %s, got %q
--ttl is a whole number of seconds, no more than %d of them, got %s
the clusters to run in, as names split by commas or a label selector such as region=eu; everywhere the target is when left out
a parameter as key=value, may be repeated; keys may be nested, as in a.b=1
"the same as --" + FlagParam
"a YAML file of parameters; --" + FlagParam + " goes over what it says"
how long to keep the Operation once it is finished, such as 24h; 0 keeps it
what --ttl does to an Operation that did not succeed: Retain or Delete
give parameters with --set and --values, or with --%s and -f, not with both
strings.ToLower(string(target.Kind)) + " not dispatched there"
Run an operation, and wait for it to finish.
"Create an Operation from a template and wait for it to finish. It runs against an Application (--app), one of its " + "components (--app with --component) or nothing in particular, whichever the template is for, in every cluster its " + "target is in unless --clusters says otherwise. It can also run on a cluster itself (--cluster-target), on the clusters " + "of a pool (--pool), or for shared infrastructure (--shared). Interrupting the wait leaves it running."
"vela op run s3-backup --app payments --component payments-db --set retentionDays=90\n" + "vela op run s3-backup --app payments --component payments-db --values dr-params.yaml\n" + "vela op run s3-backup --app payments --component payments-db --clusters region=eu --ttl 24h\n" + "vela op run restart-dns --cluster-target data-eu\n" + "vela op run collect-diagnostics --pool web --clusters region=eu"
create operation
created operation %s

Print the Operation a run would create, without running it.
"Print the Operation `vela op run` would create with the same flags, as KubeVela would admit it: with the clusters it " + "would run in, and refused where the run would be. Nothing is created."
"vela op render s3-backup --app payments --component payments-db --set retentionDays=90\n" + "vela op render collect-diagnostics --pool web"
render operation
get operation
It starts at %s. To stop it before then: vela op terminate %s

operation %q waits for approval, by somebody else: vela op approve %s
operation %q is Suspended: vela op resume %s goes on with it, vela op terminate %s ends it
operation %q did not succeed: %s
```

**`references/cli/operation_place.go`**

```text
the cluster to run on
the pool to run on every cluster of; --clusters narrows them
the shared infrastructure to run for, once, on the hub
--%s and --%s can't be used together
--%s must not be empty
--%s narrows the clusters of a pool or of an Application; leave it out with --%s
failed to get k8s client
%s runs against %s of an Application, not on %s
%s does not say which clusters it is for: its template needs an attach.clusterSelector to be run on a %s
pool %s has no cluster %s
being deleted
pool %s has no clusters
--%s %s: you may not see the labels of the clusters; give their names instead
not connected yet
no cluster of pool %s matches --%s %s
not one the operation is for
there is no cluster of pool %s to run it on: %s
there is no operation you may run here
the parameters of %s can't be read
```

**`references/cli/operation_status.go`**

```text
operation %q does not run in cluster %s, only in %s
Phase: not started

operation %q has no step %s, only %s
Attempt history:
%s

```

**`references/cli/operation_history.go`**

```text
Waiting for Approval
%s and %d more
--%s must not be empty
--%s %s is not one of %s
List the Operations that have run, and those running now.
"List the Operations that have run and those running now, the newest first: against an Application and its components (--app), " + "against one component (--app with --component), on a cluster, a pool or shared infrastructure (--cluster-target, --pool, " + "--shared), or, with none of them, every one in the namespace. See one with `vela op status`."
"vela op history --app payments\nvela op history --pool web --status failed\nvela op history --status unfinished -A\n" + "vela op history --cluster-target eu-1 -o json"
-o %s is not one of table, json, yaml
failed to get k8s client: %w
 against %s %s
there is no Application %s in namespace %s
See one with: vela op status <name> -n %s
the Application whose runs to list, those of its components too
only the runs of this component of the Application
the cluster whose runs to list
the pool whose runs to list
the shared infrastructure whose runs to list
"only those that are " + strings.ToLower(strings.Join(runStatuses, ", "))
only those started by this person, role or trigger, as STARTED BY has it
--namespace and --all-namespaces can't be used together
--all-namespaces can't be used with a cluster, a pool or shared infrastructure, which are in one
Operations are not installed on this hub: install or upgrade the vela-core chart, with the CRDs under its crds/
list operations: %w
None of the %d Operations%s%s match.
No Operation has run%s%s.
```

**`references/cli/operation_logs.go`**

```text
Show the logs of a step of an Operation.
"Show the logs of a step of an Operation. A step has logs if its definition says where they are, with util.#Log. " + "--step can be left out where only one step has any. A pod's logs are followed until the step is over."
vela operation logs backup-abc123
vela operation logs backup-abc123 --step snapshot --cluster eu-central-1
failed to get k8s client
the step whose logs to show, or a pass of a loop
the cluster whose workflow has the step, where the Operation runs in several
output format for logs, support: [default, raw, json]
operation %q runs in %s: say which with --%s
operation %q has not started
read where the logs are
step %s of operation %q has not started, or there is none
step %s has no logs of its own, but the Operations it started may: %s
step %s has no logs: its definition does not say where they are
no step of operation %q has logs
several steps have logs, %s: say which with --%s
```

**`references/cli/delete.go`**

```text
application name and --all cannot be both set
failed to load application in namespace %s: %w
no application provided for deletion
no application found in namespace %s for deletion
--interactive cannot be used together with --force and --orphan
application deletion is not handled by apiserver yet
application deletion is not handled by controller yet
OperationTemplate %s runs first when application %s/%s is deleted: delete it without --interactive
Exit interactive deletion mode. You can switch to normal mode and continue with automatic deletion.

Are you sure to delete the application %s/%s
skip deleting application %s/%s

Start deleting application %s/%s

application %s/%s is not removed yet: %s
--force would delete its resources first: to go on without the Operation, skip it with vela operation skip
Application %s/%s is not removed yet: %s
To see how it goes: vela operation status -n %s

Delete application %s/%s succeeded

failed to set orphan resource finalizer to application %s/%s: %w
failed to create resource keeper to run garbage collection: %w
failed to run garbage collect: %w
failed to update app finalizer: %w
in cluster local
in cluster %s
, namespace %s
failed to get ResourceTrackers for application %s/%s: %w
No resources found for application %s/%s

Please choose which resource to delete
exit on error: %w
Error encountered while recycling %s: %s.
Do you want to skip this error?
deletion aborted
Successfully recycled resource %s

Error encountered when updating ResourceTracker %s: %s

failed to delete application %s/%s: %w
deleting application %s/%s
application %s/%s already deleted

failed to get application %s/%s: %w

		Delete applications

		Delete KubeVela applications. KubeVela application deletion is associated
		with the recycle of underlying resources. By default, the resources created
		by the KubeVela application will be deleted once it is not in use or the
		application is deleted. There is garbage-collect policy in KubeVela application
		that you can use to configure customized recycle rules.

		This command supports delete application in various modes.
		Natively, you can use it like "kubectl delete app [app-name]". 
		In the cases you only want to delete the application but leave the 
		resources there, you can use the --orphan parameter.
		In the cases the server-side controller is uninstalled, or you want to
		manually skip some errors in the deletion process (like lack privileges or
		handle cluster disconnection), you can use the --force parameter. 
	

		# Delete an application
		vela delete my-app
	
		# Delete multiple applications in a namespace
		vela delete app-1 app-2 -n example

		# Delete all applications in one namespace
		vela delete -n example --all

		# Delete application without waiting to be deleted
		vela delete my-app --wait=false

		# Delete application without confirmation
		vela delete my-app -y

		# Force delete application at client-side
		vela delete my-app -f

		# Delete application by orphaning resources and skip recycling them
		vela delete my-app --orphan

		# Delete application interactively
		vela delete my-app -i
	
Delete an application.
wait util the application is deleted completely
delete all the application under the given namespace
delete the application and orphan managed resources
force delete the application
delete the application interactively
```

**`references/cli/delete_held.go`**

```text
OperationTemplate %s runs first, and KubeVela has not started it
```

**`references/cli/addon_removal.go`**

```text
Successfully disable addon:%s
Addon %s is not removed yet: %s
To see how it goes: vela addon status %s
%s: runs OperationTemplate %s when it is removed: disable it with vela addon disable %s, or delete the template to go without it
these addons have an Operation to run first, which needs KubeVela:
  %s
```

**`references/cli/addon_upgrade.go`**

```text
Addon %s is not upgraded yet: %s
To see how it goes: vela addon status %s
```

## Parts of a composition

These are in the branch on top, `fix/composition-hub-parts` at `b4e5d7e9a`. A part's message has its path in front where the component says it.

**`pkg/controller/core.oam.dev/v1beta1/application/part_removal.go`**

```text
list the Application's revisions: %w
find what the removal of %s from cluster %s waits for: %w
waits for Operation %s, which was removing it, to end
waits for its Operation to start
read namespace %s: %w
```

**`pkg/composition/migrate.go`**

```text
can't change from %s to %s: %s
is applied as %s, which is not healthy yet
is applied as %s, which is not healthy yet: %s
was half way from %s to %s when it was changed to %s. Go back to either and let that finish first
```

**`pkg/composition/retyped.go`**

```text
put the type back in the composition, or give the new part another name
put the type back in the composition, give the new part another name, or have an OperationTemplate that migrates the one to the other
can't change from %s to %s, as what it made would be left behind: %s
```

**`pkg/controller/core.oam.dev/v1beta1/application/part_migration.go`**

```text
list the Application's revisions: %w
from %s to %s
"is to be migrated " + what + " by the next rollout"
cannot be migrated %s: %s
```
