# KEP-2.43: Building It

Everything here is **proposed**: no code exists. It fills in the [KEP](../README.md) to the point where it can be built, and names the code it starts from. That code is the [Cluster KEP](../../../kep-cluster-infrastructure.md)'s, at commit `bc007a88d` of the KubeVela branch it was built on. Where this page chooses something that the KEP leaves open, it says so.

- [Go types](#go-types)
- [The pool's controller](#the-pools-controller)
- [Placing copies](#placing-copies)
- [Who is in charge](#who-is-in-charge)
- [The switch, step by step](#the-switch-step-by-step)
- [Rendering a role](#rendering-a-role)
- [The hooks](#the-hooks)
- [Rules that are easy to get wrong](#rules-that-are-easy-to-get-wrong)
- [Messages](#messages)
- [Settings](#settings)
- [Where it goes in the code](#where-it-goes-in-the-code)
- [Other KEPs](#other-keps)
- [Tests](#tests)

## Go Types

**`apis/core.oam.dev/v1beta1/clusterpool_types.go`**, added to `ClusterPoolSpec`:

```go
// Failovers are other places the pool can run, in order of preference.
// +optional
// +listType=map
// +listMapKey=name
// +kubebuilder:validation:MaxItems=4
Failovers []ClusterPoolFailover `json:"failovers,omitempty"`
// Active is the place the pool should run in: primary, or the name of one of failovers.
// +optional
// +kubebuilder:default=primary
Active string `json:"active,omitempty"`
// FailoverAfter has the pool go to its first failover that is ready once no cluster of the active place has answered for this
// long. Unset, it never does so by itself.
// +optional
// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('1m')",message="must be 1m or longer"
FailoverAfter *metav1.Duration `json:"failoverAfter,omitempty"`
```

```go
// ClusterPoolFailover is another place a pool can run.
type ClusterPoolFailover struct {
	// Name is part of its clusters' names.
	// +kubebuilder:validation:MaxLength=20
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:XValidation:rule="self != 'primary'",message="primary is the pool's own place"
	Name string `json:"name"`
	// Replicas is how many clusters are kept ready while the pool runs elsewhere.
	// +optional
	// +kubebuilder:default=0
	// +kubebuilder:validation:Minimum=0
	Replicas int32 `json:"replicas,omitempty"`
	// Template is what differs from the pool's.
	// +optional
	Template *ClusterPoolFailoverTemplate `json:"template,omitempty"`
}

type ClusterPoolFailoverTemplate struct {
	Labels          map[string]string        `json:"labels,omitempty"`
	PlacementLabels map[string]string        `json:"placementLabels,omitempty"`
	Spec            *ClusterPoolFailoverSpec `json:"spec,omitempty"`
}

// ClusterPoolFailoverSpec is the part of a SpokeClusterSpec that a failover may change. It has no defaults, unlike that.
type ClusterPoolFailoverSpec struct {
	BlueprintRef *BlueprintReference                      `json:"blueprintRef,omitempty"`
	Credential   *CredentialSpec                          `json:"credential,omitempty"`
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Type=object
	Properties   *runtime.RawExtension                    `json:"properties,omitempty"`
	Shared       map[string]SharedInfrastructureReference `json:"shared,omitempty"`
}
```

On `ClusterPoolSpec`, so that the pool can't be sent somewhere it doesn't have:

```go
// +kubebuilder:validation:XValidation:rule="!has(self.active) || self.active == 'primary' || (has(self.failovers) && self.failovers.exists(f, f.name == self.active))",message="active has to be primary, or the name of one of failovers"
```

Status, and two member phases more:

```go
// Active is the place the pool runs in. It differs from spec.active while it moves.
Active string `json:"active,omitempty"`
// MovingSince is when it was told to go where spec.active says, while it is on its way.
MovingSince *metav1.Time `json:"movingSince,omitempty"`
// Places are how each place stands, primary first.
// +listType=map
// +listMapKey=name
Places []ClusterPoolPlace `json:"places,omitempty"`

type ClusterPoolPlace struct {
	Name string `json:"name"`
	// Replicas, ReadyReplicas and DesiredReplicas are as the pool's, for this place.
	Replicas        int32 `json:"replicas"`
	ReadyReplicas   int32 `json:"readyReplicas"`
	DesiredReplicas int32 `json:"desiredReplicas"`
	// Message says what holds it up.
	Message string `json:"message,omitempty"`
}

// PoolMemberStandby is ready, and has no Applications sent to it.
PoolMemberStandby ClusterPoolMemberPhase = "Standby"
// PoolMemberClosed had Applications, is in a place that the pool left, and is kept.
PoolMemberClosed ClusterPoolMemberPhase = "Closed"
```

The KEP's API table calls the list `status.failovers`. `status.places` is proposed instead, since `primary` is in it as well: it becomes a standby like any other. `status.replicas` and the scale subresource go on counting the **active** place only, or an autoscaler outside KubeVela would count the standbys too.

**`apis/core.oam.dev/v1alpha1/policy_types.go`**, in `ComponentClusters`:

```go
// Copies is how many clusters keep a copy of the component, besides those it runs on. When it has to leave its cluster, a
// copy takes over. It goes with maxClusters: 1, and with a type whose definition can keep a copy.
// +optional
Copies *int `json:"copies,omitempty"`
```

Only 0 and 1 are accepted to begin with. The field is a number so that more can be allowed later.

**`apis/core.oam.dev/common/types.go`**, in `ComponentPlacement`. `clusters` stays what it is, the cluster of the primary, so that everything which reads it today is right without a change:

```go
// Term goes up each time another cluster comes to be in charge, and each time a copy is made again. It is 0 for a component without copies.
Term int64 `json:"term,omitempty"`
// Made is the term during which the primary was made. A copy that takes over keeps its own.
Made int64 `json:"made,omitempty"`
// Copies are the clusters that keep a copy.
Copies []ComponentCopy `json:"copies,omitempty"`
// Shared is what each side last said the others need to know, by cluster.
// +kubebuilder:pruning:PreserveUnknownFields
Shared map[string]runtime.RawExtension `json:"shared,omitempty"`
// Switch is a change of who is in charge, while it is under way.
Switch *ComponentSwitch `json:"switch,omitempty"`

type ComponentCopy struct {
	Cluster string `json:"cluster"`
	// Made is the term during which it was made, or last made again.
	Made int64 `json:"made"`
	// Follows is whether it was following the primary when last looked at.
	Follows bool `json:"follows"`
	// ReceivedUpTo is the time of the last write that it has.
	ReceivedUpTo *metav1.Time `json:"receivedUpTo,omitempty"`
	// Rebuild says that it can't follow again unless it is made anew, which deletes what is on it.
	Rebuild bool   `json:"rebuild,omitempty"`
	Message string `json:"message,omitempty"`
}

type ComponentSwitch struct {
	// From and To are clusters. To is in charge once the phase is Promoting.
	From string `json:"from"`
	To   string `json:"to"`
	// Term is the one it leads to.
	Term int64 `json:"term"`
	// Planned is whether From answered when the switch began. It doesn't change after that.
	Planned bool `json:"planned"`
	// Phase is Demoting, then Promoting.
	Phase string `json:"phase"`
	// Handover is what From gave when it stopped.
	Handover string `json:"handover,omitempty"`
	// Operation is the one that runs around it, if any.
	Operation string `json:"operation,omitempty"`
	// Back says that it returns to the pool's primary place.
	Back  bool        `json:"back,omitempty"`
	Since metav1.Time `json:"since"`
}
```

**`apis/core.oam.dev/v2alpha1/operationtemplate_types.go`**, in `OperationHook`: `Failover *OperationFailover` and `Failback *OperationFailover`, both empty structs for now. The rule that a hook names one change becomes:

```go
// +kubebuilder:validation:XValidation:rule="[has(self.migrate), has(self.remove), has(self.upgrade), has(self.failover), has(self.failback)].exists_one(given, given)",message="names one change: give migrate, remove, upgrade, failover or failback"
```

and on the attachment: `failover` and `failback` need scope `Component` and `allowedComponentTypes`.

## The Pool's Controller

Today `Reconciler.keep` (`pkg/controller/clusterpool/controller.go`) reads the members, takes each a step further, works out one `desired`, and creates or picks some to go until there are that many. With places the same runs **once for each place**, over that place's members and with its own number:

| Place | `desired` |
| --- | --- |
| `spec.active`, whether it has got there or not | The pool's: `spec.replicas`, or what autoscaling came to |
| The place it is leaving | As many as it has, until the move is over |
| Any other failover | Its `replicas` |
| `primary`, while the pool runs elsewhere | The `replicas` of the failover it runs in: 3 and 1 become 1 and 3 |

A member belongs to the place its label `clusterpool.core.oam.dev/failover` names, or to `primary` with none. Everything that counts members (`stay`, `replace`, `pick`, `size`, `report`) is given one place's members instead of all, and `free` still looks at all of them, as an index is unique in the pool.

**The template of a place** is made before anything else is worked out:

```go
// templateFor is the pool's template with what the failover changes. The result is a whole one, and is checked as one.
func templateFor(pool *v1beta1.ClusterPool, f *v1beta1.ClusterPoolFailover) (v1beta1.ClusterPoolTemplate, error) {
	t := *pool.Spec.Template.DeepCopy()
	if f == nil || f.Template == nil {
		return t, nil
	}
	t.Labels = merged(t.Labels, f.Template.Labels)
	t.PlacementLabels = merged(t.PlacementLabels, f.Template.PlacementLabels)
	if s := f.Template.Spec; s != nil {
		if s.BlueprintRef != nil {
			// Properties and shared are by the names of the other blueprint's planes.
			t.Spec.BlueprintRef, t.Spec.Properties, t.Spec.Shared = s.BlueprintRef, nil, nil
		}
		if s.Credential != nil {
			t.Spec.Credential = *s.Credential
		}
		// ... properties: a merge of objects, a list replaced; shared: by key
	}
	return t, nil
}
```

The annotation that says which template a member was made from (`v1beta1.AnnotationPoolMemberTemplate`) holds the hash of the place's template. For `primary` that is the same value as today, so **adding `failovers` to a pool outdates no member**. A test has to hold it to that.

A member of a failover is named `<prefix>-<failover>-<random>`. The prefix may be 40 characters today, and the whole has to stay a valid name, so the webhook refuses a prefix and a failover that come to more than 52 together.

### The states of a member

```mermaid
stateDiagram-v2
    [*] --> Creating
    Creating --> Joining: its cluster is up
    Joining --> Ready: healthy, in the active place
    Joining --> Standby: healthy, in another place
    Standby --> Ready: the pool comes here<br/>placement labels put on
    Ready --> Closed: the pool leaves<br/>placement labels taken off
    Closed --> Ready: the pool turns around
    Closed --> Standby: nothing of an Application is left
    Closed --> Leaving: more than the place keeps, and no data
    Standby --> Leaving: more than the place keeps
    Leaving --> [*]
```

- **Standby** runs the `join` Operations of the pool, as they are what makes a cluster ready, but `place` isn't called. A copy may be on it.
- **Closed** takes the placement labels off as `leave` does today, and has the Applications that selected it placed again (`placeagain.Run`). It does **not** set a deletion timestamp, and does not run `beforeRemove`.
- **`v1beta1.AnnotationPoolMemberPlaced` stays on a closed member.** It is how `Kept` and `advance` know that a cluster has had Applications, and so may have data. A new annotation, `clusterpool.core.oam.dev/standby-from`, holds since when it is closed.

### Moving

`spec.active` differs from `status.active`. In each pass:

1. Set `status.movingSince` if it is empty. It is cleared when `status.active` changes, and when `spec.active` is set back.
2. Bring the new place up to `desired`. Open each of its members as it becomes ready.
3. For each member of the old place:
   - **It doesn't answer** (`status.unansweredSince` is set): close it as soon as one member of the new place is open.
   - **It answers**: close it once the new place has `desired` ready, and no Application on it has a component whose copy is still to take over.
4. Set `status.active` once every member of the old place is closed. From here on the old place has its standby size.
5. Closed members are emptied by the Applications' own controllers, as anything placement moves is. One with nothing of an Application left becomes a standby, or goes if there are too many.

Order matters in 3. A member that answers and is closed first leaves its Applications with nowhere to go, and `PlaceComponents` then stops their deploys.

**Turning around** is `spec.active` set to where the pool still is by `status.active`. Members of that place that were closed are opened again, and those opened in the other place are closed by the same rules. There is no state to undo, as each pass works from the two fields and the members.

**By itself**, with `failoverAfter`: when every member of the active place has had `status.unansweredSince` for that long, and a failover has a ready standby, the controller sets `spec.active` with an optimistic lock, and an event that says so. It doesn't where a component on the active place has a copy: it sets the pool's `status.message` instead. With no members at all in the active place it does nothing: a pool that is still being made isn't lost.

## Placing Copies

`PlaceComponents` (`pkg/policy/place_components.go`) already puts a component on `maxClusters` of the clusters that suit it and holds it there. Copies are placed after that, for the leader of each group:

1. The primary's cluster is the recorded one, by [who is in charge](#who-is-in-charge), and not by rank.
2. **Candidates** for a copy: where the primary's cluster is in a pool with `failovers`, the members of the first failover that are `Standby` or `Ready`. Otherwise the clusters in `suitable`, less the primary's.
3. A candidate needs the planes the component needs (`withPlanes`), and the labels it asks for, less the pool's own `placementLabels`, which a standby doesn't have.
4. The copy stays where it is recorded for as long as that is a candidate, or doesn't answer. Otherwise the least loaded is chosen, as for a primary.
5. With no candidate the deploy goes on, and the condition `CopyKept` says why. A missing copy must not stop the component itself.

`PlacementDecision` gets `Role string`, empty for a primary. It is part of a struct that is compared whole (`union` uses `slices.Contains`), so a copy and a primary in one cluster would count as two placements: `CheckClusterCounts` refuses what could lead to that, and `placer` checks it once more.

Refused at admission, all in `CheckClusterCounts` but the last:

| | Message |
| --- | --- |
| `copies` without `maxClusters: 1` | `copies of component orders-db goes with maxClusters: 1: with more, each cluster has the component itself` |
| `copies` over 1 | `copies of component orders-db can't be more than 1` |
| `copies` beside `with` | `component exporter goes where orders-db does, so it can't have copies` |
| Two topologies that both send it somewhere | `component orders-db keeps a copy, so only one topology may place it: prod and staging both do` |
| A type that can't | `component orders-db: type webservice can't keep a copy: its definition has no attributes.failover` |

**`leaves`** is the function that refuses to have a component leave a cluster with data. It gets the KEP's table for a cluster in state `Closed`. It is asked before the switch is begun, and its answer for a component with a copy that follows is "takes over":

```go
switch {
case copied && copyFollows:      // the copy takes over: begins a switch
case closed && withoutDataThere: // moves, as now
case closed:                     // stays, is named in Staying, and stops nothing else
default:                         // as now: refuses the deploy
}
```

`withoutDataThere` is `ComponentPlacement.WithoutData`. It is filled in by `lookForData` for components that may start elsewhere only, and has to be for every component that a topology places in a pool with `failovers`.

## Who Is in Charge

The record is `status.placements[]` of the Application: `clusters[0]` and `term`. The second one is on the component's workload in each cluster:

| Annotation | |
| --- | --- |
| `app.oam.dev/failover-primary` | The cluster in charge when it was last rendered |
| `app.oam.dev/failover-term` | The term then |

```mermaid
flowchart TD
    S["Before rendering orders-db"] --> A{"A record in the<br/>Application's status?"}
    A -->|no| B{"An annotation on any<br/>cluster that answers?"}
    B -->|no, and all answer| N["New: term 1, on the<br/>cluster placement chose"]
    B -->|no, but one doesn't answer| X["Stop"]
    B -->|yes| X
    A -->|yes| C{"The highest term<br/>on any object"}
    C -->|higher than the record| X
    C -->|the same, but another cluster| X
    C -->|the same, or lower| R["Render by the record"]
    X --> M["Render neither side.<br/>Condition RolesKnown is False"]
```

- **"Stop" changes nothing on any cluster.** Both sides go on as they last were, which is safe, as roles only ever change by being rendered.
- **A cluster that doesn't answer isn't proof of anything.** With a record it is passed over. Without one it stops the render, since the primary may be there.
- To go on, somebody says who is in charge: `vela failover set-primary <app> <component> --cluster <name>`, which writes the record with a term higher than any that was found.
- The status subresource is written as a merge patch, which can't take an entry out of a list. The Application controller already writes the whole status when `placements` get shorter. `switch` going away needs the same.

## The Switch, Step by Step

Each phase is **written to the status before it is acted on**, with the resourceVersion that was read, and past the cache (`GetAPIReader`). A restart of the controller goes on from the phase it finds, and every action is one that can be repeated.

```mermaid
stateDiagram-v2
    [*] --> Demoting: it has to leave, and its copy follows.<br/>From answers: planned
    [*] --> Promoting: From doesn't answer, and<br/>somebody agreed to the loss
    Demoting --> Promoting: stopped, and the handover is stored
    Demoting --> [*]: called off, or From is lost:<br/>the term stays as it was
    Promoting --> [*]: To takes writes
```

| Phase | What is rendered | Goes on when | If it fails |
| --- | --- | --- | --- |
| **Demoting** | `From` as `copy` with `failover.primary` = `To`. `To` is not touched | The definition reports `stopped` for `From`, with its `handover` | `From` stops answering: the switch goes back, and waits for somebody who agrees to a loss. It takes too long: see `CopyKept`, nothing is lost |
| **Promoting** | The record changes first: `clusters` = `[To]`, `copies` = `[From]`, each with its own `made`, `term` + 1. Then `To` as `primary`, with the handover | `To` is healthy as a primary | It stays `Promoting`. It never goes back: `From` may be behind by now |

- **Changing the record is the moment of the switch.** Before it `From` is in charge, after it `To`. There is no state in which the record names both or neither.
- **Called off in `Demoting`**: `From` is rendered as `primary` again, with the same term.
- **In `Promoting` with `planned` false** `From` isn't rendered at all while it doesn't answer. When it does, it is rendered as `copy` in the same pass that sees it, before anything else of that cluster.
- **What reads the component** is rendered again once `To` is healthy, by the mechanism that re-renders readers of a component today (`component_reads.go`).
- **`From` can't follow**: the definition reports `rebuild`. The copy is marked, and the component's condition says so. It is deleted, with its data, only when somebody runs `vela failover rebuild <app> <component>`, and then made as a new copy, with the present term as its `made`. It can be made again twice in one term. So **a rebuild raises the term as well**, without changing who is in charge, and no `made` is used twice in a cluster.

**Agreeing to a loss** is an annotation on the Application, as leaving data behind is today with `app.oam.dev/move-off`: `app.oam.dev/fail-over: "orders-db/web-x7k2p@3"`, being the component, the cluster it leaves, and the term. With the term in it, the same annotation can't agree to a later switch. The CLI and VelaUX write it. The webhook lets nobody set it who may not update the Application, and records who did.

## Rendering a Role

A component is rendered once for each cluster by `AppHandler` (`pkg/controller/core.oam.dev/v1beta1/application/generator.go`), which sets the cluster in the context data there:

```go
ctxData.Cluster = pkgmulticluster.Local
if cluster, ok := pkgmulticluster.ClusterFrom(ctx); ok && cluster != "" {
	ctxData.Cluster = cluster
}
```

`Role` and `Failover` are set in the same place, and pushed into the CUE context by `pkg/cue/process`, with their keys in `keyword.go` beside `ContextCluster`. Every other caller that renders (dry run, `vela def render`, admission) gives `primary` and no `failover`, unless the component has `copies`: then admission renders it **once in each role**, so that a definition that fails as a copy is refused when it is applied and not in an emergency.

**What a definition declares** is in `attributes`, where `customStatus` and `healthPolicy` are:

```cue
attributes: failover: {
	// What the other side needs. Only strings, numbers and booleans.
	share: {
		folder: "\(context.name)-\(context.cluster)-\(context.failover.made)"
	}
	// How this side stands. Each is optional but follows.
	status: {
		follows:       bool    // a copy: it is receiving from the primary
		receivedUpTo?: string  // a copy: RFC 3339
		stopped?:      bool    // the old primary, once told: it takes no more writes
		handover?:     string  // the old primary, once stopped
		rebuild?:      bool    // it can't follow without being made again
	}
}
```

`share` and `status` are evaluated with `context.output` and `context.outputs` as they are on the cluster, as the health policy is, and nothing they say is carried over when they can't be read. The values of `share` go through the check that keeps sensitive values out of `status.sources`.

**Postgres**, from what [the trials](02-trials.md) applied by hand. The parts the role changes:

```cue
let me = "pg-\(context.cluster)"
let archivedIn = "\(context.name)-\(context.cluster)-\(context.failover.made)"
// The other side, once it has shared something.
let others = [if context.role == "copy" {context.failover.primary}, for c in context.failover.copies {c}]
let other = [for o in others if o.share != _|_ {o}][0]
let archive = {name: "barman-cloud.cloudnative-pg.io", parameters: barmanObjectName: parameter.backup.objectStore}

template: output: spec: {
	plugins: [archive & {isWALArchiver: true, parameters: serverName: archivedIn}]
	if context.role == "primary" {
		bootstrap: initdb: {database: parameter.database, owner: parameter.owner, secret: name: parameter.secret}
	}
	if context.role == "copy" {
		bootstrap: recovery: {source: "pg-\(other.cluster)", database: parameter.database, owner: parameter.owner, secret: name: parameter.secret}
	}
	if other != _|_ {
		replica: {
			self:   me
			source: "pg-\(other.cluster)"
			primary: [if context.role == "copy" {source}, me][0]
			if context.failover.handover != _|_ {
				promotionToken: context.failover.handover
			}
		}
		externalClusters: [
			{name: me, plugin: archive & {parameters: serverName: archivedIn}},
			{name: "pg-\(other.cluster)", plugin: archive & {parameters: serverName: other.share.folder}},
		]
	}
}
attributes: failover: share: folder: archivedIn
attributes: failover: status: {
	stopped: context.output.status.demotionToken != _|_
	if stopped {
		handover: context.output.status.demotionToken
	}
}
```

It is for a component with `copies`: without them there is no `context.failover`, and the definition as it is today applies. Four traps in it:

- `bootstrap` is read by CloudNativePG only when the database is made. A promoted copy is rendered with `initdb`, which it ignores. Making a new primary where a copy was wanted is the one mistake that this can't undo.
- **Each side writes to a folder of its own**, the copy too, since it archives what it receives. The folder has to be a new one each time the side is made, or CloudNativePG refuses it ("Expected empty archive"), and must stay the same when a copy is promoted: whatever follows it reads from there. So it is named by the cluster and `made`, and not by the term alone.
- `demotionToken` may still be there from an earlier switch. Whether CloudNativePG takes it away when the database is promoted again was not looked at, so a `stopped` that was true before the switch began must not count: KubeVela takes the handover only once it differs from the one it saw then.
- `follows` is missing above because CloudNativePG has no field that says it. That is the first of the [trials still to do](02-trials.md#still-to-try).

## The Hooks

They follow `hook.migrate`, which has the same shape: an Operation with one step in the middle that hands back to the rollout. That step is `vela/operation.#MigrateComponent`, type `migrate-component`. It calls a function that the Operation's controller puts in the step's context (`WithMigrateComponent`, `pkg/workflow/providers/types/types.go`), and the Application's controller does the work and says how it went (`application/migration.go`).

| `migrate-component` | `switch-roles` |
| --- | --- |
| `#MigrateComponent` in `pkg/workflow/providers/operation/operation.cue` | `#SwitchRoles`, with `#do: "switch-roles"` |
| `WithMigrateComponent`, `migrateComponentKey` | `WithSwitchRoles`, `switchRolesKey` |
| `Migrating`, `Migrated` in `pkg/oam/operation/migration.go` | `Switching`, `Switched` in `pkg/oam/operation/failover.go` |
| Waits until the component is healthy as its new type | Waits until the switch has left `Promoting` |

- The Operation is created when the switch would begin, in place of `Demoting`. `status.placements[].switch.operation` names it, with `phase` empty until its `switch-roles` step runs.
- It is created once for a switch: its name is made of the Application, the component and the term it leads to, so a second pass finds it.
- **It targets the component on the hub**, not in its cluster. The steps that act on a cluster name it, from `context.failover`.
- `context.failover` in an Operation has `primary` (the old one), `copies`, `term`, `planned` and `back`. `handover` isn't there: it is stored by KubeVela only once the old side has stopped, in the middle of `switch-roles`.
- `timeout` with `onTimeout: Continue` goes on with the roles alone. After `switch-roles` has begun neither has any effect on them.

## Rules That Are Easy to Get Wrong

| Rule | Why the obvious way fails |
| --- | --- |
| Roles come from the record, never from which cluster is up | A cluster that is cut off is up to those beside it |
| No record and a cluster that doesn't answer: stop | "Nobody is in charge, so make one" starts a second, empty database |
| Write the phase, then act | Acting first and crashing leaves a side that was changed, and nothing that says so |
| Read past the cache before the record is changed | Informers of different kinds aren't equally up to date: the Application can be older than the SpokeCluster that led here |
| `planned` is settled when the switch begins | Asked again later it can change half way, and a handover that was given is dropped |
| `Promoting` never goes back | The new primary may have taken writes in the meantime |
| A closed cluster keeps the annotation that it was opened | Without it, it counts as never used, and is deleted with its data |
| `clusters` of a placement has the primary only | Everything that reads a component, `$(component.db.placements())` included, would otherwise get the copy's address too |
| A copy isn't counted by `minClusters` or `maxClusters` | A component with `maxClusters: 1` would have its copy removed as one too many |
| Garbage collection knows the copy | Resources in a cluster that isn't among the placements are what a component left, and are deleted: the deploy has to dispatch the copy in the same run as the primary |
| A copy's data holds its cluster, as a primary's does | A standby has claims on it. Shrinking a standby place has to pass over it |
| Health of the Application counts the primary. A copy has its own condition | A lost region would otherwise make every Application there unhealthy after it had moved |
| A component `with` a copied one, and its traits that don't read the role, are on the primary only | A backup schedule on the copy writes into the primary's folder |
| A cluster known not to answer is passed over at once | Each pass over an Application on one waits about 50 seconds today, and a switch takes several |
| Nothing shared is a credential | Whoever may read the Application reads its status |

## Messages

As they are to appear. In conditions the reason is in brackets.

| Where | Message |
| --- | --- |
| Pool, `status.message` | `moving to us-east: 1 of 3 clusters ready` |
| | `moving to us-east: web-x7k2p stays open until orders-db (shop/shop) has taken over` |
| | `no cluster of primary has answered for 6m. It is not moved by itself: orders-db (shop/shop) has a copy that would lose writes` |
| Pool, webhook | `alice may not delete spokeclusters in vela-system, and this moves the pool, which deletes clusters it leaves` |
| | `failover us-east: spec.properties.cluster.region: ...`, then what is wrong, as for the pool's own template |
| Application, condition `CopyKept` False (`NoCluster`) | `orders-db keeps no copy: no cluster of failover us-east of pool web is ready` |
| (`NotFollowing`) | `orders-db: the copy on web-us-east-k4d9t doesn't follow web-x7k2p, so it won't take over` |
| (`Rebuild`) | `orders-db: web-x7k2p can't follow web-us-east-k4d9t. It has to be made again, which deletes what is on it: vela failover rebuild shop orders-db` |
| Condition `RolesKnown` False (`NoRecord`) | `orders-db: nothing says which cluster is in charge, and web-x7k2p, which may be, doesn't answer. Neither side is changed` |
| (`Disagree`) | `orders-db: by the Application web-x7k2p is in charge at term 3, by its objects web-us-east-k4d9t at term 4. Neither side is changed` |
| Deploy that waits for somebody | `orders-db is on web-x7k2p, which doesn't answer. Its copy on web-us-east-k4d9t can take over, without the writes since 10:42:07: vela failover shop orders-db` |
| Preview, for the CLI and VelaUX | As in [failing over and back](../README.md#failing-over-and-back) |

## Settings

| | |
| --- | --- |
| Feature gates | None for pools: a pool without `failovers` is as it was. `EnableComponentCopies`, off by default, for `copies`: with it off the topology's webhook refuses the field |
| Labels | `clusterpool.core.oam.dev/failover` on SpokeClusters. The controller carries it over to cluster-gateway's record, as it does their other labels |
| Annotations | `clusterpool.core.oam.dev/standby-from` (SpokeCluster), `app.oam.dev/failover-primary` and `app.oam.dev/failover-term` (workloads), `app.oam.dev/fail-over` (Application) |
| Conditions | `CopyKept`, `RolesKnown` (Application). Neither appears until it is first False, as `EnoughClusters` |
| Webhooks | No new ones. ClusterPool's (`/validating-core-oam-dev-v1beta1-clusterpools`) checks the merged templates, and asks for `delete` on `spokeclusters` when `active` changes |
| RBAC | Nothing new for the controllers. `vela-core` already reads SpokeClusters and patches Applications |
| Commands | `vela cluster pool failover <pool> --to <place>`, `vela failover <app> <component>`, `vela failover rebuild`, `vela failover set-primary`. Flags `--yes`, `--accept-data-loss`, `--dry-run`, `-o json` |

## Where It Goes in the Code

In the order to build it. Each row is a commit or a few, starting with failing tests.

| # | Files | What |
| --- | --- | --- |
| 1 | `apis/core.oam.dev/v1beta1/clusterpool_types.go`, `pkg/controller/clusterpool/places.go` (new), `controller.go`, `size.go`, `update.go`, `inplace.go` | Places, the merged template, standbys |
| | `pkg/oam/fleet/pool.go` (`EffectOf`, `Members`) | What a change to a pool does, for the webhook and previews. It has to know places, or a changed `active` looks harmless |
| | `pkg/webhook/core.oam.dev/v1beta1/clusterpool/clusterpool.go` | Each merged template checked. It isn't today: only the CRD's rules check a template |
| 2 | `pkg/controller/clusterpool/move.go` (new), `pkg/oam/clusterpool/member.go` (`Closed`, `Standby` beside `Leaving`) | Moving a pool |
| | `pkg/policy/place_components.go` (`leaves`), `application/placements.go` (`lookForData`) | The rule for a closed cluster |
| 3 | `apis/core.oam.dev/v1alpha1/policy_types.go`, `apis/core.oam.dev/common/types.go` | `copies`, and the record |
| | `pkg/policy/copies.go` (new), `cluster_counts.go` | Where copies go, and what is refused |
| | `pkg/oam/roles/` (new) | Who is in charge: one pure function of the record and the annotations, used by the controller, the CLI and VelaUX |
| | `pkg/cue/process/`, `application/generator.go`, `pkg/appfile/` | `context.role`, `context.failover`, `attributes.failover` |
| 4 | `application/switch.go` (new), called where `leaveClusters` is | The phases |
| | `pkg/multicluster/`, `application/dispatcher.go` | Passing over a cluster known not to answer |
| 5 | `pkg/oam/operation/failover.go`, `v2alpha1/operation/failover.go`, `providers/operation/`, a `switch-roles` step definition in `vela-templates/definitions/internal/workflowstep/` | The hooks |
| 6 | catalog: the `cloudnative-pg` addon's `cluster` definition | Postgres |
| 7 | `references/cli/cluster_pool_failover.go`, `references/cli/failover.go`; VelaUX `pages/ClusterInfra` (pool page), the application page | Preview first, then the change |
| 8 | `pkg/controller/clusterpool/move.go` | `failoverAfter` |

Two compilers have to know a changed CueX provider: `pkg/cue/cuex/compiler.go` and `pkg/workflow/providers/compiler.go`. After the types change: `make manifests` and `make generate`. The CRDs in a cluster have to be applied by hand on an upgrade, as Helm doesn't update them.

## Other KEPs

| KEP | At the seam |
| --- | --- |
| [Cluster infrastructure](../../../kep-cluster-infrastructure.md) | This changes its pools and its placement, by [the three points](../README.md#changes-to-placement). Its rule that a pool never deletes a cluster with data stays as it is |
| [2.15 Operations](../../2.15-operations/README.md) | Owns hooks and the Operation's life. This adds two hooks and one step. How a step's `if` reads `context.failover` is for that KEP |
| 2.36 Projects and Tenants | A Tenant's destinations select clusters by `placementLabels`, which a standby lacks. **Proposed: whoever may use the active place of a pool may keep copies on its standbys.** To be agreed there |
| 2.37 Access model | Moving a pool takes `delete` on its clusters. Failing one component over takes what updating the Application does. A role that has only these two is what an on-call person assumes |
| 2.40 Compositions | A component that is a composition can't keep a copy to begin with |

## Tests

| # | Where | What it holds to |
| --- | --- | --- |
| 1 | `clusterpool/places_test.go` | Adding `failovers` outdates and replaces nothing. Each way a template is merged. A changed template reaches both places. Autoscaling counts the active place only |
| 2 | `clusterpool/move_test.go`, a table of (answers or not) × (ready or not) × (has data or not), over fake SpokeClusters | Nothing is closed before there is somewhere to go. A closed cluster with data survives any number of passes. Turned around at each step, the pool ends as it began |
| 2 | `pkg/policy/place_components_test.go` | In a lost place `website` moves and `uploads` stays, in one Application, and the deploy doesn't stop |
| 3 | `pkg/oam/roles/roles_test.go` | Every branch of [who is in charge](#who-is-in-charge). A property test: for any record and any set of annotations, at most one cluster is given `primary` |
| 3 | `vela def test` on a small definition that only prints its role | The context, and that a type without `attributes.failover` is refused |
| 4 | `application/switch_test.go`, with the controller stopped after every write | From any point it ends with one primary. The record never names a cluster that wasn't told |
| 5 | `test/e2e-test` | The Operation runs once for a switch, and a failed one changes no roles |
| 6 | A live run, as below | Every acknowledged write is counted |

**The live run.** Two k3d clusters and a bucket outside both, as in [the trials](02-trials.md), with a hub in a third, a pool over the two, and an Application with `orders-db`, a website that reads it, and a component with a volume and no copy. A writer outside all three counts what was acknowledged and what is still there.

| # | Do | Expect |
| --- | --- | --- |
| a | Nothing, for ten minutes, with the hub stopped for five | The copy refuses writes throughout |
| b | `docker kill` the primary's cluster, then fail over | Lost: no more than was not archived yet, and the preview's time is right |
| c | Start it again | It takes writes until the hub gets through, and never after. Its status asks for a rebuild |
| d | Rebuild, then fail back | Nothing lost |
| e | Cut the network and not the cluster (`docker network disconnect`) | As b, and the warning about visitors is shown |
| f | Stop the hub in each phase of a switch, and start it | One primary at the end |
| g | Delete the Application's status in the middle | Neither side changes, and `RolesKnown` is False |
