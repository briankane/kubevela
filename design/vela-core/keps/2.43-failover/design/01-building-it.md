# KEP-2.43: Building It

Everything here is **proposed**: no code exists. It fills in the [KEP](../README.md) to the point where it can be built, and names the code it starts from. That code is the [Cluster KEP](../../../kep-cluster-infrastructure.md)'s, at commit `bc007a88d` of the KubeVela branch it was built on. Where this page chooses something that the KEP leaves open, it says so.

- [Three things that act](#three-things-that-act)
- [Go types](#go-types)
- [The pool's controller](#the-pools-controller)
- [Placing](#placing)
- [Who is in charge](#who-is-in-charge)
- [The roles pass](#the-roles-pass)
- [The switch, step by step](#the-switch-step-by-step)
- [What somebody asks for](#what-somebody-asks-for)
- [Rendering a role](#rendering-a-role)
- [The hooks](#the-hooks)
- [A cluster known not to answer](#a-cluster-known-not-to-answer)
- [Command line and VelaUX](#command-line-and-velaux)
- [Rules that are easy to get wrong](#rules-that-are-easy-to-get-wrong)
- [Messages](#messages)
- [Settings](#settings)
- [Where it goes in the code](#where-it-goes-in-the-code)
- [Other KEPs](#other-keps)
- [Tests](#tests)

## Three Things That Act

Most of what can go wrong here comes from two controllers both thinking that a database is theirs to move. So each thing has one owner:

```mermaid
flowchart LR
    P["The pool's controller"] -->|"makes, opens, closes and<br/>shrinks clusters"| SC[("SpokeClusters")]
    P -->|"writes hand-over-at on a cluster<br/>that is to be left"| SC
    SC -->|"read"| R
    R["The roles pass, in the<br/>Application's controller"] -->|"the only one that changes<br/>who is in charge, or where a copy is"| REC[("status.placements[]<br/>of the Application")]
    REC -->|"read"| W
    W["Placement, in a deploy step"] -->|"puts a component with copies<br/>where the record says, and nowhere else"| C["Clusters"]
    R -->|"renders both sides"| C
    H["Somebody"] -->|"annotations on the Application"| R
```

- **Placement never moves a component that has `copies`.** It places the primary once. From then on the record says where it is, whatever labels its cluster has or loses.
- **The pool never touches a component that has `copies`.** It asks for it to be handed over, and closes the cluster when it has been.
- **The roles pass runs in every pass over the Application, before its workflow, and doesn't wait for that.** A workflow that waits for an approval, or deploys to the lost region first, doesn't hold up a switch. What has no copy still moves by the workflow, as it does today.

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
// FailoverAfter has the pool leave its primary place for its first failover that is ready, once no cluster of the primary
// place has answered for this long. Unset, it never does so by itself.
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
// Active is the place the pool runs in. It differs from spec.active while it moves. Empty is primary.
Active string `json:"active,omitempty"`
// MovingSince is when it was told to go where spec.active says, while it is on its way.
MovingSince *metav1.Time `json:"movingSince,omitempty"`
// Places are how each place stands, primary first. A pool without failovers has none.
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

`status.replicas` and the scale subresource count the members of the place in **`spec.active`** only, or an autoscaler outside KubeVela would count the standbys too. During a move that is the new place.

**`apis/core.oam.dev/v1alpha1/policy_types.go`**, in `ComponentClusters`:

```go
// Copies is how many clusters keep a copy of the component, besides the one it runs on. It goes with maxClusters: 1, and with
// a type whose definition can keep a copy.
// +optional
Copies *int `json:"copies,omitempty"`
```

Only 0 and 1 are accepted to begin with. The field is a number so that more can be allowed later. The same field goes into `vela-templates/definitions/internal/policy/topology.cue`, whose `components` list is closed.

**`apis/core.oam.dev/common/types.go`**, in `ComponentPlacement`. `clusters` stays what it is, the cluster of the primary, so that everything which reads it today is right without a change:

```go
// Term goes up each time another cluster comes to be in charge, and each time a copy is made or deleted. It is 0 for a component that
// never had copies.
Term int64 `json:"term,omitempty"`
// Namespace is where it is in every cluster. It is set with the first term, and can't change after that.
Namespace string `json:"namespace,omitempty"`
// Made is the term in which the primary was made. A copy that takes over keeps its own.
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
	// Made is the term in which it was made, or last made again.
	Made int64 `json:"made"`
	// Follows is whether it was following the primary when that last answered. It isn't changed while the primary doesn't.
	Follows bool `json:"follows"`
	// ReceivedUpTo is the time of the last write that it has.
	ReceivedUpTo *metav1.Time `json:"receivedUpTo,omitempty"`
	// Rebuild says that it can't follow again unless it is made anew, which deletes what is on it.
	Rebuild bool `json:"rebuild,omitempty"`
	// Deleting says that it is being deleted, to be made anew or for good. Nothing is rendered for it any more.
	Deleting bool   `json:"deleting,omitempty"`
	Message string `json:"message,omitempty"`
}

type ComponentSwitch struct {
	// From and To are clusters. To is in charge once the phase is Promoting.
	From string `json:"from"`
	To   string `json:"to"`
	// Term is the one it leads to.
	Term int64 `json:"term"`
	// Planned is whether From is to hand over. It can only go from true to false, when somebody agrees to go on without From.
	Planned bool `json:"planned"`
	// Phase is Waiting, for the Operation that runs around it to get to its switch-roles step, then Demoting, then Promoting.
	// +kubebuilder:validation:Enum=Waiting;Demoting;Promoting
	Phase string `json:"phase"`
	// HandoverBefore is what From gave at an earlier switch, if that was still there when this one began. It isn't taken for a new one.
	HandoverBefore string `json:"handoverBefore,omitempty"`
	// Handover is what From gave when it stopped.
	Handover string `json:"handover,omitempty"`
	// Operation is the one that runs around it, if any.
	Operation string `json:"operation,omitempty"`
	// Back says that it returns to the pool's primary place.
	Back  bool        `json:"back,omitempty"`
	Since metav1.Time `json:"since"`
}
```

How the numbers go, for one database:

| What happens | `term` | Primary | Copy |
| --- | --- | --- | --- |
| It is placed on `eu` | 1 | `eu`, made 1 | |
| A copy is made on `us` | 2 | `eu`, made 1 | `us`, made 2 |
| `us` takes over | 3 | `us`, made 2 | `eu`, made 1 |
| The one on `eu` is deleted | 4 | `us`, made 2 | |
| It is made again | 5 | `us`, made 2 | `eu`, made 5 |

So no two that were ever made have the same `made`, and a folder or a slot named by it is never used twice.

**`apis/core.oam.dev/common/types.go`**, in `Status`, which is `spec.status` of a definition and has `healthPolicy`, `customStatus` and `details`:

```go
// Failover is CUE that says what a component with copies shares with the other side, and how it stands. Only a
// ComponentDefinition may have it.
// +optional
Failover string `json:"failover,omitempty"`
```

**`apis/core.oam.dev/v2alpha1`**. In `OperationHook`: `Failover *OperationFailover` and `Failback *OperationFailover`, both empty structs for now. The rule that a hook names one change becomes:

```go
// +kubebuilder:validation:XValidation:rule="[has(self.migrate), has(self.remove), has(self.upgrade), has(self.failover), has(self.failback)].exists_one(given, given)",message="names one change: give migrate, remove, upgrade, failover or failback"
```

On the attachment: `failover` and `failback` need scope `Component` and `allowedComponentTypes`. `OperationAttach.Once` is true for both, as such an Operation has one workflow, on the hub:

```go
func (a *OperationAttach) Once() bool {
	return a.RunOnce || a.Failover() || (a.Removal() && a.Scope == OperationAttachScopeApplication)
}
```

And in `OperationSpec`, beside `migration`, `removal`, `upgrade` and `pool`:

```go
// Failover is the switch that the Operation runs around. Only KubeVela writes it.
// +optional
Failover *OperationSwitch `json:"failover,omitempty"`

type OperationSwitch struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Term    int64  `json:"term"`
	Planned bool   `json:"planned"`
	Back    bool   `json:"back,omitempty"`
}
```

## The Pool's Controller

Today `Reconciler.keep` (`pkg/controller/clusterpool/controller.go`) reads the members, takes each a step further, works out one `desired`, and creates or picks some to go until there are that many. With places the same runs **once for each place**, over that place's members and with its own number. A pool without `failovers` has one place, and is as it was.

| Place | `desired` |
| --- | --- |
| `spec.active` | The pool's: `spec.replicas`, or what autoscaling came to |
| Any other that still has a member open to Applications: it is **being left** | As many as it has |
| Any other failover | Its `replicas` |
| `primary`, while the pool runs elsewhere | The `replicas` of the failover in `spec.active`: 3 and 1 become 1 and 3 |

A member belongs to the place its label `clusterpool.core.oam.dev/failover` names, or to `primary` with none. Everything that counts members (`stay`, `replace`, `pick`, `size`, `report`) is given one place's members instead of all, and `free` still looks at all of them, as an index is unique in the pool. `status.members`, `status.requirements` and `status.replacing` are of all places together. What a place requires comes from its own template. A place whose requirements can't be met (`held`) makes no clusters, and doesn't hold up the others. `status.replicas`, `readyReplicas`, `outdatedReplicas` and `desiredReplicas` are of the place in `spec.active`.

A cluster that is kept for its data **counts towards its place's number**, as today. With 1 to keep and 1 that has data, that one is it. With 1 to keep and 2 that have data, both stay.

**What else a move meets:**

| | |
| --- | --- |
| Autoscaling | Its number stays at `status.desiredReplicas` from when `status.movingSince` is set until it is cleared. Then it measures the new place |
| `/scale`, or `replicas` changed | Counts at once, for the new place |
| A `ClusterRollout` | Passes over `Closed` members, as it does leaving ones. A member that answers and is in a rollout isn't closed until that is over. One that doesn't answer is |
| `minClusters` of a component | Isn't asked before a member is closed: the new place has the pool's size by then. It is asked, as today, before one is deleted |
| `deleteData` | Lets a member go with data, as today, but **never one that a record names**, in `clusters` or `copies`. `pick`, `replace` and the shortcut in `advance` pass over those whatever it says, and read the Applications past the cache for it |
| Which go first (`pick`) | `Standby` and `Closed` rank with `NotReady`, before `Ready` |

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

A member of a failover is named `<prefix>-<failover>-<random>`. `memberName` allows 40 characters before the random part, and that has to hold `<prefix>-<failover>`, since the name goes into a namespace's. The webhook refuses a longer one where `namePrefix` has no expression in it. Where it has, only `memberName` can tell, and the pool's message says so.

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
    Closed --> Standby: nothing of an Application is left,<br/>but for copies
    Closed --> Leaving: more than the place keeps, and no data
    Standby --> Leaving: more than the place keeps, and no data
    Leaving --> [*]
```

- **Standby** runs the `join` Operations of the pool, as they are what makes a cluster ready, but `place` isn't called. It gets the annotation `clusterpool.core.oam.dev/standby-at` and the label `clusterpool.core.oam.dev/standby: "true"`. The label goes when it is opened. A rollout strategy selects by it to take standbys first.
- **A standby counts as in use.** A copy may be on it, and the pool can't know that in time. Today "never in use" is "has no `placed-at`", and such a member is deleted without a look. That becomes a function of both annotations. `clusterdata.AtStake`, `drain`, and the shortcut in `advance` ask it. `leave`, `WaitsFor` and the follower go on asking for `placed-at`, as they mean "was opened":

  ```go
  // Used is whether something of an Application may be on sc: it was opened to them, or stood by, where copies go.
  func Used(sc *v1beta1.SpokeCluster) bool {
      return sc.Annotations[v1beta1.AnnotationPoolMemberPlaced] != "" || sc.Annotations[v1beta1.AnnotationPoolMemberStandby] != ""
  }
  ```

  A standby with no claims on it goes as easily as before. One with a copy is held by the copy's claims, as any cluster with data is.
- **Closed** keeps `placed-at`, sets no deletion timestamp, and runs no `beforeRemove`. It is told by `closed-at`, which today only a leaving member has.
- **Opening and closing take each other's marks off**: opening a closed member removes `closed-at`, puts the labels on although there is a `placed-at`, and stamps `opened-at` anew. Closing removes `opened-at` and `available-at`, and stamps `closed-at` anew. Both times are compared with when an Application last ran, so an old one would have nothing run, and a member closed for the second time would never empty.

**Closing a member** is the first part of `drain`, taken out into a function that both call: take the placement labels off, wait until cluster-gateway's record has lost them, stamp the time, run the Applications that have something there (`placeagain.Run`), and then `takeOff` what each left behind. Without that last part nothing would leave: a run removes nothing by itself. `takeOff` has to pass over what stays:

```go
// staysOn is whether app's component is to stay on cluster: it is its place by the record, or that of its copy.
func staysOn(app *v1beta1.Application, component, cluster string) bool {
	return slices.ContainsFunc(app.Status.Placements, func(p common.ComponentPlacement) bool {
		return p.Component == component && (slices.Contains(p.Clusters, cluster) ||
			slices.ContainsFunc(p.Copies, func(c common.ComponentCopy) bool { return c.Cluster == cluster }))
	})
}
```

On a cluster that doesn't answer all of this but `takeOff` is done at once, and that waits until it does.

### Moving

In each pass, after the members were read:

1. `status.active` empty: if the pool has no members yet it becomes `spec.active`, and otherwise `primary`. So neither a new pool nor one from before this counts as moving.
2. If `spec.active` differs from it, or another place is being left, set `status.movingSince` unless it is set.
3. Bring the place in `spec.active` up to `desired`. Open each of its members as it becomes ready.
4. For each open member of every other place:
   - **It doesn't answer** (`status.unansweredSince`): write `hand-over-at` on it, and close it as soon as one member of the new place is open.
   - **It answers**: once the new place has `desired` ready, write `hand-over-at`. Close it when no Application has a component whose primary is on it and whose copy is in the new place.
5. Once no other place has an open member, set `status.active` to `spec.active` and clear `status.movingSince`. From here on the others have their standby sizes.

`clusterpool.core.oam.dev/hand-over-at` is what the [roles pass](#the-roles-pass) waits for. It comes **before** the labels are taken off, and closing comes after the hand-over, so neither waits for the other. The pool takes it off once no record has its primary on that member, closed or not. Otherwise a component that somebody moves there later would be sent straight back. Order matters in 4 for a second reason: a member that answers and is closed first leaves its Applications with nowhere to go, and `PlaceComponents` then stops their deploys.

**Turning around** is `spec.active` set back, or to a third place. There is no state to undo. The place in `spec.active` has `hand-over-at` taken off its members and closed ones opened again, and every other place with open members is being left, by the same rules. A switch in `Waiting` or `Demoting` has lost its reason then, and is called off, also when the pool goes to a third place. One that has got to `Promoting` is finished, and the component then has to be handed back as any other.

**By itself**, with `failoverAfter`: only from `primary`, when every member there has had `status.unansweredSince` for that long and a failover has a ready standby. The controller sets `spec.active` with an optimistic lock, and an event says so. It doesn't where a component in the primary place has a copy: it sets `status.message` instead. With no members at all in the primary place it does nothing: a pool that is still being made isn't lost. From a failover it never moves by itself, back or on.

**Changing `failovers`:**

| Change | |
| --- | --- |
| One is added | Its standbys are made |
| `replicas` lowered, or one removed that is neither in `spec.active` nor `status.active` | Its clusters go as in any smaller pool, and those with data stay and are named |
| The one in `spec.active` or `status.active` removed | Refused: `failover us-east can't be removed while the pool runs there or moves` |
| Renamed | Is one removed and another added |

What can delete a cluster needs `delete` on `spokeclusters`, as today: `fleet.EffectOf` has `Deletes` true for a smaller or removed failover, a changed template of one, and any change of `active` of a pool with members.

## Placing

`PlaceComponents` (`pkg/policy/place_components.go`) is given the record through `Before.Was()`. Three rules are added, each for the leader of a group:

| The component | Where it goes |
| --- | --- |
| Has `copies`, and a record | `clusters[0]` of the record, and nowhere else. Labels, planes, load, `leaves` and `givenUp` aren't asked |
| Has `copies`, and no record | Chosen as today, among clusters that suit it and answer |
| Has none, and is on a `Closed` cluster | By the table below |

| On a `Closed` cluster, a component without a copy that | |
| --- | --- |
| Has no data there | Goes, as from any cluster that no longer suits it |
| Has data there, or may have | Stays. Its cluster is added to what suits it, and to `staying`. The others still move |
| Reads one that stays, in its own cluster | Stays with it, by `withRead` as today |
| Runs on every cluster | Runs on the new ones, and by the two rows above leaves or stays on the old |
| Has `startElsewhereAfter: never`, on a cluster that doesn't answer | Stays |

- **Whose data it is.** Today any bound claim in the namespace counts for every component there, so a website beside a database would never move, nor would its reader. Here that isn't enough. A claim is a component's when the Application's trackers have it for that component, when its owners lead up to an object that they have for it (as CloudNativePG's do), or when it is named by a `volumeClaimTemplates` of a StatefulSet that they have for it. **One that can't be matched to a component of any Application counts for all in the namespace**, as today. This is `clusterdata.Of(ctx, cli, cluster, namespaces, owned)`, which `lookForData` uses too. Placement outside pools with `failovers` keeps the present rule.
- **"Has no data"** is asked of the cluster if it answers. If it doesn't, it is `WithoutData` of the record. `lookForData` fills that in for components that may start elsewhere only. It has to for every component that a topology places in a pool with `failovers`, and again in each pass over the Application, so that it is no older than the last resync.
- `app.oam.dev/move-off` has one that stays go all the same.
- **A cluster outside the topology's own.** A recorded, closed or standby cluster no longer has the labels that the topology selects by, so it isn't in `topology.at`. A placement for it is made with the topology's `namespace`, or the Application's. It counts as one of the topology's clusters for this component, for those `with` it, and for those that read it in their own cluster. Those go where the primary is, even if that is a standby. No other component does.
- **`with` and readers follow by the workflow.** When a switch has ended, the roles pass has the Application's workflow run again (`placeagain.Run`), and that moves them.

**At[]** of a deploy step has the primary, and the copies that the record has already. A copy's place is never in `Recorded.Clusters`, in what `withRead` sees, or in what the step waits for to become healthy. A record of a component with copies is written to the API server **before** the step dispatches anything of it: a step that would create one writes it, and asks to be run again.

**`over`** (`application/placements.go`) puts what a deploy step recorded in place of what was there. For a component with a term it takes `term`, `namespace`, `made`, `copies`, `shared` and `switch` over from the old entry, and none of the copies' clusters becomes `leaving`, or `leaveClusters` would delete the old side. The entry is found by the component alone, so that renaming the topology keeps it. `reportPlacements` drops entries whose topology is gone, and runs after steps that come before the deploy. It has to keep one with a term for as long as its component is in the Application.

**Where a copy goes** is for the roles pass, by `policy.CopyFor`:

1. If the primary's cluster is a member of a pool with `failovers`: the places other than the one it is in. First the pool's `spec.active`, then `primary`, then the failovers in order. The first of them with a candidate is taken. So a copy is made in the primary place once the pool runs elsewhere, which is what makes going back possible.
2. Otherwise: the clusters that suit the component, less the primary's.
3. A candidate is `Ready`, `Standby` or `Closed`, answers, isn't outdated or leaving, has the planes that the component needs (`withPlanes`), and the labels it asks for in `components[].clusterLabelSelector`.
4. The one with the fewest components, then by name.
5. A copy that is there stays there. It is made elsewhere only by `rebuild`.
6. With no candidate the condition `CopyKept` says why. A missing copy never stops the component itself.

### What is refused

| | Where | Message |
| --- | --- | --- |
| `copies` without `maxClusters: 1` | `CheckClusterCounts` | `copies of component orders-db goes with maxClusters: 1: with more, each cluster has the component itself` |
| `copies` over 1 | `CheckClusterCounts` | `copies of component orders-db can't be more than 1` |
| `copies` beside `with` | `CheckClusterCounts` | `component exporter goes where orders-db does, so it can't have copies` |
| The Application has a second topology policy | `CheckCopies` | `component orders-db keeps a copy, so the Application can have only one topology: prod and staging both place it` |
| It reads another component in its own cluster, or depends on one | `CheckCopies` | `component orders-db keeps a copy, so it can't read orders-config, which isn't on the copy's cluster` |
| The topology's namespace is another than the record's | `CheckCopies` | `component orders-db keeps a copy in namespace shop, so its topology can't have it in shop-2: that would be a new, empty one` |
| `copies` is added to a component that is on several clusters | `CheckCopies` | `component orders-db is on 3 clusters: bring it down to one with maxClusters: 1 first, and then add copies` |
| A type that can't | `CheckCopies` | `component orders-db: type webservice can't keep a copy: its definition has no status.failover` |
| It fails to render in either role | `CheckCopies` | `component orders-db can't be rendered as a copy: `, then the error |
| The gate is off | `CheckCopies` | `copies needs the feature gate EnableComponentCopies` |

`CheckClusterCounts` sees one topology, and runs at admission and as a step places. `CheckCopies` is new, needs the whole Application and its definitions, and runs in the Application's webhook and at the start of the roles pass, since definitions change under an Application. If it fails there, nothing is begun and no copy is made, and `CopyKept` says why. A switch under way goes on with what can be rendered.

What a copy reads from Secrets or Configs has to be on both clusters. That is for a blueprint, or whoever makes them. KubeVela copies none.

## Who Is in Charge

The record is `status.placements[]` of the Application: `clusters[0]` and `term`. The second one is on **every resource** of the component on each side, those of its traits too, so that each of them can be told to be out of date:

| Annotation | |
| --- | --- |
| `app.oam.dev/failover-primary` | `clusters[0]` **of the record** when it was last rendered. During `Demoting` that is still `From`, although `From` is told in its context that `To` is the primary |
| `app.oam.dev/failover-term` | `term` of the record then |
| `app.oam.dev/failover-role` | `primary` or `copy`, as it was rendered. In `Demoting` it is what tells that `From` was told, and after a switch that was called off, that it has to be told again |
| `app.oam.dev/failover-made` | `made` of this side. If the status is lost, this is where it comes from: folders are named by it |

`roles.Of(record, found)` in `pkg/oam/roles` is one pure function, used by the controller, the CLI and VelaUX. `found` has, for each cluster in the record or in the Application's trackers for this component, the two annotations, that there is nothing, or that it doesn't answer.

```mermaid
flowchart TD
    S["Before rendering orders-db"] --> A{"An entry in<br/>status.placements?"}
    A -->|no| B{"An annotation on<br/>any cluster?"}
    B -->|"no, and all answer"| N["New: term 1, on the<br/>cluster placement chose"]
    B -->|"no, but one doesn't answer"| X["Stop"]
    B -->|yes| X
    A -->|"yes, with term 0"| O["copies was just added:<br/>its cluster is the primary, term 1"]
    A -->|yes| C{"The highest term<br/>on any object"}
    C -->|higher than the record| X
    C -->|"the same, but another primary"| X
    C -->|"the same, or lower"| R["Render by the record"]
    X --> M["Render neither side.<br/>Condition RolesKnown is False"]
```

- **"Stop" changes nothing on any cluster.** Both sides go on as they last were, which is safe, as roles only ever change by being rendered.
- **A cluster that doesn't answer isn't proof of anything.** With a record it is passed over. Without one it stops the render, since the primary may be there.
- **Rendering for a cluster that the record names in neither role is an error**, and never gives `primary`: a step that names clusters itself would otherwise make a second one.
- To go on, somebody says who is in charge: [`set-primary`](#what-somebody-asks-for).
- **What this can't see: a hub restored from a backup** that is older than the last switch, while the cluster in charge doesn't answer and the other one was never told. Its record then names the old side, and nothing contradicts it. Whoever restores a hub starts it with `EnableComponentCopies` off and compares first. `vela failover show` reads the clusters and says what each side has. With the gate off nothing touches such a component:

**What is left alone.** Unless the roles pass has found the roles known in this same pass, whatever the reason (a stop, the gate, an error before it), nothing is done to any resource that has a `failover-term` in its manifest:

| | |
| --- | --- |
| A deploy step that would place the component | Waits, and can't succeed. A workflow that finished without it would have garbage collection delete both sides, as what the new revision no longer has |
| State keeping | Leaves them out. The tracker of a restored hub has the old side as the primary |
| Garbage collection, `leaveClusters`, `takeOff` | Leave them out, in every tracker, current or older |

## The Roles Pass

`rolesPass` (`application/roles.go`, new) runs in every pass over an Application that has a component with a `term` or with `copies`, after its revision is settled and before its workflow. What fails before that, such as an Application that can't be parsed or a definition that is gone, holds up a switch as well. `vela failover show` says so. For each such component:

| # | Step |
| --- | --- |
| 1 | Read the Application past the cache (`GetAPIReader`), and the SpokeClusters. Read both sides' objects from the clusters that answer |
| 2 | `roles.Of`. If it says stop: set `RolesKnown`, and [leave it alone](#who-is-in-charge) in everything that follows |
| 3 | Evaluate `status.failover` on each side that answers. Update `shared`, `receivedUpTo`, `rebuild`, and, only if the primary answers, `follows` |
| 4 | **A side that isn't as the record says** (its role is another, its annotations are older, or name another primary) is rendered now, before anything else on that cluster. This is what stops a primary that comes back, however long after the switch. A copy that the record has and its cluster doesn't is rendered too, as after a crash in step 6. **A primary that its cluster doesn't have is never made again** where there is a copy: that would be an empty one. `RolesKnown` becomes False (`PrimaryGone`), and somebody has the copy take over, or says `set-primary` |
| 5 | If a copy is `deleting`: [its next step](#deleting-a-copy). If a switch is under way: [its next step](#the-switch-step-by-step). If there is a reason for one: begin it |
| 6 | Otherwise: if a copy is wanted and there is none, the primary is healthy, says `canBeCopied` and has shared all it shares: choose its cluster, add it to the record with `term` + 1, and render it |
| 7 | If something shared has changed, render the other side |

- **A pass that writes the record does nothing after that.** It ends and comes back at once, so nothing is done by a record that isn't stored, and the status patch at the end of a pass can't undo it. The write is an `Update` of the status with the resourceVersion that was read. (A merge patch can't take an entry out of a list, or say that it was about the same object.)
- **Rendering** is a function of its own, `applySide(component, cluster)`, around `applyComponentFunc`, which `reapplyComponents` uses for changed sources. It can't be `reapplyComponents` itself, for three reasons:

  | `reapplyComponents` | `applySide` |
  | --- | --- |
  | Goes by `status.services`, which has no copy yet and may lack a side that is lost | Is given the cluster |
  | Then has `PruneComponentResources` delete whatever of the component wasn't just rendered, **on any cluster**. With one side rendered, that is what only the other has, a backup say | Prunes on the cluster that it rendered for, and nowhere else |
  | Sends nothing for a component that is healthy and whose properties didn't change (`dispatcher.run`). A database that is told to stop is just that | Sets `forceRedispatch` |

  What it applies goes into the current ResourceTracker, so garbage collection knows both sides.
- **State keeping passes over what the record has overtaken.** The tracker still has the lost side's manifest as a primary, and state keeping would apply that as soon as the cluster answers, ahead of step 4 of the next pass. `StateKeep` takes functions that leave resources out, as migrations use. One more leaves out each resource whose manifest has a `failover-primary`, `failover-term` or `failover-role` other than the record gives that cluster now.
- **An Application on which `app.oam.dev/publishVersion` is set**, or whose reconciliation is paused: the first has its roles pass all the same, by the revision it is pinned to. The second has none. The controller returns before it writes anything, so nothing in its status says so, and the CLI and VelaUX do: `shop is paused, so nothing takes over`.

**What wakes it**, since nothing else would for minutes:

| | |
| --- | --- |
| An annotation on the Application | Passes the controller's event filter already |
| `hand-over-at` or `leaving-at` set or taken off, `unansweredSince` set or cleared, on a SpokeCluster | A new watch, mapped to the Applications whose `status.placements[]` has a term and names the cluster. The controller's filter for all its watches lets it through only if `applicationUpdateNeedsReconcile` passes other kinds on, which it does |
| The Operation around the switch | The watch that migrations have |
| A side that stops, starts or falls behind | Asked again after 5 seconds while a switch is under way, and after a minute otherwise. Clusters aren't watched |

**Turning `copies` on** for a database that runs: its entry has `term` 0, so its cluster becomes the primary with `term` 1 and `made` 1. It is rendered with `context.failover` for the first time, which may have it write to another folder, and a copy is made only when it says that it can be copied from there.

**Turning it off**: a switch under way is finished first. Then the copy is [deleted](#deleting-a-copy), with its data. `term` stays, and `context.failover` with no copies in it, or the primary would change its folder again.

**A component or an Application that is deleted** takes both sides with it, by garbage collection, as it takes anything today. A switch under way isn't finished first, and it makes no difference that the primary's cluster doesn't answer: whoever deletes a database means it. A side on a cluster that doesn't answer goes once it does.

### Deleting a copy

For `rebuild`, and for turning `copies` off. It isn't `leaveClusters`: a copy never gets into `leaving`, and no `hook.remove` waits for it.

| # | Step | After a crash |
| --- | --- | --- |
| 1 | It may begin when the primary's cluster answers, the primary is healthy, and, for `rebuild`, it says `canBeCopied`. A copy that is marked `rebuild` may have writes that nobody else has, so turning `copies` off isn't enough for one: that takes `rebuild-copy` as well | |
| 2 | Write `deleting` on it. From here on nothing is rendered for it, by a deploy step or by state keeping | Goes on with 3 |
| 3 | Delete what the trackers have of it on that cluster, and wait until all of that is gone, and every [claim that is its own](#placing) | Is repeated |
| 4 | Take it out of `copies` and its entry out of `shared`, with `term` + 1 | It is as if there had never been one |
| 5 | If `copies` is still 1, step 6 of the pass makes a new one, with `term` + 1 again | |

So a rebuild takes two terms, and the annotation that asked for it is out of date after step 4. If the claims don't go, as their reclaim or a finalizer keeps them, it stays at 3, and `CopyKept` names them.

## The Switch, Step by Step

**There is a reason for a switch** when the primary's cluster has `hand-over-at` and the copy is in the place that the pool goes to, or when somebody asked for it by `app.oam.dev/fail-over`. That a cluster doesn't answer is no reason by itself. Nor is it that its cluster should be replaced: see [replacing a cluster](#replacing-a-cluster-with-a-database).

**It may begin** when the copy `follows`, isn't marked `rebuild`, and its cluster answers. And:

| The primary's cluster | |
| --- | --- |
| Answers | It begins as planned |
| Doesn't answer, and somebody accepted the loss | It begins, not planned. If it answers again by the time that it begins, it is planned after all |
| Doesn't answer, and nobody did | It doesn't. `TakeoverAgreed` is False, and says what would be lost |

Each phase is **written before it is acted on**, and every action is one that can be repeated. A restart of the controller goes on from the phase it finds.

```mermaid
stateDiagram-v2
    [*] --> Waiting: a template has the hook
    [*] --> Demoting: planned
    [*] --> Promoting: not planned
    Waiting --> Demoting: switch-roles runs, planned
    Waiting --> Promoting: switch-roles runs, not planned
    Waiting --> [*]: called off
    Demoting --> Promoting: stopped, and the handover is stored
    Demoting --> Promoting: it doesn't stop, and somebody<br/>accepts the loss. planned becomes false
    Demoting --> [*]: called off: From is the primary again
    Promoting --> [*]: To takes writes
```

| Phase | What is rendered | Goes on when | If it doesn't |
| --- | --- | --- | --- |
| **Waiting** | Nothing changes | The Operation gets to `switch-roles` | As its `timeout` and `onTimeout` say |
| **Demoting** | `From` as `copy`, with `failover.primary` = `To`. `To` is not touched | The definition says `stopped` for `From`, with a `handover` that isn't `handoverBefore`. A definition that never gives one is taken at `stopped` | After 10 minutes, or as soon as `From` stops answering, `TakeoverAgreed` becomes False and says why. It goes on trying. Nothing is lost, and nobody can write |
| **Promoting** | The record changes first: `clusters` = `[To]`, `copies` = `[From]`, each with its own `made`, `term` + 1. Then `To` as `primary`, with the handover | `To` is healthy as a primary | It stays `Promoting`, and says what `To` says. It never goes back: `From` may be behind by now |

- **Changing the record is the moment of the switch.** Before it `From` is in charge, after it `To`. There is no state in which the record names both or neither.
- **Called off**, in `Waiting` or `Demoting`: when the reason is gone, as somebody took the annotation off or turned the pool around. `switch` is taken out, and `From` is rendered as `primary` again, with the same term, by step 4 of the roles pass: its `failover-role` still says `copy`. So a crash in between, or a `From` that doesn't answer just then, only makes it later. The Operation around it is ended.
- **Going on without a `From` that answers.** A cluster can answer the hub and still not do as it is told: its nodes are down, or it refuses the hub. `accept-data-loss` then sets `planned` to false and goes to `Promoting`. **In `Demoting` it counts only while `TakeoverAgreed` is False**: when `From` has stopped answering, or hasn't stopped after 10 minutes. It may have been given long before, for a cluster that answers again by now, and would otherwise throw away a handover that is a second off. `From` may still take writes, and the message says so.
- **After `Promoting`**, `From` is told as soon as it answers, by step 4 of the roles pass. If the definition then says `rebuild`, the copy is marked, and nothing is deleted until somebody asks.
- **When it ends**, `switch` is taken out, and the Application's workflow runs again for what goes with the component or reads it. Readers of its output that don't move are rendered again by `component_reads.go`, as after any change of it.

### Replacing a cluster with a database

A pool doesn't replace a cluster that has data on it, and a rollout passes over it. That stays so. With a copy, somebody takes these steps, and the pool does the rest:

| # | | |
| --- | --- | --- |
| 1 | `vela failover shop orders-db` | The copy takes over. The old side follows it, and its data still holds the old cluster |
| 2 | `vela failover rebuild shop orders-db` | The old side is deleted, and a copy is made on another cluster, as one that is outdated isn't a candidate. If the place has no other, the component is without a copy until the pool has made one |
| 3 | | The old cluster has nothing on it now, and is replaced |

**The concern: nobody may do it.** The three steps are a person's, and the pool passes over the cluster until they are taken. So a cluster with a database can stay on an old version for as long as nobody acts, and it is those clusters that matter most. With many databases it is many small jobs at each upgrade. It was raised while the pools were built, and belongs here because the answer is a switch of roles, not a change to pools: without copies there is nothing for an upgrade to move to.

| | Good | Bad |
| --- | --- | --- |
| **A person starts it** (as drafted) | Nobody's database moves unasked. Somebody is there if it goes wrong | Old versions stay |
| The copy takes over by itself, where the component says so | Upgrades finish by themselves | Writes stop for as long as the switch takes, at a time nobody chose. It depends on the definition being right about whether the copy follows |
| The same, within hours that the component gives | As above, at a better time | One more thing to set |

If it is built, these hold in any case:

- It is off unless a component asks for it, and never the pool's to turn on.
- Only a planned switch, with both sides answering and the copy following. Never one that needs `accept-data-loss`.
- One component at a time in a pool, and the next only once the last has a copy that follows again.
- A failure stops it, and it isn't tried again by itself.

**It isn't decided, and nothing here depends on it.** It waits until the switch was run on real clusters ([milestone 4](../README.md#milestones)). Until then the pool's message names what holds each cluster, so that it is at least seen.

## What Somebody Asks For

All of it is annotations on the Application, as `app.oam.dev/move-off` is, so it takes `update` on the Application. [Agreeing to a loss](#who-may-agree-to-a-loss) takes more. The controller never writes them. Each is a list with commas, of `<component>/<cluster>@<term>`. **The term is the record's at that time**, so an entry is good once: after the switch or rebuild it asked for, the term is higher, and it means nothing any more. The CLI and VelaUX write them, and take out entries whose term has passed.

| Annotation | `cluster` is | Asks for |
| --- | --- | --- |
| `app.oam.dev/fail-over` | The one in charge | A switch. Taking it off calls it off |
| `app.oam.dev/accept-data-loss` | The one in charge | Going on without what it has and the copy doesn't. It is no reason for a switch by itself |
| `app.oam.dev/rebuild-copy` | The copy's | Deleting that copy with its data, and making one again. Refused while the primary isn't healthy |
| `app.oam.dev/set-primary` | The one that is to be in charge | Writing the record anew, when `RolesKnown` is False. `@` is the highest term that was found on any cluster, or 0. The new record has one more. **Every other cluster that has something of the component, or that the old record names, becomes a copy**, not following, with `made` from its annotations or the old record, so that it is told as soon as it answers. If that is more than one, all are kept until somebody has them deleted. A cluster that has nothing of the component can't be named |

Example: `app.oam.dev/accept-data-loss: "orders-db/web-x7k2p@2"`. `roles.Asks` reads them. An entry that can't be read is refused at admission: `app.oam.dev/fail-over: "orders-db" has to be <component>/<cluster>@<term>`.

**Failing over a pool** writes `spec.active`, and `accept-data-loss` on each Application with a component that would lose writes. The second needs `update` on that Application, and the right to agree to a loss there. The CLI asks beforehand, and lists those where the person doesn't have both: their components wait for somebody who does, and the pool's other Applications don't.

### Who may agree to a loss

Many more people may update an Application than should decide that its writes are given up. So it takes a second right, and **which one is a setting**, as a team of three and a bank won't want the same:

| `acceptDataLoss` | Who may agree | Fits |
| --- | --- | --- |
| `operate-irreversible`, the default | Whoever holds that verb on the Application. It is there already, for Operations that can't be undone. Of the project roles of 2.37 only `admin` has it, and so does anyone with `verbs: ["*"]` | Production |
| `update` | Whoever may update the Application | Development, or a hub with one team |

It is the Config `failover-settings` in `vela-system`, of a ConfigTemplate by that name in the chart. **Only the one in `vela-system` is read**, so that no namespace can make it easier for itself:

```cue
template: parameter: {
	// +usage=What it takes, besides updating the Application, to agree that a component loses writes.
	acceptDataLoss: *"operate-irreversible" | "update"
	// +usage=The same for single namespaces, by name.
	namespaces?: [string]: "operate-irreversible" | "update"
}
```

```yaml
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata:
  name: failover-settings
  namespace: vela-system
spec:
  templateRef:
    name: failover-settings
  properties:
    namespaces:
      shop-dev: update
```

**The Application's webhook asks**, by `access.Decider`, as the webhook for Operations does for the same verb. The controller can't: an annotation doesn't say who wrote it.

| | |
| --- | --- |
| When | On create and update, for every entry that the old object doesn't have. Entries that stay, or are taken out, need nothing |
| Of what | `accept-data-loss`. `set-primary` too, as it puts one side in charge whatever the others have. And `rebuild-copy` where the record has `rebuild` on that copy, as it may have writes that nobody else has |
| Who is asked about | Whoever sends the request. With GitOps that is the tool's account, which needs the right, or somebody writes the annotation by hand |
| No Config, or a field that isn't set | The default |
| The Config can't be read, or has another value | Such an entry is refused, and the message says why. Everything else about the Application is let through |
| The setting changes | It holds for the next entry. One that was accepted stays good for its term |

What this is not: protection from somebody who wants the data gone. Whoever may update an Application can still take the component out of it.

## Rendering a Role

A component is rendered once for each cluster by `AppHandler` (`pkg/controller/core.oam.dev/v1beta1/application/generator.go`), which sets the cluster in the context data there:

```go
ctxData.Cluster = pkgmulticluster.Local
if cluster, ok := pkgmulticluster.ClusterFrom(ctx); ok && cluster != "" {
	ctxData.Cluster = cluster
}
```

`Role` and `Failover` are set in the same place, from the record, and pushed into the CUE context by `pkg/cue/process`, with their keys in `keyword.go` beside `ContextCluster`:

```cue
context: role: "primary" | "copy"
context: failover?: {
	term: int
	made: int                 // of the side that is rendered
	planned?:  bool           // during a switch
	handover?: string         // for To, in Promoting, if it was planned
	primary: #Side
	copies: [...#Side]
}
#Side: {
	cluster:   string
	namespace: string         // the topology's, or the Application's: the same on every side
	made:      int
	share: {...}              // {} until it has shared something
}
```

`failover` is there for a component with a `term`. In `Demoting`, `From` is given `role: "copy"`, `To` as `primary` and itself in `copies`, although the record doesn't say so yet. Every other caller that renders (dry run, `vela def render`, `vela def test`) gives `primary` and no `failover`, unless the component has `copies`. Then admission renders it **once in each role**, with term 1 and nothing shared, so that a definition that fails as a copy is refused when it is applied and not in an emergency.

**Traits** are rendered with the component they are on, in the same role. One whose template doesn't mention `context.role` isn't rendered for a copy: a backup schedule there would write into the primary's folder. Whether it does is read from the template's syntax tree, as `health.OutputsRead` does for outputs. A trait that patches the workload counts the same, so one that a copy needs has to mention it.

**What a definition declares** is `attributes.status.failover`, beside `healthPolicy` and `customStatus`. As those are, it is written as CUE, and kept as a string in the ComponentDefinition's `spec.status.failover`:

- `pkg/definition/ast/transformer.go`: a fourth path in `EncodeMetadata` and `DecodeMetadata`, so that `vela def apply` and `vela def get` convert it both ways. Without it `attributes` goes into the spec as it is, and is refused as a field that isn't there. Its own validator allows `share` and `status` and nothing else at the top.
- As it is a string, **it can't use a `let` or a field of the template**. It has `context`, with `output` and `outputs` as they are on the cluster, and `parameter`, as the health policy has.
- A definition that `extends` another takes its `failover` whole, unless it has one itself.

```cue
attributes: status: failover: {
	// What the other side needs. Only strings, numbers and booleans.
	share: [string]: string | number | bool
	// How this side stands. Each is optional, and one that is left out is false.
	status: {
		canBeCopied?:  bool    // a primary: a copy can be made from it now
		follows?:      bool    // a copy: it is receiving from the primary
		receivedUpTo?: string  // a copy: RFC 3339
		stopped?:      bool    // the old primary, once told: it takes no more writes
		handover?:     string  // the old primary, once stopped
		rebuild?:      bool    // it can't follow without being made again
	}
}
```

If it can't be evaluated, the last known values stay, and `CopyKept` says what is wrong. The values of `share` go through the check that keeps sensitive values out of `status.sources`. They may be 4 KiB for each side.

**Postgres**, from what [the trials](02-trials.md) applied by hand: the parts that the role changes. It is for a component with `copies`. Without them there is no `context.failover`, and the definition as it is today applies. It was evaluated with CUE 0.14.1 for each role and each phase, and **not** applied to a cluster:

```cue
template: {
	let me = "pg-\(context.cluster)"
	let folder = "\(context.name)-\(context.cluster)-\(context.failover.made)"
	let archive = {name: "barman-cloud.cloudnative-pg.io", parameters: barmanObjectName: parameter.backup.objectStore}
	let login = {database: parameter.database, owner: parameter.owner, secret: name: parameter.secret}
	// The other side: for a copy the primary, for the primary its copy. Only one that has shared its folder counts.
	let sides = [if context.role == "copy" {[context.failover.primary]}, context.failover.copies][0]
	let others = [for s in sides if s.share.folder != _|_ {s}]

	output: {
		apiVersion: "postgresql.cnpg.io/v1"
		kind:       "Cluster"
		metadata: name: context.name
		spec: {
			postgresql: parameters: archive_timeout: "30s"
			plugins: [archive & {isWALArchiver: true, parameters: serverName: folder}]
			if context.role == "primary" {
				bootstrap: initdb: login
			}
			if context.role == "copy" {
				bootstrap: recovery: login & {source: "pg-\(context.failover.primary.cluster)"}
			}
			if len(others) > 0 {
				let other = "pg-\(others[0].cluster)"
				replica: {
					self:    me
					source:  other
					primary: [if context.role == "copy" {other}, me][0]
					if context.failover.handover != _|_ {
						promotionToken: context.failover.handover
					}
				}
				externalClusters: [
					{name: me, plugin:    archive & {parameters: serverName: folder}},
					{name: other, plugin: archive & {parameters: serverName: others[0].share.folder}},
				]
			}
		}
	}
	// What a copy is made from.
	if context.role == "primary" {
		outputs: base: {
			apiVersion: "postgresql.cnpg.io/v1"
			kind:       "Backup"
			metadata: name: "\(context.name)-base-\(context.failover.made)"
			spec: {cluster: name: context.name, method: "plugin", pluginConfiguration: name: archive.name}
		}
	}
}
attributes: status: failover: {
	share: folder: "\(context.name)-\(context.cluster)-\(context.failover.made)"
	status: {
		if context.role == "primary" {
			canBeCopied: *(context.outputs.base.status.phase == "completed") | false
		}
		stopped: context.output.status.demotionToken != _|_
		if stopped {
			handover: context.output.status.demotionToken
		}
	}
}
```

Four traps in it:

- `bootstrap` is read by CloudNativePG only when the database is made. A promoted copy is rendered with `initdb`, which it should ignore. Making a new primary where a copy was wanted is the one mistake that this can't undo.
- **Each side writes to a folder of its own**, the copy too, since it archives what it receives. The folder has to be a new one each time the side is made, or CloudNativePG refuses it ("Expected empty archive"), and must stay the same when a copy is promoted: whatever follows it reads from there. So it is named by the cluster and `made`, and not by the term.
- `demotionToken` may still be there from an earlier switch. Whether CloudNativePG takes it away when the database is promoted again was not looked at, which is what `handoverBefore` is for.
- **`follows`, `receivedUpTo` and `rebuild` are missing above**, because CloudNativePG has no field that says them. That is the first of the [trials still to do](02-trials.md#still-to-try). Until it has an answer no copy `follows`, so this definition can keep a copy and never have it take over.

## The Hooks

They follow `hook.migrate`, which has the same shape: an Operation with one step in the middle that hands back to the rollout. That step is `vela/operation.#MigrateComponent`, type `migrate-component`. It calls a function that the Operation's controller puts in the step's context (`WithMigrateComponent`, `pkg/workflow/providers/types/types.go`), and the Application's controller does the work and says how it went (`application/migration.go`).

| `migrate-component` | `switch-roles` |
| --- | --- |
| `#MigrateComponent` in `pkg/workflow/providers/operation/operation.cue` | `#SwitchRoles`, with `#do: "switch-roles"` |
| `WithMigrateComponent`, `migrateComponentKey` | `WithSwitchRoles`, `switchRolesKey` |
| `Migrating`, `Migrated` in `pkg/oam/operation/migration.go` | `Switching`, `Switched` in `pkg/oam/operation/failover.go` |
| Waits until the component is healthy as its new type | Waits until the record has the switch's term and no `switch` |

- The Operation is created as the switch begins, which is then in `Waiting` and names it. Its `switch-roles` step sets a condition `RolesMaySwitch` on the Operation, which the roles pass reads. The Operation's controller never writes to the Application.
- Which template: for a switch with `back`, one with `hook.failback`, and with none of those, one with `hook.failover`. Otherwise `hook.failover`. It is picked as a migration's is, from `vela-system`. Two that match are an error, and the switch waits and says which.
- It is created once for a switch: its name is made of the Application, the component, the term it leads to and `switch.since`, as `MigrationName` makes one, so a second pass finds it, and a second try after one that was called off has its own.
- **It runs once, on the hub** (`Once`), so it goes on although its component's cluster is gone. Where it is asked what component it targets, that is the one on `From` as the record has it. The steps that act on a cluster name it, from `context.failover`.
- `context.failover` in an Operation is `spec.failover`: `from`, `to`, `term`, `planned` and `back`. The handover isn't there: KubeVela stores it only once the old side has stopped, in the middle of `switch-roles`. How a step's `if` reads the context is for KEP-2.15.
- **It fails before `switch-roles`**: the switch stays in `Waiting`, and no role has changed. Somebody restarts or skips it, or calls the switch off. Skipping goes on with the roles alone, as `onTimeout: Continue` does when `timeout` is over.
- **After `switch-roles` has begun**, how it ends has no effect on the roles, and `timeout` no longer counts, as for a removal that has got to its `remove-target` (`ReachedRemoval`). Otherwise it would be ended while the new side starts, before the step that lets writes go on.

## A Cluster Known Not to Answer

In the Cluster KEP's prototype, each pass over an Application that had something on a frozen cluster took about 50 seconds, one deadline after another. A switch takes several passes, and all of it is downtime.

A pass reads the SpokeClusters once, at its start. For a cluster with `status.unansweredSince` nothing in that pass calls it:

| | Instead |
| --- | --- |
| The roles pass, state keeping, garbage collection, `leaveClusters` | Leave it out. What is to be deleted there stays in the tracker |
| The health of a component there | Unhealthy at once: `web-x7k2p hasn't answered since 10:42:34` |
| A deploy step that places a component there that must run there | Fails at once with that, and is tried again as a failed step is |
| A deploy step, for a copy there, or a component that stays there as its cluster is `Closed` | Passes over it, and can succeed without it. Otherwise nothing else in the Application could move. What the older trackers have there is kept until the cluster answers and the current revision was applied to it |

One request to a cluster that is found not to answer in the middle of a pass marks it for the rest of that pass. The probe goes on asking, and clears `unansweredSince` by itself.

## Command Line and VelaUX

| Command | |
| --- | --- |
| `vela cluster pool failover <pool> --to <place>` | Moves the pool. `--to` may be left out if there is only one other place |
| `vela failover <app> <component>` | Has its copy take over |
| `vela failover show <app> [component]` | Both sides: role, term, whether the copy follows, up to when, what the record and each cluster say |
| `vela failover cancel <app> <component>` | Takes `fail-over` off. After `Promoting` it is refused |
| `vela failover rebuild <app> <component>` | Makes the copy again |
| `vela failover set-primary <app> <component> --cluster <name>` | Says who is in charge |

Flags of all but `show`: `--yes`, `--accept-data-loss`, `--dry-run`, `-o json|yaml`, `--wait`. Each shows the preview first, and asks. `--yes` alone doesn't agree to losing writes, or to deleting a copy: that takes `--accept-data-loss`. Exit codes are those of the other commands: 0 done, 1 failed, 2 used wrongly, 3 not permitted.

**The preview** is one function, `fleet.MoveOf(ctx, pool, to)`, for the CLI, VelaUX and `-o json`:

```go
// Move is what a pool's going to another place would do.
type Move struct {
	Pool   string      `json:"pool"`
	From   string      `json:"from"`
	To     string      `json:"to"`
	Places []MovePlace `json:"places"`
	// Moves, TakesOver, Stays and WontFollow are components, each in one of them.
	Moves      []MoveComponent `json:"moves,omitempty"`
	TakesOver  []MoveComponent `json:"takesOver,omitempty"`
	Stays      []MoveComponent `json:"stays,omitempty"`
	WontFollow []MoveComponent `json:"wontFollow,omitempty"`
	// LosesData is whether any of it needs accept-data-loss.
	LosesData bool `json:"losesData"`
}

type MovePlace struct {
	Name    string   `json:"name"`
	Ready   int32    `json:"ready"`
	Create  int32    `json:"create,omitempty"`
	Silent  []string `json:"silent,omitempty"` // those that don't answer
}

type MoveComponent struct {
	Application string       `json:"application"` // <namespace>/<name>
	Component   string       `json:"component"`
	From        string       `json:"from,omitempty"`
	To          string       `json:"to,omitempty"`
	LosesSince  *metav1.Time `json:"losesSince,omitempty"`
	Reason      string       `json:"reason,omitempty"` // why it stays, or won't follow
	// Allowed is whether the person who asks may do it: update the Application and, where writes are lost, agree to that.
	// Where they may not, somebody else has to.
	Allowed bool `json:"allowed"`
}
```

**VelaUX** has the same by the same functions, and offers only what the person may do:

| Page | |
| --- | --- |
| The pool | A table of Places: ready of desired, Active or Standby, and its message. `Fail Over` opens a dialog with the preview, and a box to tick for each loss that has to be agreed to. While it moves, `Turn Around` takes its place |
| The pool's form | A Failovers section: name, Kept Ready, and what differs, in the form of the blueprint that it uses |
| The application's component | Primary and Copy, each with its cluster, `Up to 10:42:07`, and `Fail Over`, `Make Again`. A banner for each condition that is False |

## Rules That Are Easy to Get Wrong

| Rule | Why the obvious way fails |
| --- | --- |
| Only the roles pass moves a component with copies | Placement would move it for a lost label, and the pool with the cluster. Then two of them do |
| `hand-over-at` comes before the labels are taken off | If closing waits for the switch, and the switch for closing, neither ever begins |
| Roles come from the record, never from which cluster is up | A cluster that is cut off is up to those beside it |
| No record and a cluster that doesn't answer: stop | "Nobody is in charge, so make one" starts a second, empty database |
| Write the phase, end the pass, then act | Acting first and crashing leaves a side that was changed, and nothing that says so |
| Read past the cache before the record is changed | Informers of different kinds aren't equally up to date: the Application can be older than the SpokeCluster that led here |
| State keeping leaves out manifests that the record has overtaken | It would make the lost side a primary again the moment that it answers |
| `follows` isn't changed while the primary doesn't answer | Nothing follows a primary that is gone. The copy would be refused just when it is needed |
| `Promoting` never goes back | The new primary may have taken writes in the meantime |
| A closed cluster keeps `placed-at`, and a standby has `standby-at` | Without either it counts as never used, and is deleted with its data |
| `clusters` of a placement has the primary only | Everything that reads a component, `$(component.db.placements())` included, would otherwise get the copy's address too |
| A copy isn't counted by `minClusters` or `maxClusters` | A component with `maxClusters: 1` would have its copy removed as one too many |
| The old side is never put into `leaving` | `leaveClusters` deletes what is there, with its data |
| A copy's data holds its cluster, as a primary's does | A standby has claims on it. Shrinking a standby place has to pass over it |
| A side is rendered with `forceRedispatch`, and pruned on its own cluster only | The dispatcher sends nothing to what is healthy, and pruning by component deletes what the other side has |
| A component whose roles aren't known holds its deploy step | If the workflow succeeds without it, garbage collection deletes both sides |
| Health of the Application counts the primary. A copy has its own condition | A lost region would otherwise make every Application there unhealthy after it had moved |
| Agreeing to a loss names the term | The same words would agree to the next switch as well |
| Nothing shared is a credential | Whoever may read the Application reads its status |

## Messages

As they are to appear. In conditions the reason is in brackets.

| Where | Message |
| --- | --- |
| Pool, `status.message` | `moving to us-east: 1 of 3 clusters ready` |
| | `moving to us-east: web-x7k2p stays open until orders-db (shop/shop) has taken over` |
| | `no cluster of primary has answered for 6m. It is not moved by itself: orders-db (shop/shop) has a copy that would lose writes` |
| A closed member | `closed: moving Applications off: shop/shop` |
| | `closed, and kept: uploads (shop/shop) has data here` |
| Pool, webhook | `this change can delete clusters of the pool, and alice may not delete spokeclusters in vela-system` |
| | `failover us-east: spec.properties.cluster.region: ...`, then what is wrong, as for the pool's own template |
| | `failover us-east: its clusters' names would begin with "my-long-pool-name-for-everything-us-east", which can be at most 40 characters` |
| Application, webhook | `alice may not agree to losing data of Application shop in shop: that takes operate-irreversible on it, by the Config vela-system/failover-settings` |
| | `can't tell who may agree to losing data: the Config vela-system/failover-settings can't be read: ...` |
| Application, condition `CopyKept` False (`NoCluster`) | `orders-db keeps no copy: no cluster of pool web outside its primary place is ready` |
| (`NotReady`) | `orders-db keeps no copy yet: web-x7k2p can't be copied from until its first backup is complete`: the second half is the definition's `customStatus`, if it says anything |
| (`NotFollowing`) | `orders-db: the copy on web-us-east-k4d9t doesn't follow web-x7k2p, so it can't take over` |
| (`Rebuild`) | `orders-db: web-x7k2p can't follow web-us-east-k4d9t. It has to be made again, which deletes what is on it: vela failover rebuild shop orders-db` |
| Condition `RolesKnown` False (`NoRecord`) | `orders-db: nothing says which cluster is in charge, and web-x7k2p, which may be, doesn't answer. Neither side is changed` |
| (`PrimaryGone`) | `orders-db: web-x7k2p is in charge and has nothing of it any more. It isn't made again, as that would be an empty one. The copy on web-us-east-k4d9t can take over: vela failover shop orders-db --accept-data-loss` |
| (`Disagree`) | `orders-db: by the Application web-x7k2p is in charge at term 3, by its objects web-us-east-k4d9t at term 4. Neither side is changed` |
| Condition `TakeoverAgreed` False (`WouldLose`) | `orders-db: web-x7k2p doesn't answer. The copy on web-us-east-k4d9t can take over, without the writes since 10:42:07: vela failover shop orders-db --accept-data-loss` |
| (`WontStop`) | `orders-db: web-x7k2p was told to stop 10m ago and hasn't. Going on without it may lose writes, and leaves it running: vela failover shop orders-db --accept-data-loss` |
| (`Elsewhere`) | `orders-db stays on web-x7k2p: its copy is in us-east, and the pool moves to us-west` |

## Settings

| | |
| --- | --- |
| Feature gates | None for pools: a pool without `failovers` is as it was. `EnableComponentCopies`, off by default, for `copies`. With it off the field is refused, and Applications that have it have no roles pass: the component is [left alone](#who-is-in-charge) |
| Labels | On SpokeClusters: `clusterpool.core.oam.dev/failover`, `clusterpool.core.oam.dev/standby`. Both are read from the SpokeCluster only. Labels with an `oam.dev` domain never get to cluster-gateway's record (`reservedLabel` in `spokecluster/connect.go`), so a topology can't select by them |
| Annotations | On SpokeClusters: `clusterpool.core.oam.dev/standby-at`, `clusterpool.core.oam.dev/hand-over-at`. On every resource of a component with copies: `app.oam.dev/failover-primary`, `-term`, `-role` and `-made`. On Applications: the four that [somebody asks by](#what-somebody-asks-for) |
| Config | `failover-settings` in `vela-system`: [who may agree to a loss](#who-may-agree-to-a-loss). Read at each such request, so a change needs no restart |
| Conditions | `CopyKept`, `RolesKnown`, `TakeoverAgreed` (Application). None appears until it is first False, as `EnoughClusters` |
| Fixed times | A switch asks again after 5 s, and says that it is stuck after 10 minutes. A copy is looked at every minute |
| Webhooks | No new ones. `clusterdeletions`, which asks for `delete` when somebody takes `placed-at` off, has to do the same for `standby-at` and for a changed `hand-over-at`: in its match conditions in the chart, in `hack/debug-webhook-setup.sh`, and in its handler. ClusterPool's (`/validating-core-oam-dev-v1beta1-clusterpools`) checks the merged templates, names, and removed failovers. The Application's has `CheckCopies`, the form of the annotations, and who may agree to a loss |
| RBAC | Nothing new for the controllers. `vela-core` already reads SpokeClusters and patches Applications. No new verb for people either: `operate-irreversible` is in `pkg/access/decider.go` |

## Where It Goes in the Code

In the order to build it. Each row is a commit or a few, starting with failing tests.

| # | Files | What |
| --- | --- | --- |
| 1 | `apis/core.oam.dev/v1beta1/clusterpool_types.go`, `pkg/controller/clusterpool/places.go` (new), `controller.go`, `size.go`, `update.go`, `inplace.go` | Places, the merged template, standbys |
| | `pkg/oam/clusterpool/member.go` (`Used`), `pkg/oam/clusterdata/clusterdata.go` (`AtStake`) | A standby counts as in use |
| | `pkg/oam/fleet/pool.go` (`EffectOf`, `Members`) | What a change to a pool does, for the webhook and previews. It has to know places, or a changed `active` looks harmless |
| | `pkg/webhook/core.oam.dev/v1beta1/clusterpool/clusterpool.go` | Each merged template checked. It isn't today: only the CRD's rules check a template |
| | `charts/vela-core` (match conditions of `clusterdeletions`), `hack/debug-webhook-setup.sh`, its handler | `standby-at` and `hand-over-at` are guarded |
| 2 | `pkg/controller/clusterpool/move.go` (new), `controller.go` (`drain`, taken apart) | Moving a pool |
| | `pkg/controller/clusterblueprint/follower.go` | Closed and standby members don't count, as leaving ones don't: the pool sees to them |
| | `pkg/oam/clusterdata/clusterdata.go` (`Of`), `pkg/policy/place_components.go`, `application/placements.go` (`lookForData`) | Whose data it is, and a component on a closed cluster |
| 3 | `apis/core.oam.dev/v1alpha1/policy_types.go`, `apis/core.oam.dev/common/types.go`, `vela-templates/definitions/internal/policy/topology.cue` | `copies`, the record, `status.failover` |
| | `pkg/policy/copies.go` (new: `CheckCopies`, `CopyFor`), `cluster_counts.go`, `place_components.go`, `application/placements.go` (`over`) | Where copies go, what is refused, and placement that keeps to the record |
| | `pkg/oam/roles/` (new: `Of`, `Asks`) | Who is in charge, and what somebody asked for |
| | `pkg/definition/ast/transformer.go`, `pkg/cue/definition/health/` | `status.failover`, converted and evaluated |
| | `pkg/cue/process/`, `application/generator.go`, `pkg/appfile/` | `context.role`, `context.failover`, and traits that don't mention the role |
| | `application/roles.go` (new), `application_controller.go` (called before the workflow; the new watch), `pkg/resourcekeeper/` (`statekeep.go`, `gc.go`, `prune.go`) | The roles pass, but for the switch. What is left alone |
| 4 | `application/switch.go` (new) | The phases |
| | `pkg/multicluster/`, `application/dispatcher.go`, `pkg/resourcekeeper/` | Passing over a cluster known not to answer |
| | `charts/vela-core/config-templates/failover-settings.cue`, `templates/failover-settings.yaml`, `application/validation_failover.go` in the webhook (new) | Who may agree to a loss |
| 5 | `apis/core.oam.dev/v2alpha1/`, `pkg/oam/operation/failover.go`, `v2alpha1/operation/failover.go`, `providers/operation/`, a `switch-roles` step definition in `vela-templates/definitions/internal/workflowstep/` | The hooks |
| 6 | catalog: the `cloudnative-pg` addon's `cluster` definition | Postgres |
| 7 | `pkg/oam/fleet/move.go` (`MoveOf`), `references/cli/cluster_pool_failover.go`, `references/cli/failover.go`; VelaUX `pages/ClusterInfra` (pool page), the application page | Preview first, then the change |
| 8 | `pkg/controller/clusterpool/move.go` | `failoverAfter` |

Two compilers have to know a changed CueX provider: `pkg/cue/cuex/compiler.go` and `pkg/workflow/providers/compiler.go`. After the types change: `make manifests` and `make generate`. The CRDs in a cluster have to be applied by hand on an upgrade, as Helm doesn't update them.

## Other KEPs

| KEP | At the seam |
| --- | --- |
| [Cluster infrastructure](../../../kep-cluster-infrastructure.md) | This changes its pools and its placement, by [what the KEP lists](../README.md#changes-to-placement). Its rule that a pool never deletes a cluster with data stays as it is |
| [2.15 Operations](../../2.15-operations/README.md) | Owns hooks and the Operation's life. This adds two hooks and one step. How a step's `if` reads `context.failover` is for that KEP |
| 2.36 Projects and Tenants | A Tenant's destinations select clusters by `placementLabels`, which a standby lacks. **Proposed: whoever may use the active place of a pool may keep copies on its standbys.** To be agreed there |
| 2.37 Access model | Moving a pool takes `update` on it and `delete` on its clusters. Failing one component over takes `update` on the Application, and [agreeing to a loss](#who-may-agree-to-a-loss) `operate-irreversible` as well, unless the hub is set otherwise. A role that has only these is what an on-call person assumes |
| 2.40 Compositions | A component that is a composition can't keep a copy to begin with |

## Tests

| # | Where | What it holds to |
| --- | --- | --- |
| 1 | `clusterpool/places_test.go` | Adding `failovers` outdates and replaces nothing. Each way a template is merged. A changed template reaches both places. Autoscaling counts the active place only. A standby with a claim outlives a changed template |
| 2 | `clusterpool/move_test.go`, a table of (answers or not) × (ready or not) × (has data or not), over fake SpokeClusters | Nothing is closed before there is somewhere to go. A closed cluster with data survives any number of passes. Turned around at each step, sent to a third place, or closed for the second time, the pool ends as it should. A pool from before this doesn't move |
| 2 | `pkg/policy/place_components_test.go` | In a lost place `website` moves and `uploads` stays, in one Application, and the deploy doesn't stop. A component with copies never moves, whatever labels change |
| 3 | `pkg/oam/roles/roles_test.go` | Every branch of [who is in charge](#who-is-in-charge). A property test: for any record and any set of annotations, at most one cluster is given `primary`. A stale annotation asks for nothing |
| 3 | `application/roles_test.go` | A deploy, a renamed topology and a changed property keep `term`, `copies` and `shared`. An overtaken manifest isn't kept in state, a trait's neither. With the gate off, or roles unknown, a new revision deletes nothing. Rendering one side deletes nothing on the other |
| 3 | `vela def test` on a small definition that only prints its role; a round trip through `vela def get` | The context, that a type without `status.failover` is refused, and that it is stored |
| 4 | `application/switch_test.go`, with the controller stopped after every write | From any point it ends with one primary. The record never names a cluster that wasn't told. `From` that returns during the switch, and an hour after it, is told before anything else. A healthy database is told to stop. Called off in `Demoting`, with a crash or a silent `From`, it is a primary again. An `accept-data-loss` from before doesn't skip a handover |
| 4 | The Application webhook's `validation_failover_test.go` | With each setting, and none: who may add an entry, and that one which was there needs nothing. A namespace's own Config changes nothing. With one that can't be read, only such an entry is refused. `set-primary`, and `rebuild-copy` of a copy marked `rebuild`, ask for the same |
| 2, 4 | An envtest with both controllers, and a pool move with a copied component | The pool's closing and the switch don't wait for each other |
| 5 | `test/e2e-test` | The Operation runs once for a switch, and a failed one changes no roles |
| 6 | A live run, as below | Every acknowledged write is counted |

**The live run.** Two k3d clusters and a bucket outside both, as in [the trials](02-trials.md), with a hub in a third, a pool over the two, and an Application with `orders-db`, a website that reads it, and a component with a volume and no copy. A writer outside all three counts what was acknowledged and what is still there.

| # | Do | Expect |
| --- | --- | --- |
| a | Nothing, for ten minutes, with the hub stopped for five | The copy refuses writes throughout |
| b | `docker kill` the primary's cluster, then fail over | Lost: no more than was not archived yet, and the preview's time is right |
| c | Start it again, once during the switch and once an hour after it | It takes writes until the hub gets through, and never after. Its status asks for a rebuild |
| d | Rebuild, then fail back | Nothing lost, and the pool is as it was before b |
| e | Cut the network and not the cluster (`docker network disconnect`) | As b, and the warning about visitors is shown |
| f | Stop the hub in each phase of a switch, and start it | One primary at the end |
| g | Delete the Application's status in the middle | Neither side changes, and `RolesKnown` is False |
| h | Change the pool's template with a copy on the standby | The standby stays, and says that it has data |
| i | Fail over with both places up, and turn around half way | Nothing lost, and one primary |
