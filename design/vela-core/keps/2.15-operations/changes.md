# KEP-2.15 changes that wait for an Operation

How each controller holds a change for a hook, in code: a component's new type, a removal, an upgrade. [The KEP](README.md#hooks) says what each does and why, and [Building it](implementation.md#changes-that-wait) has the shape they share. The code is the prototype's, at `7685cf62a` of `feat/cluster-operations`.

- [What wakes each controller](#what-wakes-each-controller)
- [The step that lets go](#the-step-that-lets-go)
- [A new type](#a-new-type)
- [A component that leaves](#a-component-that-leaves)
- [Drift, while something waits](#drift-while-something-waits)
- [An addon's new version](#an-addons-new-version)
- [A Tenant's](#a-tenants)
- [A cluster's](#a-clusters)
- [What the CLI says of it](#what-the-cli-says-of-it)
- [A crate's own templates](#a-crates-own-templates)
- [Who may run a hook's template](#who-may-run-a-hooks-template)
- [Taking the finalizer off](#taking-the-finalizer-off)
- [Restarting what holds a removal or an upgrade](#restarting-what-holds-a-removal-or-an-upgrade)

## What wakes each controller

A controller that holds something watches Operations, and passes over the many updates that say nothing new.

| Controller | Watches | Passes over |
|---|---|---|
| Application | `Operation`, mapped by `migratedApplication` | what `migrationMoved` says is no news: only the phase, the message, an approval, letting go and pausing are |
| Tenancy | `Operation` that removes a Tenant or Project, or upgrades a Tenant | the rest |
| ClusterBlueprint | `Operation` on a cluster (`changedCluster`), a `ClusterRollout` that ends (`rolledOut`), and every `OperationTemplate` (`heldBy`), since a new hook changes what is held | |

```go
// pkg/controller/core.oam.dev/v1beta1/application/migration.go
// migratedApplication is the Application whose component o, an Operation, migrates, that which leaves its target to o, that
// which o removes, or that of the addon it is for.
func migratedApplication(_ context.Context, o client.Object) []reconcile.Request {
	op, ok := o.(*v2alpha1.Operation)
	if !ok || op.Spec.Target == nil {
		return nil
	}
	if op.Spec.Upgrade != nil || op.Spec.Removal != nil && (op.Spec.Removal.Addon != nil || op.Spec.Removal.Application != nil) {
		return []reconcile.Request{{NamespacedName: operation.TargetKey(op.Namespace, op.Spec.Target)}}
	}
	if op.Spec.Migration == nil && !operation.IsLeaving(op) && (op.Status.Template == nil || !op.Status.Template.Spec.SuspendTargetReconciliation) {
		return nil
	}
	return []reconcile.Request{{NamespacedName: types.NamespacedName{Namespace: op.Namespace, Name: op.Spec.Target.ApplicationName()}}}
}

// migrationMoved reports whether an update of an Operation is news to the rollout that waits for it, or to the Application
// that leaves its target to it.
func migrationMoved(e ctrlEvent.UpdateEvent) bool {
	was, ok := e.ObjectOld.(*v2alpha1.Operation)
	is, ok2 := e.ObjectNew.(*v2alpha1.Operation)
	if ok && ok2 && !slices.Equal(operation.PausedIn(was), operation.PausedIn(is)) {
		return true
	}
	return ok && ok2 && is.Hooked() &&
		(was.Status.Phase != is.Status.Phase || was.Status.Message != is.Status.Message || was.AwaitsApproval() != is.AwaitsApproval() || was.LetsGo() != is.LetsGo() ||
			operation.Migrating(was) != operation.Migrating(is) || operation.Removing(was) != operation.Removing(is) || operation.UpgradeLetGo(was) != operation.UpgradeLetGo(is))
}
```

```go
// pkg/controller/clusterblueprint/removal.go
// changedCluster is the SpokeCluster that o, an Operation, removes or upgrades.
func changedCluster(_ context.Context, o client.Object) []reconcile.Request {
	op, ok := o.(*v2alpha1.Operation)
	if !ok || op.Spec.Target == nil {
		return nil
	}
	if (op.Spec.Removal == nil || op.Spec.Removal.Cluster == nil) && (op.Spec.Upgrade == nil || op.Spec.Upgrade.Cluster == nil) {
		return nil
	}
	return []reconcile.Request{{NamespacedName: operation.TargetKey(op.Namespace, op.Spec.Target)}}
}

// heldBy are the clusters whose deletion o, an OperationTemplate, may be for: every one, where it is for that of clusters.
func (r *Reconciler) heldBy(ctx context.Context, o client.Object) []reconcile.Request {
	tmpl, ok := o.(*v2alpha1.OperationTemplate)
	if !ok || tmpl.Namespace != oam.SystemDefinitionNamespace || !tmpl.Spec.Attach.Removal() || operation.Scope(&tmpl.Spec.Attach) != v2alpha1.OperationAttachScopeCluster {
		return nil
	}
	all, err := r.mine(ctx, "")
	if err != nil {
		return nil
	}
	out := make([]reconcile.Request, len(all))
	for i := range all {
		out[i].NamespacedName = client.ObjectKeyFromObject(&all[i])
	}
	return out
}
```

```go
// pkg/controller/clusterblueprint/upgrade.go
// rolledOut are the clusters of o, a ClusterRollout.
func rolledOut(_ context.Context, o client.Object) []reconcile.Request {
	ro, ok := o.(*v1beta1.ClusterRollout)
	if !ok {
		return nil
	}
	var out []reconcile.Request
	for _, c := range ro.Status.Clusters {
		out = append(out, reconcile.Request{NamespacedName: client.ObjectKey{Namespace: ro.Namespace, Name: c.Name}})
	}
	return out
}
```

An Application's removal is looked at again every 30 seconds as well, and a rollout that waits only on a migration every 5.

## The step that lets go

`migrate-component`, `remove-target` and `upgrade-target` change nothing. **The step running is the signal**: the controller that holds the target sees it in the Operation's status, does the work, and the step waits until it can see it done.

```mermaid
sequenceDiagram
    participant O as Operation controller
    participant S as Operation status
    participant H as controller that holds the target
    O->>S: remove-target is running
    S-->>H: woken
    H->>H: RemovalLetGo: collects it as usual
    loop every look
        O->>O: is it gone?
    end
    O->>S: remove-target succeeded
    O->>S: the steps after it
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/removal.go
// removal is how a remove-target step of op has the target go. The controller that holds it lets it go once it sees the
// step running, and the step waits until it is gone. KubeVela looks for it, with own: the account the step runs as need not be
// able to.
func (r *Reconciler) removal(own context.Context, op *v2alpha1.Operation) oamprovidertypes.RemoveTarget {
	return func() (oamprovidertypes.Outcome, error) {
		if op.Spec.Removal == nil {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation removes nothing"}, nil
		}
		if opoperation.IsLeaving(op) {
			return r.leaving(own, op)
		}
		target := op.Spec.Target
		live, err := opoperation.ReadTarget(own, r.APIReader, op.Namespace, target, op.Spec.Removal.UID)
		if err != nil {
			return oamprovidertypes.Outcome{}, fmt.Errorf("look for %s %s: %w", target.Kind, target.Name, err)
		}
		if live == nil {
			return oamprovidertypes.Outcome{}, nil
		}
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for %s %s to go", target.Kind, target.Name)}, nil
	}
}

// leaving is how the removal of a component from a cluster stands. It is over once the cluster has nothing of it, or its
// Application is gone, which waits for that too.
func (r *Reconciler) leaving(own context.Context, op *v2alpha1.Operation) (oamprovidertypes.Outcome, error) {
	left, app := opoperation.LeftOf(op), &v1beta1.Application{}
	err := r.APIReader.Get(own, client.ObjectKey{Namespace: op.Namespace, Name: op.Spec.Target.ApplicationName()}, app)
	if client.IgnoreNotFound(err) != nil {
		return oamprovidertypes.Outcome{}, fmt.Errorf("look for Application %s: %w", op.Spec.Target.ApplicationName(), err)
	}
	// One that isn't there was read as empty, and has no UID.
	if app.UID != op.Spec.Removal.UID {
		return oamprovidertypes.Outcome{}, nil
	}
	there, err := opoperation.StillThere(own, velacache.PastCache(r.Client, r.APIReader), app, op)
	if err != nil || there == "" {
		return oamprovidertypes.Outcome{}, err
	}
	what := "component " + left.Component
	if left.Is.Part != "" {
		what = "part " + left.Is.Part
	}
	return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for %s to go from cluster %s: %s is still there", what, left.Cluster, there)}, nil
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/upgrade.go
// upgrade is how an upgrade-target step of op has the new version rolled out. The controller that holds it lets it go once it
// sees the step running, and the step waits until that version is rolled out. KubeVela looks for it, with own: the account
// the step runs as need not be able to.
func (r *Reconciler) upgrade(own context.Context, op *v2alpha1.Operation) oamprovidertypes.UpgradeTarget {
	return func() (oamprovidertypes.Outcome, error) {
		fail := func(format string, args ...interface{}) (oamprovidertypes.Outcome, error) {
			return oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf(format, args...)}, nil
		}
		up := op.Spec.Upgrade
		if up == nil {
			return fail("the Operation upgrades nothing")
		}
		if up.Tenant != nil {
			return r.upgradeTenant(own, op)
		}
		if up.Cluster != nil {
			return r.upgradeCluster(own, op)
		}
		addon, app := op.Spec.Target.Name, &v1beta1.Application{}
		err := r.APIReader.Get(own, opoperation.TargetKey(op.Namespace, op.Spec.Target), app)
		switch {
		case err != nil && !apierrors.IsNotFound(err):
			return oamprovidertypes.Outcome{}, fmt.Errorf("look for addon %s: %w", addon, err)
		case err != nil || app.UID != up.UID || app.DeletionTimestamp != nil:
			return fail("addon %s is being removed, or was", addon)
		case app.Labels[oam.LabelAddonVersion] != up.To:
			return fail("addon %s is to be at version %s now, not %s", addon, app.Labels[oam.LabelAddonVersion], up.To)
		}
		if done, err := opoperation.RolledOut(own, r.Client, app, up.To); err != nil || done {
			return oamprovidertypes.Outcome{}, err
		}
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for version %s of addon %s to be rolled out: its Application is %s", up.To, addon, app.Status.Phase)}, nil
	}
}

// upgradeTenant is how the move of a Tenant to the version op upgrades it to stands. It is over once all that the version has
// for the Tenant is there and healthy.
func (r *Reconciler) upgradeTenant(own context.Context, op *v2alpha1.Operation) (oamprovidertypes.Outcome, error) {
	up, name, t := op.Spec.Upgrade, op.Spec.Target.Name, &v1alpha1.Tenant{}
	fail := func(format string, args ...interface{}) (oamprovidertypes.Outcome, error) {
		return oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf(format, args...)}, nil
	}
	err := r.APIReader.Get(own, client.ObjectKey{Name: name}, t)
	is := t.Status.Blueprint
	switch {
	case client.IgnoreNotFound(err) != nil:
		return oamprovidertypes.Outcome{}, fmt.Errorf("look for Tenant %s: %w", name, err)
	case err != nil || t.UID != up.UID || t.DeletionTimestamp != nil:
		return fail("Tenant %s is being removed, or was", name)
	case is == nil || is.Name != up.Tenant.Blueprint || is.Namespace != up.Tenant.BlueprintNamespace:
		return fail("Tenant %s follows blueprint %s no more", name, up.Tenant.Blueprint)
	case is.Revision == up.Revision:
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for Tenant %s to move to version %s of blueprint %s", name, up.To, is.Name)}, nil
	case is.Revision != tenancy.RevisionName(is.Name, up.To):
		return fail("Tenant %s is on %s now, not on version %s", name, is.Revision, up.To)
	}
	ready := meta.FindStatusCondition(t.Status.Conditions, "BlueprintReady")
	if ready != nil && ready.Status == metav1.ConditionTrue {
		return oamprovidertypes.Outcome{}, nil
	}
	why := ""
	if ready != nil {
		why = ": " + ready.Message
	}
	return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for version %s of blueprint %s to be set up for Tenant %s%s", up.To, is.Name, name, why)}, nil
}

// upgradeCluster is how the move of a cluster to the version op upgrades it to stands. It is over once every plane of the version
// is healthy there.
func (r *Reconciler) upgradeCluster(own context.Context, op *v2alpha1.Operation) (oamprovidertypes.Outcome, error) {
	up, name, sc := op.Spec.Upgrade, op.Spec.Target.Name, &v1beta1.SpokeCluster{}
	fail := func(format string, args ...interface{}) (oamprovidertypes.Outcome, error) {
		return oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf(format, args...)}, nil
	}
	err := r.APIReader.Get(own, client.ObjectKey{Namespace: op.Namespace, Name: name}, sc)
	ref, to := sc.Spec.BlueprintRef, fleet.RevisionOf(up)
	switch {
	case client.IgnoreNotFound(err) != nil:
		return oamprovidertypes.Outcome{}, fmt.Errorf("look for cluster %s: %w", name, err)
	case err != nil || sc.UID != up.UID || sc.DeletionTimestamp != nil:
		return fail("cluster %s is being removed, or was", name)
	case ref == nil || ref.Name != up.Cluster.Blueprint:
		return fail("cluster %s is on blueprint %s no more", name, up.Cluster.Blueprint)
	case !fleet.GoesTo(sc, to):
		return fail("cluster %s is not to be on version %s now", name, up.To)
	case sc.Status.DispatchedRevision != to:
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for cluster %s to be sent version %s of blueprint %s", name, up.To, ref.Name)}, nil
	}
	why := ""
	if h := sc.Status.Health; h != nil {
		if h.Status == v1beta1.SpokeHealthy {
			return oamprovidertypes.Outcome{}, nil
		}
		if h.Message != "" {
			why = ": " + h.Message
		}
	}
	return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for version %s of blueprint %s to be healthy on cluster %s%s", up.To, ref.Name, name, why)}, nil
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/migration.go
// before is the ApplicationRevision that op's target is read from: the one with the type op migrates it from, until it is
// migrated, or the last that had the component op removes where it was. It is "" for the Application as it is.
func before(op *v2alpha1.Operation) string {
	if opoperation.IsLeaving(op) {
		return op.Spec.Removal.Component.Revision
	}
	if op.Spec.Migration == nil || op.Spec.Migration.Part != "" || opoperation.Migrated(op) {
		return ""
	}
	return op.Spec.Migration.Revision
}

// migration is how a migrate-component step of op has the component applied. The Application's rollout does so once it sees
// the step running, and says in op's status how it went. Once it is healthy, done is called.
func migration(op *v2alpha1.Operation, done func()) oamprovidertypes.MigrateComponent {
	return func(session string) oamprovidertypes.Outcome {
		if op.Spec.Migration == nil {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation migrates no component"}
		}
		what := fmt.Sprintf("%s to be applied as %s", opoperation.Migrant(op), op.Spec.Migration.To)
		switch at := op.Status.Migration; {
		case at == nil || at.StepSession != session:
			return oamprovidertypes.Outcome{Waiting: true, Message: "waits for " + what}
		case !at.Healthy && at.Message == "":
			return oamprovidertypes.Outcome{Waiting: true, Message: "waits for " + what + " and healthy"}
		case !at.Healthy:
			return oamprovidertypes.Outcome{Waiting: true, Message: "waits for " + what + " and healthy: " + at.Message}
		}
		done()
		return oamprovidertypes.Outcome{}
	}
}

// moved replaces target with what it is once op has migrated it, in pCtx too.
func (r *Reconciler) moved(ctx context.Context, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, target *resolvedTarget, pCtx process.Context) error {
	now, err := r.targetAt(ctx, op, &op.Status.Template.Spec, "")
	if err != nil {
		return err
	}
	*target = *now
	target.migrated = true
	data := velaprocess.ContextData{Ctx: ctx, Namespace: op.Namespace, Cluster: ws.Cluster}
	target.describe(&data)
	fresh := velaprocess.NewContext(data)
	for _, key := range []string{velaprocess.ContextAppRevision, velaprocess.ContextAppRevisionNum, velaprocess.ContextComponents, velaprocess.ContextReplicaKey} {
		pCtx.PushData(key, fresh.GetData(key))
	}
	return nil
}
```

```go
// pkg/oam/operation/hold.go
// Hold is whether something that is being deleted or upgraded waits, and why, as its RemovalHeld or UpgradeHeld condition
// says it.
type Hold struct {
	Held            bool
	Reason, Message string
	// Operation is the namespace and name of the one that has not let go, or "".
	Operation string
}

// HoldersOf are the templates that hold the removal of app: that of its Operation if there is one, or else those for it. There are
// none once it is let go.
func HoldersOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) ([]*v2alpha1.OperationTemplate, error) {
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app.Name}
	if app.Namespace == oam.SystemDefinitionNamespace {
		target = v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: addonutil.AppName2Addon(app.Name)}
	}
	return holdersOf(ctx, cli, NewRemoval("", target, v2alpha1.OperationRemoved{UID: app.UID, Namespace: app.Namespace}), func() ([]*v2alpha1.OperationTemplate, error) {
		if target.Kind == v2alpha1.OperationTargetAddon {
			return removals(ctx, cli, v2alpha1.OperationAttachScopeAddon, target.Name)
		}
		return ApplicationRemovals(ctx, cli, app)
	})
}

// RemovalLetGo reports whether op, a removal, no longer holds its target: it has got to its remove-target step, or somebody
// or its timeout went on without it.
func RemovalLetGo(op *v2alpha1.Operation) bool { return op.LetsGo() || Removing(op) }

// LetGo reports whether the removal or the upgrade that op is for no longer waits.
func LetGo(op *v2alpha1.Operation) bool {
	if op.Spec.Upgrade != nil {
		return UpgradeLetGo(op)
	}
	return RemovalLetGo(op)
}

// FailedStep is the step op failed at, or "" to start over.
func FailedStep(op *v2alpha1.Operation) string {
	for _, w := range op.Status.Workflows {
		for _, s := range w.Steps {
			if s.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
				return s.Name
			}
		}
	}
	return ""
}
```

```go
// pkg/oam/operation/upgrade.go
// FindMove is how app, an addon, moves from the version whose rollout finished last to version to, or nil if it does not:
// it is there already, or was never installed.
func FindMove(ctx context.Context, cli client.Client, app *v1beta1.Application, to string) (*v2alpha1.OperationUpgraded, error) {
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return nil, fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	last := LastFinished(revisions)
	if last == nil || last.Labels[oam.LabelAddonVersion] == to {
		return nil, nil
	}
	return MoveFrom(app, last, to), nil
}

// RolledOut reports whether the rollout of app, an addon, that finished last was of version.
func RolledOut(ctx context.Context, cli client.Client, app *v1beta1.Application, version string) (bool, error) {
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return false, fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	last := LastFinished(revisions)
	return last != nil && last.Labels[oam.LabelAddonVersion] == version, nil
}
```

## A new type

The Application's rollout wraps the function it applies components with. For a component that is to be migrated in a cluster, it starts the Operation, or finds it, and applies the component only while the Operation's `migrate-component` step waits for it.

`status.migration` on the Operation is how the two talk. The rollout writes it, with the step's session, whether the component is healthy, and its message. The step reads it, and succeeds once `healthy` is true for its own session. The session is there so that a step that was restarted doesn't take the last run's answer for its own.

```go
// pkg/controller/core.oam.dev/v1beta1/application/migration.go
// findMigrations reads what tells which components change type. It is nil where the gate is off, no rollout is under way,
// or none of them has ever been of another.
func (h *AppHandler) findMigrations(ctx context.Context) (*migrations, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || h.currentAppRev == nil {
		return nil, nil
	}
	if oam.HasRecordOwner(ctx) {
		// An Operation finds what it migrates by its stored Application.
		return nil, nil
	}
	m := &migrations{ctx: ctx, cli: h.Client, app: h.app, now: h.currentAppRev}
	if h.apiReader != nil {
		// A type taken for the one before last would be migrated from in place of the last.
		m.cli = cache.PastCache(h.Client, h.apiReader)
	}
	var err error
	if m.ops, err = migrationsOf(ctx, h.Client, h.app); err != nil {
		return nil, err
	}
	if wf := h.app.Status.Workflow; wf != nil && wf.Finished && len(m.open()) == 0 {
		return nil, nil
	}
	if m.templates, err = operation.Migrations(ctx, h.Client); err != nil {
		return nil, err
	}
	if len(m.ops) == 0 && !slices.ContainsFunc(m.now.Spec.Application.Spec.Components, func(c common.ApplicationComponent) bool { return m.reachable(c.Type) }) {
		if m.revisions, err = appkeeper.ListApplicationRevisions(ctx, h.Client, h.app.Name, h.app.Namespace); err != nil {
			return nil, fmt.Errorf("list the Application's revisions: %w", err)
		}
		if !m.changed() {
			return nil, nil
		}
	}
	if m.ops, err = migrationsOf(ctx, m.cli, h.app); err != nil {
		return nil, err
	}
	if m.revisions, err = appkeeper.ListApplicationRevisions(ctx, m.cli, h.app.Name, h.app.Namespace); err != nil {
		return nil, fmt.Errorf("list the Application's revisions: %w", err)
	}
	if m.trackers, err = appkeeper.NewAppResourceTracker(h.app).LoadTrackers(ctx, m.cli); err != nil {
		return nil, fmt.Errorf("find what the Application has dispatched: %w", err)
	}
	for _, op := range m.open() {
		if typ, there := typeIn(m.now, op.Spec.Target.Name); !there || !sameType(typ, op.Spec.Migration.To) {
			if err := m.terminate(op); err != nil {
				return nil, err
			}
		}
	}
	return m, nil
}

// migrationsOf are the migrations of components that app's rollouts started, by name.
func migrationsOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) (map[string]*v2alpha1.Operation, error) {
	return migrationsWhere(ctx, cli, app, func(m *v2alpha1.OperationMove) bool { return m.Part == "" })
}

// open are the migrations that are not over.
func (m *migrations) open() []*v2alpha1.Operation {
	var out []*v2alpha1.Operation
	for _, op := range m.ops {
		if !op.IsTerminal() {
			out = append(out, op)
		}
	}
	slices.SortFunc(out, func(a, b *v2alpha1.Operation) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// reachable reports whether a template migrates anything to typ.
func (m *migrations) reachable(typ string) bool {
	return slices.ContainsFunc(m.templates, func(t *v2alpha1.OperationTemplate) bool { return operation.SameType(t.Spec.Attach.Migration().To, typ) })
}

func (m *migrations) see(comp common.ApplicationComponent, cluster string, start bool) string {
	if m == nil {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cluster = normaliseCluster(cluster)
	plan, err := m.plan(comp, cluster)
	unbacked := unbackedError{}
	if err != nil && !errors.As(err, &unbacked) {
		return fmt.Sprintf("not applied, since what it had before may need migrating: %s", err)
	}
	for _, op := range m.open() {
		if op.Spec.Target.Name != comp.Name || !slices.Contains(op.Spec.Clusters, cluster) || plan != nil && op.Name == plan.name {
			continue
		}
		if err := m.terminate(op); err != nil {
			return err.Error()
		}
		return waitsToEnd(op)
	}
	if err != nil {
		return unbacked.Error()
	}
	if plan == nil {
		return ""
	}
	what := fmt.Sprintf("from %s to %s", plan.move.From, plan.move.To)
	op := m.ops[plan.name]
	if op == nil && !start {
		return "is to be migrated " + what
	}
	if op == nil {
		plan.move.ChangedBy = operation.TypeChangedBy(m.app, comp.Name)
		if op, err = m.start(plan, comp.Name, cluster); err != nil {
			return fmt.Sprintf("cannot be migrated %s: %s", what, err)
		}
	}
	if op.LetsGo() {
		return ""
	}
	return waitsFor(op, &plan.move)
}

// applied are what the trackers have of component in cluster, the oldest first.
func (m *migrations) applied(component, cluster string) []appliedBy {
	var out []appliedBy
	for _, rt := range append([]*v1beta1.ResourceTracker{m.trackers.Root}, append(slices.Clone(m.trackers.History), m.trackers.Current)...) {
		if rt == nil {
			continue
		}
		for i := range rt.Spec.ManagedResources {
			mr := &rt.Spec.ManagedResources[i]
			if mr.Deleted || mr.Component != component || normaliseCluster(mr.Cluster) != cluster {
				continue
			}
			a := appliedBy{revision: operation.RecordedFor(rt, mr), generation: rt.Spec.ApplicationGeneration, kept: rt == m.trackers.Root}
			if !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
	}
	if m.trackers.Root != nil {
		for _, e := range m.trackers.Root.Spec.Compositions {
			if e.Path == component && normaliseCluster(e.Cluster) == cluster {
				out = append(out, appliedBy{revision: e.AppRevision, kept: true, composed: e.Type})
			}
		}
	}
	return out
}

// by reports whether a applied component as was. It is taken to have if its revision is gone, since that is older than the
// last to finish.
func (m *migrations) by(a appliedBy, component, was string) bool {
	if a.composed != "" {
		return sameType(a.composed, was)
	}
	rev := m.revision(a.revision)
	if rev == nil {
		return true
	}
	typ, there, err := typeOf(rev, component)
	return err == nil && there && sameType(typ, was)
}

// migrates reports whether an Operation was started to migrate component to typ in cluster from what it was in last.
func (m *migrations) migrates(component, typ, cluster string, last *v1beta1.ApplicationRevision) bool {
	move := &v2alpha1.OperationMove{To: bare(typ), Revision: last.Name}
	return m.ops[operation.MigrationName(m.app, component, cluster, move, last.Status.Workflow.EndTime)] != nil
}

// start creates the Operation of plan, for component in cluster.
func (m *migrations) start(plan *migrationPlan, component, cluster string) (*v2alpha1.Operation, error) {
	op := operation.NewMigration(m.app, plan.name, component, cluster, plan.move, plan.tmpl)
	err := m.cli.Create(m.here(), op)
	if kerrors.IsAlreadyExists(err) {
		if err = m.cli.Get(m.here(), client.ObjectKeyFromObject(op), op); err == nil && !operation.MigrationOf(op, m.app) {
			err = fmt.Errorf("there is an Operation %s already, which is not the migration", op.Name)
		}
	}
	if err != nil {
		return nil, err
	}
	m.ops[op.Name] = op
	return op, nil
}

// terminate asks for op, which the Application no longer wants, to end.
func (m *migrations) terminate(op *v2alpha1.Operation) error {
	return operation.EndOperation(m.here(), m.cli, m.app, op)
}

// has reports whether an Operation has hold of the component mr is part of, in mr's cluster.
func (m *migrations) has(mr v1beta1.ManagedResource) bool {
	if m == nil || mr.Component == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	typ, there := typeIn(m.now, mr.Component)
	if !there {
		return false
	}
	plan, err := m.plan(common.ApplicationComponent{Name: mr.Component, Type: typ}, normaliseCluster(mr.Cluster))
	if err != nil || plan == nil {
		return err != nil
	}
	op := m.ops[plan.name]
	return op != nil && !op.LetsGo()
}

// end has the migrations no step of the workflow, which is done, waited for end, and says which are yet to, or "".
func (m *migrations) end() string {
	if m == nil {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var names []string
	for _, op := range m.open() {
		if err := m.terminate(op); err != nil {
			return err.Error()
		}
		names = append(names, op.Name)
	}
	if len(names) == 0 {
		return ""
	}
	return fmt.Sprintf("the workflow is done and no longer applies what %s migrates, which has yet to end", strings.Join(names, ", "))
}

// running is the Operation whose migrate-component step waits for comp to be applied in cluster, or nil.
func (m *migrations) running(comp common.ApplicationComponent, cluster string) *v2alpha1.Operation {
	m.mu.Lock()
	defer m.mu.Unlock()
	plan, err := m.plan(comp, normaliseCluster(cluster))
	if err != nil || plan == nil {
		return nil
	}
	if op := m.ops[plan.name]; op != nil && operation.Migrating(op) != "" {
		return op
	}
	return nil
}

// status is what the status of comp, which is held back in cluster, says of its migration, or nil if that is not why.
func (m *migrations) status(comp common.ApplicationComponent, cluster string) *common.ComponentMigrationStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	plan, err := m.plan(comp, normaliseCluster(cluster))
	if err != nil || plan == nil {
		return nil
	}
	op := m.ops[plan.name]
	if op == nil {
		return nil
	}
	return migrationStatus(op, plan.move.From, plan.move.To)
}

// tell writes how the component stands for the step of op that waits for it.
func (m *migrations) tell(op *v2alpha1.Operation, healthy bool, message string) error {
	now := &v2alpha1.OperationMigrationStatus{StepSession: operation.Migrating(op), Healthy: healthy, Message: message}
	if equality.Semantic.DeepEqual(op.Status.Migration, now) {
		return nil
	}
	is := op.DeepCopy()
	is.Status.Migration = now
	if err := m.cli.Status().Patch(m.here(), is, client.MergeFrom(op)); client.IgnoreNotFound(err) != nil {
		return fmt.Errorf("tell Operation %s how %s stands: %w", op.Name, operation.Migrant(op), err)
	}
	return nil
}
```

**A change that no template covers is refused twice**, by the webhook on `spec.components[i].type` and by `migrations.plan`, which then holds the component as it does one that waits. Both ask the same question:

```go
// pkg/oam/operation/types.go
// SameComponentType reports whether a and b are the same definition: neither the version either is pinned to nor a name that
// another definition replaces makes it another.
func SameComponentType(ctx context.Context, cli client.Reader, namespace, a, b string) (bool, error) {
	if SameDefinition(a, b) {
		return true, nil
	}
	is, err := replacementOf(ctx, cli, namespace, a)
	if err != nil {
		return false, err
	}
	other, err := replacementOf(ctx, cli, namespace, b)
	return err == nil && is == other, err
}

// replacementOf is the type that replaces typ, or typ.
func replacementOf(ctx context.Context, cli client.Reader, namespace, typ string) (string, error) {
	typ = WithoutVersion(typ)
	is, err := appfile.ResolveType(oamutil.SetNamespaceInCtx(ctx, namespace), cli, typ, types.TypeComponentDefinition)
	switch {
	case appfile.IsTypeReferenceError(err):
		// It no longer resolves, so nothing replaces it.
		return typ, nil
	case err != nil:
		return "", fmt.Errorf("find which definition type %s is: %w", typ, err)
	case is.ReplacedBy != "":
		return is.ReplacedBy, nil
	}
	return typ, nil
}

// MayChangeType reports whether a component of type from may become one of type to: one of templates migrates it, or it is
// the same definition.
func MayChangeType(ctx context.Context, cli client.Reader, templates []*v2alpha1.OperationTemplate, namespace, from, to string) (bool, error) {
	if same, err := SameComponentType(ctx, cli, namespace, from, to); err != nil || same {
		return same, err
	}
	tmpl, err := PickMigration(templates, WithoutVersion(from), WithoutVersion(to))
	return tmpl != nil, err
}

// UnbackedType is the type that component, now typ in app, has where it is deployed, and may not change from. It is "" where it
// may. was is the type it had in the Application as stored, or "": it is that in no more than name until a rollout with it has finished
// or applied something.
func UnbackedType(ctx context.Context, cli client.Client, app *v1beta1.Application, component, was, typ string) (string, error) {
	trackers, err := appkeeper.NewAppResourceTracker(app).LoadTrackers(ctx, cli)
	if err != nil {
		return "", fmt.Errorf("find what Application %s has dispatched: %w", app.Name, err)
	}
	if !hasAny(append(trackers.History, trackers.Root, trackers.Current), component) {
		return "", nil
	}
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return "", fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	if last := LastFinished(revisions); last != nil {
		if err := last.Spec.DecodeError(); err != nil {
			return "", fmt.Errorf("read ApplicationRevision %s: %w", last.Name, err)
		}
		for _, c := range last.Spec.Application.Spec.Components {
			if c.Name == component {
				was = c.Type
			}
		}
	}
	if was == "" {
		return "", nil
	}
	templates, err := Migrations(ctx, cli)
	if err != nil {
		return "", err
	}
	may, err := MayChangeType(ctx, cli, templates, app.Namespace, was, typ)
	if err != nil || may {
		return "", err
	}
	return WithoutVersion(was), nil
}

// hasAny reports whether any of trackers has something of component.
func hasAny(trackers []*v1beta1.ResourceTracker, component string) bool {
	for _, rt := range trackers {
		if rt == nil {
			continue
		}
		for i := range rt.Spec.ManagedResources {
			if mr := &rt.Spec.ManagedResources[i]; !mr.Deleted && mr.Component == component {
				return true
			}
		}
		for i := range rt.Spec.Compositions {
			if rt.Spec.Compositions[i].Path == component {
				return true
			}
		}
	}
	return false
}

// ChangesTypeFreely reports whether app is of the platform's own: an addon's, whose components are its author's to change
// between releases.
func ChangesTypeFreely(app *v1beta1.Application) bool {
	return app.Namespace == oam.SystemDefinitionNamespace && app.Labels[oam.LabelAddonName] != ""
}

// NoMigration is why a component of type from may not become one of type to.
func NoMigration(from, to string) string {
	return fmt.Sprintf("a component can't change from %s to %s, as no migration covers it. Put it back to %s, or have an OperationTemplate in %s "+
		"with attach.hook.migrate from %s to %s", from, to, from, oam.SystemDefinitionNamespace, from, to)
}
```

```go
// pkg/webhook/core.oam.dev/v1beta1/application/validation_type_changes.go
// validateTypeChanges refuses a component that is deployed as one type and changes to another, unless an OperationTemplate
// migrates it there.
func (h *ValidatingHandler) validateTypeChanges(ctx context.Context, app, was *v1beta1.Application) field.ErrorList {
	if h.KeepsNoRevisions || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || operation.ChangesTypeFreely(was) {
		return nil
	}
	types := map[string]string{}
	for _, c := range was.Spec.Components {
		types[c.Name] = c.Type
	}
	var errs field.ErrorList
	for i, c := range app.Spec.Components {
		// One that was removed may still be there.
		from := types[c.Name]
		if operation.SameDefinition(from, c.Type) {
			continue
		}
		path := field.NewPath("spec", "components").Index(i).Child("type")
		had, err := operation.UnbackedType(ctx, h.Client, was, c.Name, from, c.Type)
		if err != nil {
			errs = append(errs, field.InternalError(path, err))
		} else if had != "" {
			errs = append(errs, field.Forbidden(path, operation.NoMigration(had, operation.WithoutVersion(c.Type))))
		}
	}
	return errs
}
```

- **`plan` asks it of every type `had` finds**, so a component half way between two is held for whichever isn't covered. An Operation for a change nobody wants any more is ended first.
- **A rollout with no templates at all is looked at too**, once a revision has one of its components as another type.
- **A component that changes type again while it waits** has the first Operation ended, and waits for it to end before the next one starts.
- **A workflow that is done** ends the migrations none of its steps waited for.
- **A composition has only an entry in the root tracker** (KEP-2.40), and no managed resource. The removal hook reads those entries as well:
  - An entry leaves once the Application is being deleted, its component is gone from the spec, or its `appRevision` isn't the one rolled out. One the drift policy orphans never does. It is asked about once the workflow has succeeded, and goes on waiting while a later revision rolls out.
  - Its type and namespace are the entry's component in the revision it was last run for. One with no `appRevision`, whose first deploy failed, is of the newest revision that has the component as that type.
  - KubeVela asks before `pruneCompositions`, with a pass of the garbage collection that only marks trackers and asks. An entry that waits isn't pruned, and neither are its parts or the resources they have.
  - The root tracker keeps its finalizer while it has an entry, and `StillThere` counts one that is to go.
- **A composition's change of type** is found in those entries too: `applied` takes the type from the entry itself, or from the newest revision that has the component as that type. A composition migrated with `leftovers: Keep` is let go of, so its entry goes and its `#delete` doesn't run.
- **A composition that placement moves** is asked about as any component is. Once it is up where it went, `leave` runs its `#delete` in the cluster it left and drops the entry, with no new revision.
- **Drift isn't corrected** in the parts of a composition that is going or being migrated.
- **One composition changed for another** keeps both. The tracker's entries are told apart by component, cluster and `retired`, the type the component had:
  - As the new type is first run, the old one's entry and its parts' are given `retired`. Going back takes it off again.
  - The garbage collection runs the old type's `#delete` for them, once the rollout is over and the new type is up. Objects, records and Secrets the new type has too are left alone. With `leftovers: Keep` it lets go of them.
  - `PlanRetired` works out the same for a preview, once every placement of the new type is planned.
  - One whose `#delete` fails is kept and tried again. The Application's deletion waits for it as for any other.
- **A hub-only part that the component's new type has as another type** is replaced with the component, and not migrated on its own. The clusters wait for each other, then its entry is given `retired` as the rest of the old type's are, and the new one is made.
- **A composition in a cluster that no longer exists** has its entries dropped as placement moves it, and what they record outside the cluster is reported in `CompositionOrphaned`, with the reason `ClusterGone`.
- **What the old type leaves**, with `leftovers: Keep`, is let go of by the garbage collection and not deleted:

```go
// pkg/controller/core.oam.dev/v1beta1/application/migration.go
// leftovers says which resources that nothing of the Application renders any more are let go of rather than deleted: those
// of a type a component was migrated from by a template that keeps them. It is nil where Operations are off.
func (h *AppHandler) leftovers(ctx context.Context) resourcekeeper.KeepGCOption {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return nil
	}
	cli := h.Client
	if h.apiReader != nil {
		cli = cache.PastCache(h.Client, h.apiReader)
	}
	read := sync.OnceValues(func() (*migrations, error) {
		m := &migrations{app: h.app}
		var err error
		if m.ops, err = migrationsOf(ctx, cli, h.app); err != nil {
			return nil, err
		}
		for name, op := range m.ops {
			if !op.LetsGo() || !keepsLeftovers(op) {
				delete(m.ops, name)
			}
		}
		if len(m.ops) == 0 {
			return m, nil
		}
		if m.revisions, err = appkeeper.ListApplicationRevisions(ctx, cli, h.app.Name, h.app.Namespace); err != nil {
			return nil, fmt.Errorf("list the Application's revisions: %w", err)
		}
		return m, nil
	})
	return func(rt *v1beta1.ResourceTracker, mr v1beta1.ManagedResource, obj client.Object) (bool, error) {
		if mr.Component == "" {
			return false, nil
		}
		m, err := read()
		if err != nil {
			return false, err
		}
		for _, op := range m.ops {
			if keep, err := m.leaves(op, rt, &mr, obj); keep || err != nil {
				return keep, err
			}
		}
		return false, nil
	}
}

// keepsLeftovers reports whether op's template keeps what the old type leaves over. One skipped before it had read its
// template might have, so it is taken to.
func keepsLeftovers(op *v2alpha1.Operation) bool {
	if op.Status.Template == nil {
		return op.Status.Skipped != nil
	}
	m := op.Status.Template.Spec.Attach.Migration()
	return m != nil && m.Leftovers == v2alpha1.OperationLeftoversKeep
}
```

```go
// pkg/oam/operation/migration.go
// FindMigration is the template that takes a component from type from to type to, or nil. One that writes from out goes
// before one with a pattern.
func FindMigration(ctx context.Context, cli client.Reader, from, to string) (*v2alpha1.OperationTemplate, error) {
	all, err := Migrations(ctx, cli)
	if err != nil {
		return nil, err
	}
	return PickMigration(all, from, to)
}

// Migrations are the templates in vela-system that migrate a component.
func Migrations(ctx context.Context, cli client.Reader) ([]*v2alpha1.OperationTemplate, error) {
	list := &v2alpha1.OperationTemplateList{}
	if err := cli.List(ctx, list, client.InNamespace(oam.SystemDefinitionNamespace)); err != nil {
		return nil, fmt.Errorf("list OperationTemplates in %s: %w", oam.SystemDefinitionNamespace, err)
	}
	var out []*v2alpha1.OperationTemplate
	for i := range list.Items {
		if list.Items[i].Spec.Attach.Migration() != nil {
			out = append(out, &list.Items[i])
		}
	}
	return out, nil
}

// NewMigration is the Operation, called name, that migrates app's component, or the part of it that move names, in cluster
// through move with tmpl.
func NewMigration(app *v1beta1.Application, name, component, cluster string, move v2alpha1.OperationMove, tmpl *v2alpha1.OperationTemplate) *v2alpha1.Operation {
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: app.Namespace, Name: name,
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(app, v1beta1.ApplicationKindVersionKind)}},
		Spec: v2alpha1.OperationSpec{
			Template:  TemplateReference(tmpl),
			Target:    &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: app.Name, Name: component},
			Clusters:  []string{cluster},
			Migration: &move,
			// It is on record for as long as the Application is: that it Succeeded is why it does not run again.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

// Migrating is the ID of the run of op's migrate-component step that waits for the component to be applied, or "".
func Migrating(op *v2alpha1.Operation) string {
	return waitingStep(op, MigrateStepType)
}

// Migrated reports whether op's workflow is past its migrate-component step, so that the component is of its new type. A
// restart from before the step takes it back.
func Migrated(op *v2alpha1.Operation) bool {
	return slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool {
		return slices.ContainsFunc(stepsOfType(op, &ws, MigrateStepType), func(s workflowv1alpha1.StepStatus) bool {
			return s.Phase == workflowv1alpha1.WorkflowStepPhaseSucceeded
		})
	})
}

// MigrationOf reports whether op is a migration that app's rollout started.
func MigrationOf(op *v2alpha1.Operation, app *v1beta1.Application) bool {
	return op.Spec.Migration != nil && op.Spec.Target != nil && op.Spec.Target.ApplicationName() == app.Name && metav1.IsControlledBy(op, app)
}

// TypeChangedBy is who last changed the type of component in app, or "" where nobody is on record.
func TypeChangedBy(app *v1beta1.Application, component string) string {
	return changes(app, oam.AnnotationComponentTypeChangedBy)[component]
}

// ChangedBy is who last changed component in app in any way, or "" where nobody is on record.
func ChangedBy(app *v1beta1.Application, component string) string {
	return changes(app, oam.AnnotationComponentChangedBy)[component]
}

// RecordTypeChanges has app, which who updates from was, say who last changed the type of each component: who, for those
// whose type differs or that were not there, and whoever was already on record for the others. Whatever app says of it
// itself counts for nothing. It reports whether it changed app.
func RecordTypeChanges(was, app *v1beta1.Application, who string) bool {
	return recordChanges(was, app, who, oam.AnnotationComponentTypeChangedBy, func(a, b common.ApplicationComponent) bool {
		typ, _, _ := strings.Cut(a.Type, "@")
		return SameType(typ, b.Type)
	})
}

// RecordChanges is RecordTypeChanges for any change of a component.
func RecordChanges(was, app *v1beta1.Application, who string) bool {
	return recordChanges(was, app, who, oam.AnnotationComponentChangedBy, SameComponent)
}

// SameComponent reports whether a and b say the same of a component, however its properties are written.
func SameComponent(a, b common.ApplicationComponent) bool {
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	var of, is any
	return errX == nil && errY == nil && json.Unmarshal(x, &of) == nil && json.Unmarshal(y, &is) == nil && equality.Semantic.DeepEqual(of, is)
}

func recordChanges(was, app *v1beta1.Application, who, annotation string, same func(a, b common.ApplicationComponent) bool) bool {
	had := map[string]common.ApplicationComponent{}
	for _, c := range was.Spec.Components {
		had[c.Name] = c
	}
	on, by := changes(was, annotation), map[string]string{}
	for _, c := range app.Spec.Components {
		if old, there := had[c.Name]; !there || !same(old, c) {
			by[c.Name] = who
		} else if on[c.Name] != "" {
			by[c.Name] = on[c.Name]
		}
	}
	is, has := app.Annotations[annotation]
	if len(by) == 0 {
		delete(app.Annotations, annotation)
		return has
	}
	record, err := json.Marshal(by)
	if err != nil || has && is == string(record) {
		return false
	}
	metav1.SetMetaDataAnnotation(&app.ObjectMeta, annotation, string(record))
	return true
}
```

### A part inside a composition

Two sides meet at an interface, so that `pkg/composition` knows nothing of Operations:

| Side | Knows | Code |
|---|---|---|
| The engine | that a part's type changed, what it was, and who reads it | `pkg/composition/migrate.go`, `retyped.go` |
| The Application's controller | templates, Operations and who changed what | `part_migration.go`, on the same `migrations` a component uses |

```go
// pkg/composition/migrate.go
// Move is a part that changes type, at one placement.
type Move struct {
	Path, Cluster string
	v1beta1.CompositionMigration
}

// Stand is how far a Move has got.
type Stand struct {
	// Done is whether the part may be the new type from here on.
	Done bool
	// Apply is whether the part is to be applied as the new type now, for the
	// migration to go on with.
	Apply bool
	// Message is what a part that is not Done waits for.
	Message string
}

// Migrations take parts from one type to another.
type Migrations interface {
	// Plan completes m, which gives the part, its types and when the change
	// was seen, or reports that nothing migrates it.
	Plan(ctx context.Context, m *Move) (bool, error)
	// Stand starts m where it has yet to be, and says how far it is.
	Stand(ctx context.Context, m Move) (*Stand, error)
	// Tell says how the part is as the new type, or why it can't be applied.
	Tell(ctx context.Context, m Move, healthy bool, message string) error
	// End has m, which is no longer wanted, end. It says what is still to
	// end, or "" once it is over.
	End(ctx context.Context, m Move) (string, error)
}

// migrate carries on the part at path's change to typ, if it is in one. It
// returns what the part is as while that holds it, or else nil and its entry,
// for it to be reconciled as typ.
func (e *Engine) migrate(ctx context.Context, entry *v1beta1.CompositionEntry, path, typ string, properties map[string]any, outputs workflowv1alpha1.StepOutputs, p Placement) (*nodeResult, *v1beta1.CompositionEntry, error) {
	if e.Migrations == nil || !strings.Contains(path, "/") {
		return nil, entry, nil
	}
	if entry == nil {
		var err error
		if entry, err = e.resume(ctx, path, typ, p); err != nil || entry == nil {
			return nil, nil, err
		}
	}
	if entry.Migrating != nil {
		out, now, err := e.abandonMove(ctx, entry, typ)
		if out != nil || now == nil || err != nil {
			return out, now, err
		}
		entry = now
	}
	if entry.Migrating == nil {
		if other, err := e.retypes(ctx, entry, typ); err != nil || !other {
			return nil, entry, err
		}
		if was, err := e.replacedAs(ctx, path, p.Cluster, typ); err != nil {
			return nil, nil, err
		} else if was != nil {
			entry, err = e.goBack(ctx, entry, was)
			return nil, entry, err
		}
		m, err := e.planMove(ctx, entry, typ)
		if err != nil {
			out, err := e.stay(ctx, entry, fmt.Sprintf("can't change from %s to %s: %s", withoutVersion(entry.Type), withoutVersion(typ), err))
			return out, nil, err
		}
		if m == nil {
			out, err := e.holdType(ctx, entry, typ, outputs, p)
			return out, nil, err
		}
		entry.Migrating = m
		if err := e.Store.Save(ctx, entry); err != nil {
			return nil, nil, err
		}
	}
	move := moveOf(entry)
	stand, err := e.Migrations.Stand(ctx, move)
	if err != nil {
		return nil, nil, err
	}
	if !stand.Done && !stand.Apply {
		out, err := e.stay(ctx, entry, stand.Message)
		return out, nil, err
	}
	if !switched(entry) {
		if entry, err = e.replace(ctx, entry, p); err != nil {
			return nil, nil, err
		}
	}
	if stand.Done {
		entry.Migrating = nil
		return nil, entry, e.Store.Save(ctx, entry)
	}
	out, err := e.reconcileAs(ctx, entry, path, typ, properties, outputs, p)
	if err != nil {
		return nil, nil, err
	}
	healthy, message := out.Settled && out.Healthy, out.Message
	switch {
	case len(out.Errs) > 0:
		healthy, message = false, strings.Join(out.Errs, "; ")
	case healthy:
		message = ""
	}
	if err := e.Migrations.Tell(ctx, move, healthy, message); err != nil {
		return nil, nil, err
	}
	switch {
	case healthy:
		message = stand.Message
	case message == "":
		message = fmt.Sprintf("is applied as %s, which is not healthy yet", move.To)
	default:
		message = fmt.Sprintf("is applied as %s, which is not healthy yet: %s", move.To, message)
	}
	next := out.Next
	if out, err = e.stay(ctx, e.Store.Get(path, p.Cluster), message); err != nil {
		return nil, nil, err
	}
	out.Next = soonest(next, out.Next)
	return out, nil, nil
}

// abandonMove ends the migration of entry where its composition no longer wants
// it to get to typ. It returns what the part is as while that holds it, or else
// its entry: migrating still where that is wanted, and not where it isn't.
func (e *Engine) abandonMove(ctx context.Context, entry *v1beta1.CompositionEntry, typ string) (*nodeResult, *v1beta1.CompositionEntry, error) {
	if wanted, err := e.sameType(ctx, entry.Migrating.To, typ); err != nil || wanted {
		return nil, entry, err
	}
	if waits, err := e.Migrations.End(ctx, moveOf(entry)); err != nil {
		return nil, nil, err
	} else if waits != "" {
		out, err := e.stay(ctx, entry, waits)
		return out, nil, err
	}
	if switched(entry) {
		if back, err := e.sameType(ctx, entry.Migrating.From, typ); err != nil {
			return nil, nil, err
		} else if !back {
			out, err := e.stay(ctx, entry, fmt.Sprintf("was half way from %s to %s when it was changed to %s. Go back to either and let that finish first",
				entry.Migrating.From, entry.Migrating.To, withoutVersion(typ)))
			return out, nil, err
		}
	}
	entry.Migrating = nil
	return nil, entry, e.Store.Save(ctx, entry)
}

// stay leaves entry as it is, for the reason given. It is not settled, so what
// reads it stays as it is too.
func (e *Engine) stay(ctx context.Context, entry *v1beta1.CompositionEntry, reason string) (*nodeResult, error) {
	if e.unanswered != nil {
		e.unanswered(entry.Path, entry.Cluster, reason)
	}
	entry.Healthy, entry.Message = false, reason
	return &nodeResult{Migrating: true, Message: reason, Next: e.recheck()}, e.Store.Save(ctx, entry)
}

// replace sets what entry, which is migrating, is aside, and returns the entry
// of the new type in its place.
func (e *Engine) replace(ctx context.Context, entry *v1beta1.CompositionEntry, p Placement) (*v1beta1.CompositionEntry, error) {
	if err := e.setPartAside(ctx, entry); err != nil {
		return nil, err
	}
	now := &v1beta1.CompositionEntry{Path: entry.Path, Cluster: entry.Cluster, Namespace: p.Namespace, Type: entry.Migrating.To,
		Migrating: entry.Migrating.DeepCopy(), Asks: slices.Clone(entry.Asks)}
	return now, e.Store.Save(ctx, now)
}

// setPartAside retires entry and its parts as the type it is.
func (e *Engine) setPartAside(ctx context.Context, entry *v1beta1.CompositionEntry) error {
	for _, in := range e.Store.List() {
		if (in.Path == entry.Path || strings.HasPrefix(in.Path, entry.Path+"/")) && Cluster(in.Cluster) == Cluster(entry.Cluster) {
			// A record that was lost is of this type's.
			if err := e.restoreUnsaved(ctx, &in); err != nil {
				return err
			}
			if in.Path == entry.Path {
				entry = &in
			}
		}
	}
	entry.Replaced = true
	if err := e.Store.Save(ctx, entry); err != nil {
		return err
	}
	return e.Store.Retire(ctx, entry.Path, entry.Cluster, "", withoutVersion(entry.Type))
}

// replacedAs is what the part at path was as typ, which is there still, or nil.
func (e *Engine) replacedAs(ctx context.Context, path, cluster, typ string) (*v1beta1.CompositionEntry, error) {
	for _, entry := range e.Store.Retired() {
		if !entry.Replaced || entry.Path != path || Cluster(entry.Cluster) != Cluster(cluster) {
			continue
		}
		if same, err := e.sameType(ctx, entry.Retired, typ); err != nil || same {
			return &entry, err
		}
	}
	return nil, nil
}

// goBack has the part that is entry be what it was before, and sets what it is
// aside. entry is nil where that is done already.
func (e *Engine) goBack(ctx context.Context, entry, was *v1beta1.CompositionEntry) (*v1beta1.CompositionEntry, error) {
	asks := was.Asks
	if entry != nil {
		asks = entry.Asks
		if err := e.setPartAside(ctx, entry); err != nil {
			return nil, err
		}
	}
	if err := e.Store.Retire(ctx, was.Path, was.Cluster, was.Retired, ""); err != nil {
		return nil, err
	}
	back := e.Store.Get(was.Path, was.Cluster)
	back.Replaced, back.Migrating, back.Asks = false, nil, slices.Clone(asks)
	return back, e.Store.Save(ctx, back)
}

// resume is the entry of the part at path, which has none, where a migration
// was cut short between setting one type aside and making the other, or nil.
func (e *Engine) resume(ctx context.Context, path, typ string, p Placement) (*v1beta1.CompositionEntry, error) {
	if was, err := e.replacedAs(ctx, path, p.Cluster, typ); err != nil {
		return nil, err
	} else if was != nil {
		return e.goBack(ctx, nil, was)
	}
	for _, was := range e.Store.Retired() {
		if !was.Replaced || was.Migrating == nil || was.Path != path || Cluster(was.Cluster) != Cluster(p.Cluster) {
			continue
		}
		if same, err := e.sameType(ctx, was.Migrating.To, typ); err != nil {
			return nil, err
		} else if same {
			now := &v1beta1.CompositionEntry{Path: path, Cluster: p.Cluster, Namespace: p.Namespace, Type: was.Migrating.To,
				Migrating: was.Migrating.DeepCopy(), Asks: slices.Clone(was.Asks)}
			return now, e.Store.Save(ctx, now)
		}
	}
	return nil, nil
}

// standing is entry as what reads it sees it: what it was before, while it is
// migrating.
func (e *Engine) standing(entry *v1beta1.CompositionEntry) *v1beta1.CompositionEntry {
	if entry == nil || entry.Migrating == nil || !switched(entry) {
		return entry
	}
	was := &v1beta1.CompositionEntry{Path: entry.Path, Cluster: entry.Cluster, Retired: entry.Migrating.From}
	for _, r := range e.Store.Retired() {
		if resourcetracker.SameEntry(&r, was) {
			return &r
		}
	}
	return entry
}
```

- **Where it has got to is in the part's own entry**, in the root tracker. `migrating` has the types, the Operation's name, the revision and when the change was seen. The entry's `type` says which side of `migrate-component` it is on. So a controller that restarts half way goes on from there.
- **The old part's entry is set aside**, with `retired` as the old type and `replaced`, before the new one is made. `replaced` tells it from the parts of a component that changed type itself. `resume` covers a stop between the two writes.
- **What reads the part gets `standing`**: the old entry's outputs until the move is done. Its result isn't settled either, so a part that reads it is left as it is.
- **The name is fixed when the change is first seen**, from the path, the cluster, the types and that time. Going back and changing again makes another Operation.
- **A hub-only part has one entry and one Operation.** Each cluster that asks for it finds the same one, and all of them wait.
- **`endStale` ends the Operations of parts whose component is gone or is another type now**, before that component's own migration is looked at.
- **Nothing starts outside a rollout.** One that is already running goes on, whatever becomes of the rollout.

```go
// pkg/controller/core.oam.dev/v1beta1/application/part_migration.go
// partMigrations are the Operations that migrate parts of the Application's compositions, each named by the entry of the
// part it is for. One is started in a rollout only, and goes on whatever becomes of that.
type partMigrations struct {
	h *AppHandler
	// on does what is the same for a component.
	on *migrations

	mu sync.Mutex
	// read is whether on has what it starts with.
	read bool
	last *v1beta1.ApplicationRevision
}

// findPartMigrations is nil where nothing migrates: Operations are off, or the Application keeps no revisions. ctx is the
// reconcile's, in which KubeVela acts as itself.
func (h *AppHandler) findPartMigrations(ctx context.Context) (*partMigrations, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableCompositions) ||
		DisableAllApplicationRevision || h.currentAppRev == nil || oam.HasRecordOwner(ctx) {
		return nil, nil
	}
	p := &partMigrations{h: h, on: &migrations{ctx: ctx, cli: h.Client, app: h.app, now: h.currentAppRev}}
	if h.apiReader != nil {
		p.on.cli = cache.PastCache(h.Client, h.apiReader)
	}
	return p, p.endStale()
}

// endStale has the migrations of parts end whose component is gone or is of another type now: what that is migrated by, if
// anything, waits for the same component.
func (p *partMigrations) endStale() error {
	migrating := slices.ContainsFunc(p.h.resourceKeeper.Compositions().List(), func(e v1beta1.CompositionEntry) bool { return e.Migrating != nil })
	if !migrating {
		return nil
	}
	if err := p.load(); err != nil {
		return err
	}
	roots := p.h.resourceKeeper.Compositions().List()
	for _, op := range p.on.open() {
		typ, there := typeIn(p.on.now, op.Spec.Target.Name)
		if there && !slices.ContainsFunc(roots, func(e v1beta1.CompositionEntry) bool { return e.Path == op.Spec.Target.Name && !sameType(e.Type, typ) }) {
			continue
		}
		if err := p.on.terminate(op); err != nil {
			return err
		}
	}
	return nil
}

// Plan implements composition.Migrations.
func (p *partMigrations) Plan(_ context.Context, m *composition.Move) (bool, error) {
	if !p.inRollout() {
		return false, nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil {
		return false, err
	}
	tmpl, err := operation.PickMigration(p.on.templates, m.From, m.To)
	if err != nil || tmpl == nil {
		return false, err
	}
	m.Revision = p.on.now.Name
	if p.last != nil {
		m.Revision = p.last.Name
	}
	m.Operation = operation.MigrationName(p.h.app, m.Path, normaliseCluster(m.Cluster), moveOfPart(*m), m.Since)
	return true, nil
}

// Stand implements composition.Migrations.
func (p *partMigrations) Stand(_ context.Context, m composition.Move) (*composition.Stand, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil {
		return nil, err
	}
	move := moveOfPart(m)
	op := p.on.ops[m.Operation]
	if op == nil {
		what := fmt.Sprintf("from %s to %s", m.From, m.To)
		if !p.inRollout() {
			return &composition.Stand{Message: "is to be migrated " + what + " by the next rollout"}, nil
		}
		tmpl, err := operation.PickMigration(p.on.templates, m.From, m.To)
		if err == nil && tmpl == nil {
			err = errors.New(operation.NoMigration(m.From, m.To))
		}
		if err == nil {
			move.ChangedBy = p.changedBy(rootOf(m.Path))
			op, err = p.on.start(&migrationPlan{name: m.Operation, move: *move, tmpl: tmpl}, rootOf(m.Path), normaliseCluster(m.Cluster))
		}
		if err != nil {
			return &composition.Stand{Message: fmt.Sprintf("cannot be migrated %s: %s", what, err)}, nil //nolint:nilerr // it is why the part waits
		}
	}
	if op.LetsGo() {
		return &composition.Stand{Done: true}, nil
	}
	if operation.Migrating(op) != "" {
		return &composition.Stand{Apply: true, Message: appliedAs(m.To, op)}, nil
	}
	return &composition.Stand{Message: waitsFor(op, move)}, nil
}

// changedBy is who led to a migration in component: whoever last changed that, unless it is as it was last rolled out and the
// Application takes new definitions by itself.
func (p *partMigrations) changedBy(component string) string {
	return lastChangedBy(p.h.app, p.last, p.on.now.Spec.Application.Spec.Components, component)
}

// Tell implements composition.Migrations.
func (p *partMigrations) Tell(_ context.Context, m composition.Move, healthy bool, message string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if op := p.on.ops[m.Operation]; op != nil && operation.Migrating(op) != "" {
		return p.on.tell(op, healthy, message)
	}
	return nil
}

// End implements composition.Migrations.
func (p *partMigrations) End(_ context.Context, m composition.Move) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil {
		return "", err
	}
	op := p.on.ops[m.Operation]
	if op == nil || op.IsTerminal() {
		return "", nil
	}
	if err := p.on.terminate(op); err != nil {
		return "", err
	}
	return waitsToEnd(op), nil
}

// partLeftOver reports whether e, which a part was before it was migrated, is let go of rather than deleted: it was migrated by
// a template that keeps what is left over.
func partLeftOver(ops map[string]*v2alpha1.Operation, e v1beta1.CompositionEntry) bool {
	if !e.Replaced || e.Retired == "" {
		return false
	}
	for _, op := range ops {
		if m := op.Spec.Migration; op.LetsGo() && keepsLeftovers(op) && m.Part == e.Path && sameType(m.From, e.Type) &&
			slices.Contains(op.Spec.Clusters, normaliseCluster(e.Cluster)) {
			return true
		}
	}
	return false
}

// inMove reports whether e is, or is in, a part that is migrating, among entries.
func inMove(entries []v1beta1.CompositionEntry, e v1beta1.CompositionEntry) bool {
	return slices.ContainsFunc(entries, func(of v1beta1.CompositionEntry) bool {
		return of.Migrating != nil && of.Retired == "" && normaliseCluster(of.Cluster) == normaliseCluster(e.Cluster) &&
			(e.Path == of.Path || strings.HasPrefix(e.Path, of.Path+"/"))
	})
}

// ReadPart is the part of a composition that entry is, as a component of the name its objects have: what it is, how it is and
// what it has. It is read, and nothing of it is applied.
func (h *AppHandler) ReadPart(ctx context.Context, appParser *appfile.Parser, af *appfile.Appfile, entry *v1beta1.CompositionEntry) (common.ApplicationComponent, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
	c := composition.PlainComponent{Path: entry.Path, Type: entry.Type, Properties: map[string]any{},
		Placement: composition.Placement{Cluster: composition.Cluster(entry.Cluster), Namespace: entry.Namespace}}
	r := &composition.Result{Settled: entry.Settled, Healthy: entry.Healthy, Failed: entry.Failed, Message: entry.Message}
	for _, in := range []struct {
		from *runtime.RawExtension
		to   *map[string]any
	}{{entry.Properties, &c.Properties}, {entry.Outputs, &r.Outputs}} {
		if in.from == nil || len(in.from.Raw) == 0 {
			continue
		}
		if err := json.Unmarshal(in.from.Raw, in.to); err != nil {
			return common.ApplicationComponent{}, nil, nil, nil, err
		}
	}
	comp, err := partComponent(c)
	if err != nil {
		return comp, nil, nil, nil, err
	}
	if len(entry.Objects) == 0 {
		if entry.Migrating != nil {
			// It was healthy when its migration began, which is what its entry says since.
			r.Healthy, r.Message = r.Settled, ""
		}
		h.statusDetails.Store(comp.Name, r.Outputs)
		_, status, output := compositionHealth(comp, entry.Cluster, entry.Namespace, r)
		return comp, status, output, nil, nil
	}
	plain := &plainParts{h: h, appParser: appParser, af: af}
	wl, _, rctx, err := plain.render(ctx, c)
	if err != nil {
		return comp, nil, nil, nil, err
	}
	status, output, outputs, _, err := h.collectHealthStatus(rctx, wl, c.Placement.Namespace, false)
	return comp, status, output, outputs, err
}
```

The Operation's controller finds the part by the entry that names the Operation, and never by the path alone. The old one is read until `migrate-component` has applied the new one:

```go
// pkg/oam/operation/migration.go
// Migrant is what op, a migration, migrates: a component, or the path of a part of one.
func Migrant(op *v2alpha1.Operation) string {
	if part := op.Spec.Migration.Part; part != "" {
		return part
	}
	return op.Spec.Target.Name
}

// PartOf is the entry of the part that op removes, or that it migrates, as the type it has now or, where was is set, as the one it
// is migrated from. It is nil where there is none, or where op is not what the part waits for.
func PartOf(ctx context.Context, cli client.Client, app *v1beta1.Application, op *v2alpha1.Operation, was bool) (*v1beta1.CompositionEntry, error) {
	trackers, err := appkeeper.NewAppResourceTracker(app).LoadTrackers(ctx, cli)
	if err != nil {
		return nil, fmt.Errorf("find what Application %s has recorded of its parts: %w", app.Name, err)
	}
	if trackers.Root == nil || len(op.Spec.Clusters) != 1 {
		return nil, nil
	}
	if PartLeaving(op) != "" {
		i := slices.IndexFunc(trackers.Root.Spec.Compositions, func(e v1beta1.CompositionEntry) bool {
			return e.Path == PartLeaving(op) && e.Leaving != nil && e.Leaving.Operation == op.Name
		})
		if i < 0 {
			return nil, nil
		}
		return &trackers.Root.Spec.Compositions[i], nil
	}
	find := func(retired string) *v1beta1.CompositionEntry {
		key := &v1beta1.CompositionEntry{Path: op.Spec.Migration.Part, Cluster: op.Spec.Clusters[0], Retired: retired}
		for i := range trackers.Root.Spec.Compositions {
			if e := &trackers.Root.Spec.Compositions[i]; resourcetracker.SameEntry(e, key) {
				return e
			}
		}
		return nil
	}
	now := find("")
	if now == nil || now.Migrating == nil || now.Migrating.Operation != op.Name {
		return nil, nil
	}
	if was && !SameType(now.Type, op.Spec.Migration.From) {
		return find(op.Spec.Migration.From), nil
	}
	return now, nil
}

// Abandoned is why op is no longer wanted: the revision app rolls out does not give the component the type op migrates it to, or
// has the component that op removes where it was. It is "" for one that is still wanted, and for one that is for neither.
func Abandoned(ctx context.Context, cli client.Client, op *v2alpha1.Operation, app *v1beta1.Application) (string, error) {
	if op.Spec.Migration == nil && !IsLeaving(op) || app.Status.LatestRevision == nil || IsLeaving(op) && app.DeletionTimestamp != nil {
		return "", nil
	}
	if m := op.Spec.Migration; m != nil && m.Part != "" {
		if e, err := PartOf(ctx, cli, app, op, false); err != nil || e != nil {
			return "", err
		}
		return fmt.Sprintf("%s is no longer to be migrated to %s", m.Part, m.To), nil
	}
	if part := PartLeaving(op); part != "" {
		if e, err := PartOf(ctx, cli, app, op, false); err != nil || e != nil || RemovalLetGo(op) || ReachedRemoval(op) {
			return "", err
		}
		return part + " is no longer to be removed", nil
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: app.Status.LatestRevision.Name}, rev); err != nil {
		return "", fmt.Errorf("get the ApplicationRevision that is rolled out: %w", err)
	}
	if err := rev.Spec.DecodeError(); err != nil {
		return "", fmt.Errorf("read ApplicationRevision %s: %w", rev.Name, err)
	}
	if IsLeaving(op) {
		return stays(ctx, cli, op, app, rev)
	}
	name, to, is := op.Spec.Target.Name, op.Spec.Migration.To, "has no such component"
	for _, c := range rev.Spec.Application.Spec.Components {
		if c.Name == name && SameType(to, c.Type) {
			return "", nil
		}
		if c.Name == name {
			is = "has it as " + c.Type
		}
	}
	return fmt.Sprintf("%s is no longer to be migrated to %s: Application %s %s", name, to, app.Name, is), nil
}
```

**A part no template covers is held** by the engine, in `reconcile` and, for one that runs once at the hub, in `askHub`. Names are compared without their version, and a definition that replaces another is the same one. A part with no records, objects, parts, Secrets or outputs, and that never settled, has made nothing and isn't held. It goes on being reconciled as the type its entry has, with the properties it last ran with. The entry is saved as unhealthy with the reason, and keeps its outputs. Where its definition has been removed, the message says that as well.

```go
// pkg/composition/retyped.go
// retypes reports whether typ is another type than the part entry is of, which
// has made something already. A component's own type is retire's concern.
func (e *Engine) retypes(ctx context.Context, entry *v1beta1.CompositionEntry, typ string) (bool, error) {
	if entry.Type == "" || !resourcetracker.IsPart(*entry) || madeNothing(entry) {
		return false, nil
	}
	same, err := e.sameType(ctx, entry.Type, typ)
	return !same, err
}

func madeNothing(entry *v1beta1.CompositionEntry) bool {
	return !entry.Settled && entry.Outputs == nil &&
		len(entry.Records) == 0 && len(entry.Objects) == 0 && len(entry.Children) == 0 && len(entry.Secrets) == 0
}

// holdType goes on reconciling a part as the type it is, with what it last ran
// with, where its composition now has it as typ: the part is not healthy until
// its author puts that back or gives the new part another name.
func (e *Engine) holdType(ctx context.Context, entry *v1beta1.CompositionEntry, typ string, outputs workflowv1alpha1.StepOutputs, p Placement) (*nodeResult, error) {
	ways := "put the type back in the composition, or give the new part another name"
	if e.Migrations != nil {
		ways = "put the type back in the composition, give the new part another name, or have an OperationTemplate that migrates the one to the other"
	}
	reason := fmt.Sprintf("can't change from %s to %s, as what it made would be left behind: %s", entry.Type, typ, ways)
	as := *e
	as.Store = heldStore{Store: e.Store, path: entry.Path, cluster: p.Cluster, reason: reason}
	as.Definitions = heldDefinitions{Definitions: e.Definitions, of: e, path: entry.Path, cluster: p.Cluster}
	out, err := as.reconcile(ctx, entry.Path, entry.Type, mapOf(entry.Properties), outputs, p)
	if err != nil {
		return nil, err
	}
	out.Healthy, out.Message, out.Next = false, reason, soonest(out.Next, e.recheck())
	if len(out.Errs) > 0 {
		// What reads the part goes on with what it last gave.
		out.Message += " (" + strings.Join(out.Errs, "; ") + ")"
		out.Errs, out.Settled, out.Outputs = nil, entry.Settled, mapOf(entry.Outputs)
	}
	if e.unanswered != nil {
		e.unanswered(entry.Path, entry.Cluster, reason)
	}
	kept := e.Store.Get(entry.Path, p.Cluster)
	if kept == nil || (!kept.Healthy && kept.Message == out.Message) {
		return out, nil
	}
	kept.Healthy, kept.Message = false, out.Message
	return out, e.Store.Save(ctx, kept)
}
```

A preview asks the same interface, with one that says every move is done, and lists the moves it was asked about:

```go
// pkg/controller/core.oam.dev/v1beta1/application/composition_plan.go
// plannedTemplates are the OperationTemplates that migrate, read once they are asked for.
type plannedTemplates struct {
	cli    client.Client
	read   bool
	unread error
	all    []*v2alpha1.OperationTemplate
}

// plannedMoves has a preview show each part that is migrated as it is once that is over, and says which those are.
type plannedMoves struct {
	*plannedTemplates
	of []composition.PlannedMigration
}
```

## A component that leaves

This is asked in the garbage collection, after it has worked out what to delete and before it deletes any of it. Three things follow from being there: it sees what is really about to go, whichever way it came about; it knows the revision each object was applied for, and so the type the component was; and a resource that waits simply stays in its tracker.

```go
// pkg/resourcekeeper/gc.go
// askWhatWaits asks which of what Finalize would delete, or the owner as it was moved, is to wait.
func (h *gcHandler) askWhatWaits(ctx context.Context) error {
	ctx = h.asRequester(ctx)
	var doomed []Doomed
	for _, rt := range append(append([]*v1beta1.ResourceTracker{}, h._historyRTs...), h._currentRT, h._rootRT) {
		if rt == nil {
			continue
		}
		stays := rt.GetDeletionTimestamp() == nil
		if stays && h.cfg.moved == nil || !stays && !meta.FinalizerExists(rt, resourcetracker.Finalizer) {
			continue
		}
		for _, mr := range rt.Spec.ManagedResources {
			if stays && (mr.Deleted || !h.cfg.moved(mr)) {
				continue
			}
			entry := h.cache.get(ctx, mr)
			// One that cannot be read is not deleted either.
			if entry.gcExecutorRT != rt || entry.err != nil || !entry.exists || entry.obj.GetDeletionTimestamp() != nil {
				continue
			}
			deletes, err := h.deletes(rt, mr, entry.obj)
			if err != nil {
				return err
			}
			if deletes {
				doomed = append(doomed, Doomed{Tracker: rt, Resource: mr, Object: entry.obj})
			}
		}
	}
	var err error
	h.waits, err = h.cfg.wait(resourcetracker.Trackers{Root: h._rootRT, Current: h._currentRT, History: h._historyRTs, ComponentRevision: h._crRT}, doomed)
	return err
}

// deletes reports whether collecting obj, which rt records as mr, deletes it, rather than leaves it to those who share it or
// to nobody.
func (h *gcHandler) deletes(rt *v1beta1.ResourceTracker, mr v1beta1.ManagedResource, obj *unstructured.Unstructured) (bool, error) {
	if mr.SkipGC || h.owner.Orphaning() {
		return false, nil
	}
	if by := obj.GetAnnotations()[oam.AnnotationAppSharedBy]; by != "" && apply.RemoveSharer(by, h.owner.Key()) != "" {
		return false, nil
	}
	if h.policies.GarbageCollect != nil {
		if orphan, _ := h.policies.GarbageCollect.FindDeleteOption(obj); orphan {
			return false, nil
		}
	}
	if h.cfg.keep == nil {
		return true, nil
	}
	keep, err := h.cfg.keep(rt, mr, obj)
	return !keep, err
}

func (h *gcHandler) deleteManagedResource(ctx context.Context, mr v1beta1.ManagedResource, rt *v1beta1.ResourceTracker) error {
	entry := h.cache.get(h.asReaderOf(ctx, mr), mr)
	if entry.gcExecutorRT != rt {
		return nil
	}
	if entry.err != nil {
		return entry.err
	}
	if !entry.exists {
		return nil
	}
	if h.waits != nil && h.waits(mr) {
		return nil
	}
	if h.cfg.keep != nil && !mr.SkipGC {
		keep, err := h.cfg.keep(rt, mr, entry.obj)
		if err != nil {
			return err
		}
		mr.SkipGC = keep
	}
	// a copy: a retry overwrites it. A delete held by BeforeDelete leaves the resource, so its
	// tracker keeps its finalizer and garbage collection reports unfinished until a later pass
	// deletes it.
	if _, err := deleteManagedResourceWithRetry(CollectContext(h.asOwnerOf(ctx, entry.obj), entry.obj, h.owner), h.Client, mr, entry.obj.DeepCopy(), h.owner, h.policies.GarbageCollect, true, h.opts.BeforeDelete); err != nil {
		return err
	}
	// Keep this pass's dependency snapshot stable. The next Sweep must read
	// again before deciding whether to retain the tracker finalizer.
	entry.refreshBeforeSweep = true
	return nil
}
```

- It is asked **even where nothing is to be deleted**, so that what the status says is cleared.
- What it is asked about is all that trackers being deleted have, and, for a component a placement took off a cluster, what the trackers that stay have of it.
- A resource that waits leaves its tracker, and that tracker's finalizer, in place. One that is to be kept has `SkipGC` set and is released.

```go
// pkg/controller/core.oam.dev/v1beta1/application/leaving.go
// leavingsOf is nil where nothing of h's Application waits for an Operation: Operations are off, it is the platform's own, or
// the hub keeps no ApplicationRevisions, which say what a component was.
func (h *AppHandler) leavingsOf(ctx context.Context) *leavings {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || DisableAllApplicationRevision || h.app.Namespace == oam.SystemDefinitionNamespace {
		return nil
	}
	l := &leavings{ctx: multicluster.ContextWithClusterName(ctx, multicluster.ClusterLocalName), cli: h.Client, app: h.app, services: h.services, parts: h.partRemovals, waits: map[string]bool{}}
	l.stored, _ = originalAppFrom(ctx)
	if h.currentAppRev != nil {
		l.now = h.currentAppRev.Name
	} else if latest := h.app.Status.LatestRevision; latest != nil {
		l.now = latest.Name
	}
	if h.apiReader != nil {
		l.cli = cache.PastCache(h.Client, h.apiReader)
	}
	return l
}

// leavings are the components of an Application that a pass of the garbage collection is about to take out of a cluster, and
// the Operations they wait for, one for each. A nil one holds nothing.
type leavings struct {
	// ctx is the reconcile's, in which KubeVela acts as itself.
	ctx context.Context //nolint:containedctx // the pass that asks acts as the Application's requester
	cli client.Client
	app *v1beta1.Application
	// stored is app as the reconcile read it, and services are what is placed in it.
	stored   *v1beta1.Application
	services []common.ApplicationComponentStatus

	// parts are those of compositions that leave.
	parts *partRemovals

	trackers   resourcetracker.Trackers
	revisions  []v1beta1.ApplicationRevision
	templates  []*v2alpha1.OperationTemplate
	migrations []*v2alpha1.OperationTemplate
	ops        map[string]*v2alpha1.Operation
	moves      map[string]*v2alpha1.Operation

	// now is the revision that is rolled out.
	now string
	// composed are the compositions that are to go. Their #delete is run by KubeVela itself, ahead of the garbage collection.
	composed []v1beta1.CompositionEntry

	// waits are the resources that stay as they are, by key.
	waits map[string]bool
	// asked is whether waits is known.
	asked bool
}

// movedOff reports whether mr, which a tracker that stays has, is of a component that placement took off mr's cluster. The hub
// has to have that stored: an Operation reads there whether its component is back.
func (l *leavings) movedOff(mr v1beta1.ManagedResource) bool {
	if l.app.DeletionTimestamp != nil || l.stored == nil || mr.Component == "" {
		return false
	}
	since, moved := operation.Moved(l.app, mr.Component, mr.Cluster)
	was, stored := operation.Moved(l.stored, mr.Component, mr.Cluster)
	// A step that names clusters itself may have put it there in this run.
	return moved && stored && since.Equal(&was) && !slices.ContainsFunc(l.services, func(s common.ApplicationComponentStatus) bool {
		return s.Name == mr.Component && normaliseCluster(s.Cluster) == normaliseCluster(mr.Cluster)
	})
}

// due reports whether mr, which moves, is to go now, or has an Operation already. It goes once the component is up where it went,
// which it is when the workflow has succeeded.
func (l *leavings) due(mr v1beta1.ManagedResource) bool {
	if wf := l.app.Status.Workflow; wf != nil && wf.Finished && wf.Phase == workflowv1alpha1.WorkflowStateSucceeded {
		return true
	}
	for _, op := range l.ops {
		if left := operation.LeftOf(op); !op.IsTerminal() && left.Component == mr.Component && left.Cluster == normaliseCluster(mr.Cluster) {
			return true
		}
	}
	return false
}

// frees reports whether mr, of a component that placement took off mr's cluster, may be deleted.
func (l *leavings) frees(mr v1beta1.ManagedResource) bool {
	return l == nil || l.asked && l.movedOff(mr) && l.due(mr) && !l.has(mr)
}

// movedAway reports whether mr is of a component that placement took off mr's cluster, where it is only until it is removed.
func (h *AppHandler) movedAway(mr v1beta1.ManagedResource) bool {
	_, moved := operation.Moved(h.app, mr.Component, mr.Cluster)
	return moved
}

// takeBack ends the Operations of components that are placed where they were after all.
func (l *leavings) takeBack() error {
	if l.app.DeletionTimestamp != nil {
		return nil
	}
	for _, op := range l.ops {
		if op.IsTerminal() || operation.RemovalLetGo(op) {
			continue
		}
		why, err := operation.Abandoned(l.ctx, l.cli, op, l.app)
		if err != nil {
			return err
		}
		if why != "" {
			if err := operation.EndOperation(l.ctx, l.cli, l.app, op); err != nil {
				return err
			}
		}
	}
	return nil
}

// leaver is a component that leaves, and what of it is about to be deleted.
type leaver struct {
	operation.Left
	// made is when the newest of it was created.
	made metav1.Time
	// placed is when the newest tracker that has it there was created, as the Application was rolled out, or when placement took
	// it off the cluster.
	placed metav1.Time
	// generation is of the Application, when it was last dispatched there.
	generation int64
	keys       []string
}

// leavers are the components that doomed has all of what they are somewhere of, in order.
func (l *leavings) leavers(doomed []resourcekeeper.Doomed) ([]*leaver, error) {
	var out []*leaver
	for i := range doomed {
		d := &doomed[i]
		left, err := l.left(d)
		if err != nil {
			return nil, err
		}
		if left == nil {
			continue
		}
		at := slices.IndexFunc(out, func(of *leaver) bool { return samePlace(of.Left, *left) })
		if at < 0 {
			at, out = len(out), append(out, &leaver{Left: *left})
		}
		of := out[at]
		of.keys = append(of.keys, d.Resource.ResourceKey())
		if g := d.Tracker.Spec.ApplicationGeneration; g > of.generation {
			of.generation, of.Is.Revision = g, left.Is.Revision
		}
		if made := d.Object.GetCreationTimestamp(); of.made.Before(&made) {
			of.made = made
		}
		if placed := d.Tracker.CreationTimestamp; of.placed.Before(&placed) {
			of.placed = placed
		}
		if l.movedOff(d.Resource) {
			if since, _ := operation.Moved(l.app, d.Resource.Component, d.Resource.Cluster); of.placed.Before(&since) {
				of.placed = since
			}
		}
	}
	for _, of := range out {
		of.Is.Revision = l.askedFor(of.Left)
	}
	return out, nil
}

// samePlace reports whether a and b are the same component in the same place, whichever revision put it there.
func samePlace(a, b operation.Left) bool {
	b.Is.Revision = a.Is.Revision
	return a == b
}

// askedFor is the revision that left's Operation is for. That is a later one than left has once what that one had is gone, and
// the rest has yet to go.
func (l *leavings) askedFor(left operation.Left) string {
	rev := left.Is.Revision
	n, _ := oamutil.ExtractRevisionNum(rev, "-")
	for _, op := range l.ops {
		of := operation.LeftOf(op)
		if m, err := oamutil.ExtractRevisionNum(of.Is.Revision, "-"); err == nil && m > n && samePlace(of, left) {
			rev, n = of.Is.Revision, m
		}
	}
	return rev
}

// going is what is to go of component itself in cluster: what the trackers that go have, what is left where it was moved from,
// and the composition it is.
func (l *leavings) going(component, cluster string) []v1beta1.ManagedResource {
	var out []v1beta1.ManagedResource
	for _, rt := range append(slices.Clone(l.trackers.History), l.trackers.Current, l.trackers.Root) {
		if rt == nil {
			continue
		}
		for i := range rt.Spec.ManagedResources {
			mr := &rt.Spec.ManagedResources[i]
			if rt.DeletionTimestamp == nil && !l.movedOff(*mr) {
				continue
			}
			if operation.IsPrimary(mr) && mr.Component == component && (cluster == "" || normaliseCluster(mr.Cluster) == cluster) {
				out = append(out, *mr)
			}
		}
	}
	for _, e := range l.composed {
		if e.Path == component && (cluster == "" || normaliseCluster(e.Cluster) == cluster) {
			out = append(out, resourcetracker.CompositionResource(e))
		}
	}
	return out
}

// home is the one cluster that component goes from, or "" where that is none or several.
func (l *leavings) home(component string) string {
	home := ""
	for _, mr := range l.going(component, "") {
		if in := normaliseCluster(mr.Cluster); home != "" && home != in {
			return ""
		} else {
			home = in
		}
	}
	return home
}

// namespaceOf is where the component that mr is of was placed, was being what it had in the cluster.
func (l *leavings) namespaceOf(was []v1beta1.ManagedResource, mr *v1beta1.ManagedResource) string {
	var twice, all []string
	for i := range was {
		if was[i].Namespace == "" {
			continue
		}
		all = append(all, was[i].Namespace)
		if slices.ContainsFunc(was, func(o v1beta1.ManagedResource) bool { return operation.Twins(&o, &was[i]) }) {
			twice = append(twice, was[i].Namespace)
		}
	}
	from := all
	if len(twice) > 0 {
		if slices.Contains(twice, mr.Namespace) {
			return mr.Namespace
		}
		from = twice
	}
	switch {
	case len(from) == 0:
		return ""
	case slices.Contains(from, l.app.Namespace):
		return l.app.Namespace
	}
	return from[0]
}

// nowRevision is the revision that is rolled out.
func (l *leavings) nowRevision() *v1beta1.ApplicationRevision {
	if rt := l.trackers.Current; rt != nil {
		if rev := revisionIn(l.revisions, rt.Labels[oam.LabelAppRevision]); rev != nil && rev.Spec.DecodeError() == nil {
			return rev
		}
	}
	return &v1beta1.ApplicationRevision{Spec: v1beta1.ApplicationRevisionSpec{ApplicationRevisionCompressibleFields: v1beta1.ApplicationRevisionCompressibleFields{Application: *l.app}}}
}

// migrated reports whether an Operation took left's component to the type now, or a template would have.
func (l *leavings) migrated(left *operation.Left, now string) (bool, error) {
	for _, op := range l.moves {
		if op.Spec.Target.Name == left.Component && slices.Contains(op.Spec.Clusters, left.Cluster) && sameType(op.Spec.Migration.From, left.Is.Type) {
			return true, nil
		}
	}
	tmpl, err := operation.PickMigration(l.migrations, left.Is.Type, now)
	return tmpl != nil, err
}

// holdNeeded has what left depends on, directly or not, wait with it: what of that is about to go from the same cluster, or from
// others if the component is not in that one.
func (l *leavings) holdNeeded(left operation.Left, doomed []resourcekeeper.Doomed) {
	rev := revisionIn(l.revisions, left.Is.Revision)
	if rev == nil {
		return
	}
	app := &rev.Spec.Application
	needs := []string{left.Component}
	all := sources.Dependencies(app.Spec.Components, app.Annotations)
	for i := 0; i < len(needs); i++ {
		for _, d := range all {
			if d.Component == needs[i] && !slices.Contains(needs, d.DependsOn) {
				needs = append(needs, d.DependsOn)
			}
		}
	}
	for _, need := range needs[1:] {
		here := func(d resourcekeeper.Doomed) bool {
			return d.Resource.Component == need && normaliseCluster(d.Resource.Cluster) == left.Cluster
		}
		anywhere := !slices.ContainsFunc(doomed, here)
		for _, d := range doomed {
			if here(d) || anywhere && d.Resource.Component == need {
				l.waits[d.Resource.ResourceKey()] = true
			}
		}
	}
}

func leavingState(reason string) common.LeavingState {
	switch reason {
	case tenancy.RemovalOperationFailed, tenancy.RemovalRestartRefused:
		return common.LeavingFailed
	case tenancy.RemovalOperationRefused:
		return common.LeavingRefused
	}
	return common.LeavingWaiting
}

// sayHeld says in a condition what of held needs somebody first, or else what the first waits for.
func sayHeld(app *v1beta1.Application, held []common.LeavingComponent) {
	status := &app.Status
	if len(held) == 0 {
		if status.GetCondition(tenancy.ConditionComponentRemovalHeld).Status == corev1.ConditionTrue {
			status.SetConditions(condition.Condition{Type: tenancy.ConditionComponentRemovalHeld, Status: corev1.ConditionFalse, LastTransitionTime: metav1.Now(), Reason: tenancy.RemovalReleased})
		}
		return
	}
	at := max(0, slices.IndexFunc(held, func(c common.LeavingComponent) bool { return c.State != common.LeavingWaiting }))
	reason := map[common.LeavingState]condition.ConditionReason{common.LeavingWaiting: tenancy.RemovalWaitingForOperation,
		common.LeavingFailed: tenancy.RemovalOperationFailed, common.LeavingRefused: tenancy.RemovalOperationRefused}[held[at].State]
	what := held[at].Component
	if held[at].Part != "" {
		what = held[at].Part
	}
	message := fmt.Sprintf("%s is still in cluster %s: %s", what, held[at].Cluster, held[at].Message)
	if more := len(held) - 1; more > 0 {
		message += fmt.Sprintf(" (and %d more in status.leaving)", more)
	}
	status.SetConditions(condition.Condition{Type: tenancy.ConditionComponentRemovalHeld, Status: corev1.ConditionTrue, LastTransitionTime: metav1.Now(), Reason: reason, Message: message})
}
```

| Question | Where it is answered |
|---|---|
| Is only a part of the component going, a trait say? | `left`: nil where the component itself stays (`operation.Placed`) |
| Is the same component going from one namespace and staying in another? | `operation.Twins` |
| Did it change type, with a migration that covers it? | `migrated`: then this hook leaves it alone |
| What does it need to go on working while it waits? | `holdNeeded`: what it depends on, directly or not, waits too |
| Was it put back? | `takeBack` ends the Operation |
| Has placement moved it to another cluster? | `movedOff`, from the Application's `status.placements`, then `due`: it goes once the workflow has succeeded, so it is up where it went first |
| Is the namespace going, or is the Application orphaning? | `nothingWaits`: nothing does, since no Operation could be created there |

```go
// pkg/oam/operation/leaving.go
// shipped reports whether a crate or an addon installed tmpl, which KubeVela marks as it installs it. Only whoever may write
// templates in vela-system could mark one of their own, and it then goes after the platform's rather than before.
func shipped(tmpl *v2alpha1.OperationTemplate) bool {
	l := tmpl.Labels
	return l[types.LabelDefinitionCrate] != "" || l[oam.LabelAddonName] != "" || strings.HasPrefix(l[oam.LabelAppName], addonutil.AddonAppPrefix)
}

// PickComponentRemoval is the one of all, which are for the removal of components, for one of type typ, or nil. The platform's
// own goes before one that a crate or an addon installed.
func PickComponentRemoval(all []*v2alpha1.OperationTemplate, typ string) (*v2alpha1.OperationTemplate, error) {
	found := componentRemovalsFor(all, typ)
	if len(found) > 1 {
		return nil, severalFor(found, componentOf(typ))
	}
	if len(found) == 0 {
		return nil, nil
	}
	return found[0], nil
}

func componentRemovalsFor(all []*v2alpha1.OperationTemplate, typ string) []*v2alpha1.OperationTemplate {
	var own, theirs []*v2alpha1.OperationTemplate
	for _, t := range all {
		switch {
		case !isFor(t, typ):
		case shipped(t):
			theirs = append(theirs, t)
		default:
			own = append(own, t)
		}
	}
	if len(own) == 0 {
		return theirs
	}
	return own
}

// LeavingHoldersOf are the templates that hold what app's status says is leaving: those of the Operations, or those for its type
// where there is no Operation yet.
func LeavingHoldersOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) ([]*v2alpha1.OperationTemplate, error) {
	var all, out []*v2alpha1.OperationTemplate
	add := func(of ...*v2alpha1.OperationTemplate) {
		for _, t := range of {
			if !slices.ContainsFunc(out, func(o *v2alpha1.OperationTemplate) bool { return o.Name == t.Name }) {
				out = append(out, t)
			}
		}
	}
	for _, l := range app.Status.Leaving {
		op := &v2alpha1.Operation{}
		if l.Operation != "" {
			err := cli.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: l.Operation}, op)
			if err != nil && !apierrors.IsNotFound(err) {
				return nil, err
			}
			if err == nil {
				if RemovalLetGo(op) {
					continue
				}
				tmpl, err := holderOf(ctx, cli, op)
				if err != nil {
					return nil, err
				}
				if tmpl != nil {
					add(tmpl)
				}
				continue
			}
		}
		if all == nil {
			var err error
			if all, err = ComponentRemovals(ctx, cli); err != nil {
				return nil, err
			}
		}
		add(componentRemovalsFor(all, l.Type)...)
	}
	return out, nil
}

// NewLeaving is the Operation that runs, with the OperationTemplate called template, before what left has is deleted. It is in
// app's namespace and outlives app. again tells apart those for a component that one revision dispatched and that left more
// than once.
func NewLeaving(template string, app *v1beta1.Application, left Left, again int) *v2alpha1.Operation {
	return newLeaving(template, leavingName(app, left.Component, left.Cluster, left.Is.Namespace, left.Is.Revision, strconv.Itoa(again)), app, left)
}

// LeavingOf are the Operations for components of app that leave a cluster, by name.
func LeavingOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) (map[string]*v2alpha1.Operation, error) {
	return leavingWhere(ctx, cli, app, func(op *v2alpha1.Operation) bool { return PartLeaving(op) == "" })
}

// LeavingWaits is what keeps cluster as it is while components of app leave it, or "": their Operations that have yet to let them
// go, or that could not be created.
func LeavingWaits(ctx context.Context, cli client.Reader, app *v1beta1.Application, cluster string) (string, error) {
	ops, err := leavingWhere(ctx, cli, app, func(*v2alpha1.Operation) bool { return true })
	if err != nil {
		return "", err
	}
	listed := map[string]bool{}
	for _, l := range app.Status.Leaving {
		if clusterName(l.Cluster) != clusterName(cluster) {
			continue
		}
		if l.State == common.LeavingRefused {
			return l.Message, nil
		}
		listed[l.Operation] = true
	}
	for _, name := range slices.Sorted(maps.Keys(ops)) {
		op := ops[name]
		left := LeftOf(op)
		if clusterName(left.Cluster) != clusterName(cluster) || RemovalLetGo(op) || endedBy(op, app) {
			continue
		}
		since, moved := Moved(app, left.Component, cluster)
		// One that is over may have been for an earlier time.
		if !op.IsTerminal() || listed[name] || moved && !op.CreationTimestamp.Before(&since) {
			return standing(op).Message, nil
		}
	}
	for _, p := range app.Status.Placements {
		if since, moved := Moved(app, p.Component, cluster); moved && time.Since(since.Time) < aboutToAsk {
			return "component " + p.Component + " is about to leave", nil
		}
	}
	return "", nil
}

// PlacementsOf are the clusters that op's target is in. For a component that leaves one, that is where it leaves.
func PlacementsOf(ctx context.Context, cli client.Client, app *v1beta1.Application, op *v2alpha1.Operation) ([]Placement, error) {
	if op.Spec.Migration != nil && op.Spec.Migration.Part != "" || PartLeaving(op) != "" {
		// A part that runs once at the hub is there whether or not its component is.
		e, err := PartOf(ctx, cli, app, op, false)
		if err != nil || e == nil {
			return nil, err
		}
		return []Placement{{Cluster: clusterName(e.Cluster), Recorded: e.Cluster, Namespaces: []string{e.Namespace}}}, nil
	}
	placements, err := Placements(ctx, cli, app, op.Spec.Target)
	if err != nil || !IsLeaving(op) {
		return placements, err
	}
	left := LeftOf(op)
	for _, p := range placements {
		if p.Cluster != left.Cluster {
			continue
		}
		if p.Namespaces = nil; left.Is.Namespace != "" {
			p.Namespaces = []string{left.Is.Namespace}
		}
		return []Placement{p}, nil
	}
	return nil, nil
}

// Moved reports whether app's placement took component off cluster, where it is until it is removed, and since when. One with no
// time may be on the cluster for another reason still, and has not moved.
func Moved(app *v1beta1.Application, component, cluster string) (metav1.Time, bool) {
	var since metav1.Time
	moved := false
	for _, p := range app.Status.Placements {
		if component == "" || p.Component != component {
			continue
		}
		if slices.Contains(p.Clusters, clusterName(cluster)) {
			return metav1.Time{}, false
		}
		if at, settled := p.LeavingSince[clusterName(cluster)]; settled && slices.Contains(p.Leaving, clusterName(cluster)) {
			moved = true
			if since.Before(&at) {
				since = at
			}
		}
	}
	return since, moved
}

// Twins reports whether a and b are the same but for their namespaces, as what a component has is where it is placed twice.
func Twins(a, b *v1beta1.ManagedResource) bool {
	return a.Namespace != "" && b.Namespace != "" && a.Namespace != b.Namespace && a.Name == b.Name && a.GroupVersionKind().GroupKind() == b.GroupVersionKind().GroupKind()
}

// IsPrimary reports whether mr is of a component itself, rather than of a trait of it, which may be kept in another cluster.
func IsPrimary(mr *v1beta1.ManagedResource) bool {
	return !mr.Deleted && mr.Component != "" && (mr.Trait == "" || mr.Trait == definition.AuxiliaryWorkload)
}

// Placed is what app's trackers have component as, in cluster, for the revision that is rolled out. That is nothing where app's
// placement took it off the cluster.
func Placed(app *v1beta1.Application, trackers resourcetracker.Trackers, component, cluster string) []v1beta1.ManagedResource {
	var out []v1beta1.ManagedResource
	if _, moved := Moved(app, component, cluster); moved {
		return nil
	}
	add := func(rt *v1beta1.ResourceTracker, is func(*v1beta1.ManagedResource) bool) {
		if rt == nil || rt.DeletionTimestamp != nil {
			return
		}
		for i := range rt.Spec.ManagedResources {
			if mr := &rt.Spec.ManagedResources[i]; IsPrimary(mr) && mr.Component == component && clusterName(mr.Cluster) == clusterName(cluster) && is(mr) {
				out = append(out, *mr)
			}
		}
	}
	add(trackers.Current, func(*v1beta1.ManagedResource) bool { return true })
	now := rolledOut(app, trackers)
	if trackers.Current != nil {
		add(trackers.Root, func(mr *v1beta1.ManagedResource) bool { return RecordedFor(trackers.Root, mr) == now })
	}
	if trackers.Root != nil && trackers.Root.DeletionTimestamp == nil && now != "" {
		for _, e := range trackers.Root.Spec.Compositions {
			if e.Path == component && clusterName(e.Cluster) == clusterName(cluster) && e.AppRevision == now && e.Retired == "" {
				out = append(out, resourcetracker.CompositionResource(e))
			}
		}
	}
	return out
}

// stays is why op no longer removes its component: app, which rolls out rev, has it where it was. It is "" while that is not so.
func stays(ctx context.Context, cli client.Client, op *v2alpha1.Operation, app *v1beta1.Application, rev *v1beta1.ApplicationRevision) (string, error) {
	trackers, err := appkeeper.NewAppResourceTracker(app).LoadTrackers(ctx, cli)
	if err != nil {
		return "", fmt.Errorf("find where Application %s is dispatched: %w", app.Name, err)
	}
	left := LeftOf(op)
	for _, c := range rev.Spec.Application.Spec.Components {
		if c.Name == left.Component && Back(app, trackers, left, c.Type) {
			return fmt.Sprintf("%s is no longer to be removed from cluster %s: Application %s has it there again", left.Component, left.Cluster, app.Name), nil
		}
	}
	return "", nil
}

// Back reports whether left, which is of app, that is not being deleted, is placed where it was after all, as trackers have it.
// now is the type the component is of.
func Back(app *v1beta1.Application, trackers resourcetracker.Trackers, left Left, now string) bool {
	return SameType(left.Is.Type, now) && slices.ContainsFunc(Placed(app, trackers, left.Component, left.Cluster), func(mr v1beta1.ManagedResource) bool {
		return mr.Namespace == left.Is.Namespace || left.Is.Namespace == ""
	})
}

// RecordedFor is the revision that mr was applied for, as rt has it, or "". The root tracker outlives revisions, so there it
// is what the resource itself says.
func RecordedFor(rt *v1beta1.ResourceTracker, mr *v1beta1.ManagedResource) string {
	if rt.Spec.Type != v1beta1.ResourceTrackerTypeRoot {
		return rt.Labels[oam.LabelAppRevision]
	}
	obj, err := mr.ToUnstructuredWithData()
	if err != nil {
		return ""
	}
	return obj.GetLabels()[oam.LabelAppRevision]
}
```

**The name** is `remove-<app>-<component>` with a hash of the Application's UID, the component, the cluster, the namespace, the revision and `again`. `again` starts at 0 and counts up past each Operation of that name that was for an earlier time the component left (`overBefore`), which is how a component that comes back and leaves again gets a new one.

**The platform's own template goes before one that came with an addon or a crate.** Which is which is told by the labels KubeVela puts on what it installs (`shipped`).

### A part that leaves its composition

As with a [migration](#a-part-inside-a-composition), `pkg/composition` knows nothing of Operations. It asks an interface, and the Application's controller answers:

```go
// pkg/composition/removal.go
// Leave is a part that is to be deleted, at one placement.
type Leave struct {
	// Type is the part's, without a version.
	Path, Cluster, Namespace, Type string
	v1beta1.CompositionLeaving
}

// Removals hold parts that are to be deleted until what runs first has.
type Removals interface {
	// Plan completes l, or reports that nothing runs before it.
	Plan(ctx context.Context, l *Leave) (bool, error)
	// Stand starts what runs before l where it has yet to be, and says what l
	// waits for, or "" once it may go.
	Stand(ctx context.Context, l Leave) (string, error)
	// End has what runs before l, which is wanted again, end. It says what is
	// still to end, or "" once it is over.
	End(ctx context.Context, l Leave) (string, error)
}

// planned completes what is to run before entry, a part, is deleted, or reports
// that nothing is: its composition is what the hook of a component is for, a
// migration looks after what a part was, and nothing is lost of what stays.
func (e *Engine) planned(ctx context.Context, entry *v1beta1.CompositionEntry) (*Leave, bool, error) {
	if e.Removals == nil || !resourcetracker.IsPart(*entry) || entry.Retired != "" {
		return nil, false, nil
	}
	own := e.unshared(entry)
	if len(entry.Records) > 0 && (entry.Orphan || len(own.Records) == 0) {
		return nil, false, nil
	}
	l := leaveOf(entry)
	if l.Since.IsZero() {
		l.Since = metav1.NewTime(e.now())
	}
	ok, err := e.Removals.Plan(ctx, &l)
	return &l, ok, err
}

// awaitRemoval is what entry, which is to be deleted, waits for, or "". Once
// that lets go of it, nothing holds it again.
func (e *Engine) awaitRemoval(ctx context.Context, entry *v1beta1.CompositionEntry) (string, error) {
	if e.Removals == nil || entry.Leaving != nil && entry.Leaving.LetGo {
		return "", nil
	}
	if entry.Leaving == nil || entry.Leaving.Operation == "" {
		l, ok, err := e.planned(ctx, entry)
		if err != nil || !ok {
			return "", err
		}
		entry.Leaving = &l.CompositionLeaving
		if err := e.Store.Save(ctx, entry); err != nil {
			return "", err
		}
	}
	waits, err := e.Removals.Stand(ctx, leaveOf(entry))
	if err != nil || waits != "" {
		return waits, err
	}
	entry.Leaving.LetGo = true
	return "", e.Store.Save(ctx, entry)
}

// takeBack ends what runs before entry is deleted, now that it is wanted again.
// It says what is still to end, or "".
func (e *Engine) takeBack(ctx context.Context, entry *v1beta1.CompositionEntry) (string, error) {
	if entry == nil || entry.Leaving == nil {
		return "", nil
	}
	if e.Removals != nil && entry.Leaving.Operation != "" {
		if waits, err := e.Removals.End(ctx, leaveOf(entry)); err != nil || waits != "" {
			return waits, err
		}
	}
	entry.Leaving = nil
	return "", e.Store.Save(ctx, entry)
}
```

- **Where it has got to is in the part's own entry**, as `leaving`: when it was dropped, the revision that last had it, its Operation and, once that is past `remove-target`, `letGo`. Nothing holds it again after that, even where its `#delete` then fails.
- **A part that is dropped is deleted after the rollout, not during it.** The composition is done with it at once, so that its other parts go on, and `PruneDropped` deletes those that were dropped in the reverse of the order they were made. Where nothing waits, a part is deleted in the rollout as before.
- **`takeBack` comes first in a reconcile.** A part that is wanted again has its Operation ended before anything else is done to it.
- **A delete that stops half way leaves the composition unsettled**, so that `#apply` runs again, and makes again what had gone, if the component is put back.

```go
// pkg/composition/removal.go
// holdsIn reports whether something runs before the part at path in cluster, or
// one in it, is deleted.
func (e *Engine) holdsIn(ctx context.Context, path, cluster string) (bool, error) {
	entry := e.Store.Get(path, cluster)
	if e.Removals == nil || entry == nil {
		return false, nil
	}
	if _, ok, err := e.planned(ctx, entry); err != nil || ok {
		return ok, err
	}
	for _, c := range entry.Children {
		if ok, err := e.holdsIn(ctx, path+"/"+c.Name, clusterOf(entry, c)); err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// drop has entry's child c, which was its part number order, be deleted by
// PruneDropped. A hub-only part is, once the last placement asking for it
// drops it.
func (e *Engine) drop(ctx context.Context, entry *v1beta1.CompositionEntry, c v1beta1.CompositionChild, order int) error {
	path := entry.Path + "/" + c.Name
	mark := func(of *Engine, cluster string) error {
		part := of.Store.Get(path, cluster)
		if part == nil || part.Leaving != nil {
			return nil
		}
		part.Leaving = &v1beta1.CompositionLeaving{Since: metav1.NewTime(e.now()), Dropped: true, Order: order}
		// What it was is known now, and may not be once the rollout is over.
		l, ok, err := of.planned(ctx, part)
		if err != nil {
			return err
		}
		if l != nil {
			part.Leaving.Revision = l.Revision
		}
		if ok {
			part.Leaving.Operation = l.Operation
		}
		return of.Store.Save(ctx, part)
	}
	if c.HubOnly {
		return e.leaveHub(ctx, path, entry.Cluster, func(hub *Engine) error { return mark(hub, hubCluster) })
	}
	return mark(e, entry.Cluster)
}

// PruneDropped deletes the parts that their compositions no longer have, once
// what runs first has, and those made before them after that.
func (e *Engine) PruneDropped(ctx context.Context) (*DeleteResult, error) {
	return e.pruneDroppedOf(ctx, func(v1beta1.CompositionEntry) bool { return true })
}

func (e *Engine) pruneDroppedOf(ctx context.Context, those func(v1beta1.CompositionEntry) bool) (*DeleteResult, error) {
	res := &DeleteResult{}
	of := map[[2]string][]v1beta1.CompositionEntry{}
	var in [][2]string
	for _, part := range e.Store.List() {
		if !isDropped(part) || !those(part) {
			continue
		}
		at := [2]string{parentOf(part.Path), Cluster(part.Cluster)}
		if of[at] == nil {
			in = append(in, at)
		}
		of[at] = append(of[at], part)
	}
	slices.SortFunc(in, func(a, b [2]string) int { return slices.Compare(a[:], b[:]) })
	for _, at := range in {
		parts := of[at]
		slices.SortFunc(parts, byDrop)
		for i := len(parts) - 1; i >= 0; i-- {
			held := len(res.Held)
			if err := e.pruneDropped(ctx, parts[i], res); err != nil {
				return res, err
			}
			if len(res.Held) > held {
				break
			}
		}
	}
	return res, nil
}
```

```go
// pkg/controller/core.oam.dev/v1beta1/application/part_removal.go
// partRemovals are the Operations that run before parts of the Application's compositions are deleted, each named by the entry
// of the part it is for.
type partRemovals struct {
	// ctx is the reconcile's, in which KubeVela acts as itself.
	ctx context.Context //nolint:containedctx // the compositions run as the Application's requester
	h   *AppHandler
	cli client.Client

	mu sync.Mutex
	// read is whether what follows is known.
	read bool
	// free is whether nothing waits.
	free      bool
	ops       map[string]*v2alpha1.Operation
	templates []*v2alpha1.OperationTemplate
	revisions []v1beta1.ApplicationRevision
	// holds are how those asked about in this reconcile stand, by the name of their Operation.
	holds map[string]operation.Hold
}

// findPartRemovals is nil where nothing waits for an Operation: see leavingsOf.
func (h *AppHandler) findPartRemovals(ctx context.Context) *partRemovals {
	gate := utilfeature.DefaultMutableFeatureGate
	if !gate.Enabled(features.EnableOperations) || !gate.Enabled(features.EnableCompositions) || DisableAllApplicationRevision ||
		h.app.Namespace == oam.SystemDefinitionNamespace || oam.HasRecordOwner(ctx) {
		return nil
	}
	p := &partRemovals{ctx: multicluster.ContextWithClusterName(ctx, multicluster.ClusterLocalName), h: h, cli: h.Client, holds: map[string]operation.Hold{}}
	if h.apiReader != nil {
		p.cli = cache.PastCache(h.Client, h.apiReader)
	}
	return p
}

// revision is the one that last had the part at path in cluster, or the newest there is that has its component.
func (p *partRemovals) revision(path, cluster string) string {
	root := rootOf(path)
	has := func(name string) bool {
		rev := revisionIn(p.revisions, name)
		if rev == nil {
			return false
		}
		_, there := typeIn(rev, root)
		return there
	}
	if wf := p.h.app.Status.Workflow; p.h.app.DeletionTimestamp == nil && wf != nil && !wf.Finished {
		if last := operation.LastFinished(p.revisions); last != nil && has(last.Name) {
			return last.Name
		}
	}
	if e := p.h.resourceKeeper.Compositions().Get(root, cluster); e != nil && has(e.AppRevision) {
		return e.AppRevision
	}
	for _, rev := range slices.Backward(p.revisions) {
		if has(rev.Name) {
			return rev.Name
		}
	}
	return ""
}

// Plan implements composition.Removals.
func (p *partRemovals) Plan(_ context.Context, l *composition.Leave) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil || p.free {
		return false, err
	}
	if l.Revision == "" || revisionIn(p.revisions, l.Revision) == nil {
		l.Revision = p.revision(l.Path, l.Cluster)
	}
	tmpl, err := operation.PickComponentRemoval(p.templates, l.Type)
	// Where it can't be told which of two is for it, the part waits until it can.
	if err == nil && tmpl == nil || l.Revision == "" {
		return false, nil
	}
	l.Operation = operation.PartLeavingName(p.h.app, l.Path, normaliseCluster(l.Cluster), l.Since)
	return true, nil
}

// Stand implements composition.Removals.
func (p *partRemovals) Stand(_ context.Context, l composition.Leave) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil || p.free {
		return "", err
	}
	left := operation.Left{Component: rootOf(l.Path), Cluster: normaliseCluster(l.Cluster),
		Is: v2alpha1.OperationLeavingComponent{Part: l.Path, Type: bare(l.Type), Revision: l.Revision, Namespace: l.Namespace}}
	hold, err := operation.HoldPart(p.ctx, p.cli, p.h.app, left, removedBy(p.h.app, operation.LastFinished(p.revisions), left.Component, left.Cluster), l.Operation, p.ops, p.templates)
	if err != nil {
		return "", fmt.Errorf("find what the removal of %s from cluster %s waits for: %w", l.Path, left.Cluster, err)
	}
	p.holds[l.Operation] = hold
	if !hold.Held {
		return "", nil
	}
	return hold.Message, nil
}

// End implements composition.Removals.
func (p *partRemovals) End(_ context.Context, l composition.Leave) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil {
		return "", err
	}
	delete(p.holds, l.Operation)
	op := p.ops[l.Operation]
	if op == nil || op.IsTerminal() {
		return "", nil
	}
	if err := operation.EndOperation(p.ctx, p.cli, p.h.app, op); err != nil {
		return "", err
	}
	return fmt.Sprintf("waits for Operation %s, which was removing it, to end", op.Name), nil
}

// endStale ends the Operations of parts that are there no more, or are wanted again, and that had yet to let them go.
func (p *partRemovals) endStale() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil {
		return err
	}
	waits := map[string]bool{}
	for _, e := range p.entries() {
		waits[e.Leaving.Operation] = true
	}
	for name, op := range p.ops {
		if waits[name] || op.IsTerminal() || operation.RemovalLetGo(op) {
			continue
		}
		if err := operation.EndOperation(p.ctx, p.cli, p.h.app, op); err != nil {
			return err
		}
	}
	return nil
}

// removedBy is who had something that component had in cluster go: whoever last changed that since last was rolled out, where it is
// there still, or else whoever had the component itself go.
func removedBy(app *v1beta1.Application, last *v1beta1.ApplicationRevision, component, cluster string) *v2alpha1.OperationActor {
	of := operation.Left{Component: component, Cluster: cluster}
	for _, c := range app.Spec.Components {
		if c.Name != component || app.DeletionTimestamp != nil {
			continue
		}
		if _, moved := operation.Moved(app, component, cluster); !moved {
			return &v2alpha1.OperationActor{User: lastChangedBy(app, last, app.Spec.Components, component)}
		}
		of.Is.Type = bare(c.Type)
	}
	return operation.TakenOutBy(app, of)
}

// nothingWaits reports whether app's components go without an Operation: what they have is to stay, or Kubernetes lets none be
// created in a namespace that is going.
func nothingWaits(ctx context.Context, cli client.Reader, app *v1beta1.Application) (bool, error) {
	if meta.FinalizerExists(app, oam.FinalizerOrphanResource) {
		return true, nil
	}
	ns := &corev1.Namespace{}
	if err := cli.Get(ctx, client.ObjectKey{Name: app.Namespace}, ns); err != nil {
		if apierrors.IsNotFound(err) {
			return true, nil
		}
		return false, fmt.Errorf("read namespace %s: %w", app.Namespace, err)
	}
	return ns.DeletionTimestamp != nil, nil
}
```

## Who made a change

Kubernetes tells a controller that something is being deleted, and never by whom. Only admission knows, so a webhook writes it down:

| Change | Written by | Kept in |
|---|---|---|
| Something is deleted | `/validating-core-oam-dev-v1beta1-deletions`, which patches the object as its delete is asked for | `app.oam.dev/deleted-by` |
| A component or a cluster is taken out of an Application | the Application's mutating webhook | `app.oam.dev/component-removed-by`, `app.oam.dev/placement-changed-by` |
| A Tenant, a cluster or a blueprint changes version | `/mutating-core-oam-dev-v1beta1-versionchanges` | `app.oam.dev/version-changed-by` |
| An addon does | the Application's mutating webhook | the same |

```go
// pkg/oam/deletedby/deletedby.go
// Record is who asked for an object to be deleted.
type Record struct {
	// User is the username the delete was made under.
	User string `json:"user,omitempty"`
	// Person is who opened the session, where User is a role they assumed.
	Person string `json:"person,omitempty"`
	// UID is the object's. What is copied onto another counts for nothing there.
	UID types.UID `json:"uid"`
	// At is when they did.
	At metav1.Time `json:"at"`
	// PassedOn is set where KubeVela deletes the object because of what User did, so that the delete itself is not theirs.
	PassedOn bool `json:"passedOn,omitempty"`
}

// Username is who is behind r, or "" where nobody can be named.
func (r *Record) Username() string { return people.Recorded(r.User, r.Person) }

// Of is who deleted obj, or nil where obj is not being deleted or nobody is on record.
func Of(obj metav1.Object) *Record {
	gone, r := obj.GetDeletionTimestamp(), read(obj)
	// One from before then is of a delete that did not go through.
	if gone == nil || r == nil || r.User == "" || r.At.Add(around).Before(gone.Time) {
		return nil
	}
	return r
}

// Keeps reports whether what obj says stays, now that who deletes it: somebody who can be named deleted it already, KubeVela has
// just said whose doing this delete is, or obj names who as it is. The API server asks again once a name is written.
func Keeps(obj metav1.Object, who Record) bool {
	if r := Of(obj); r != nil && r.Username() != "" {
		return true
	}
	r := read(obj)
	if r == nil || who.At.Sub(r.At.Time).Abs() >= around {
		return false
	}
	return r.PassedOn && obj.GetDeletionTimestamp() == nil || r.User == who.User && r.Person == who.Person
}

// Patch has obj, which it does not change, say r.
func Patch(obj metav1.Object, r Record) (client.Patch, error) {
	value, err := annotation(obj, r)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{"metadata": map[string]any{"uid": obj.GetUID(), "annotations": map[string]string{oam.AnnotationDeletedBy: value}}})
	return client.RawPatch(types.MergePatchType, body), err
}

// PassOn has obj, which KubeVela is about to write and then to delete, say that r is whose doing that is. Where r is nil it says
// that nobody is on record, rather than that KubeVela deleted it.
func PassOn(obj metav1.Object, r *Record) error {
	if r == nil {
		r = &Record{}
	}
	value, err := annotation(obj, Record{User: r.User, Person: r.Person, At: metav1.Now(), PassedOn: true})
	if err != nil {
		return err
	}
	on := obj.GetAnnotations()
	if on == nil {
		on = map[string]string{}
	}
	on[oam.AnnotationDeletedBy] = value
	obj.SetAnnotations(on)
	return nil
}

// Records reports whether the objects of kind, which is of core.oam.dev, say who deleted them.
func Records(kind string) bool {
	switch kind {
	case "Application", "Tenant", "Project", "SpokeCluster":
		return true
	}
	return false
}
```

```go+
// Package deletion has an Application, a Tenant, a Project or a SpokeCluster say who deleted it.
package deletion

import (
	"context"
	"encoding/json"

	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/deletedby"
)

// ValidatingPath is where the API server sends each delete, before it does it.
const ValidatingPath = "/validating-core-oam-dev-v1beta1-deletions"

// Register serves ValidatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Recorder{Client: mgr.GetClient(), Live: mgr.GetAPIReader()}})
}

// Recorder writes who asks for an object to be deleted on it, as KubeVela. It refuses nothing: where it cannot write, the
// object is deleted without a name, and nobody may approve its removal until it is deleted again.
//
// The write changes the object's resourceVersion, so a delete of one exact version fails the first time, and succeeds once the
// object is read again.
type Recorder struct {
	Client client.Client
	// Live reads sessions, past the cache.
	Live client.Reader
}

// Handle implements admission.Handler.
func (h Recorder) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Delete || req.SubResource != "" || req.DryRun != nil && *req.DryRun || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return admission.Allowed("")
	}
	if err := h.record(ctx, req); client.IgnoreNotFound(err) != nil {
		klog.ErrorS(err, "Cannot record who deletes it, so nobody may approve its removal until it is deleted again",
			"kind", req.Kind.Kind, "object", klog.KRef(req.Namespace, req.Name), "user", req.UserInfo.Username)
	}
	return admission.Allowed("")
}

func (h Recorder) record(ctx context.Context, req admission.Request) error {
	obj := &metav1.PartialObjectMetadata{}
	if err := json.Unmarshal(req.OldObject.Raw, obj); err != nil {
		return err
	}
	obj.SetGroupVersionKind(schema.GroupVersionKind(req.Kind))
	person, err := people.Behind(ctx, h.Live, req.UserInfo)
	if err != nil {
		// The role is on record with nobody behind it, which has nobody approve the removal.
		klog.ErrorS(err, "Cannot find who is behind a role", "user", req.UserInfo.Username)
	}
	who := deletedby.Record{User: req.UserInfo.Username, Person: person, At: metav1.Now()}
	if deletedby.Keeps(obj, who) {
		return nil
	}
	patch, err := deletedby.Patch(obj, who)
	if err != nil {
		return err
	}
	return h.Client.Patch(ctx, obj, patch)
}
```

- **A delete is never refused for it.** The webhook's `failurePolicy` is `Ignore`, and it allows the delete where its patch fails. What nobody is on record for, nobody may approve, until it is deleted again.
- **A ValidatingAdmissionPolicy keeps everybody else off the annotation**, since somebody who may edit the object could otherwise write another name.
- **The first person stays.** A second delete of something that is going already changes nothing, unless nobody was on record.
- **A delete by KubeVela's own account passes on who was behind it** (`passOnWhoDeletes`), where what goes is an Application, a Tenant or a cluster that another Application made.

```go
// pkg/oam/operation/removedby.go
// RemovedBy is who removed what op, a removal, is for, or nil where nobody is on record.
func RemovedBy(op *v2alpha1.Operation) *v2alpha1.OperationActor {
	if op.Status.RemovedBy != nil {
		return op.Status.RemovedBy
	}
	if op.Spec.Removal != nil {
		return op.Spec.Removal.RemovedBy
	}
	return nil
}

// DeletedBy is who deleted obj, or nil where nobody is on record.
func DeletedBy(obj metav1.Object) *v2alpha1.OperationActor {
	r := deletedby.Of(obj)
	if r == nil {
		return nil
	}
	return &v2alpha1.OperationActor{User: r.User, Person: r.Person, Time: r.At.DeepCopy()}
}

// noteRemover has op say that by removed what it is for, where nobody could be named for that until now.
func noteRemover(ctx context.Context, cli client.Client, op *v2alpha1.Operation, by *v2alpha1.OperationActor) error {
	if by == nil || people.Recorded(by.User, by.Person) == "" {
		return nil
	}
	if is := RemovedBy(op); is != nil && (is.User == "" || people.Recorded(is.User, is.Person) != "") {
		return nil
	}
	was := op.DeepCopy()
	op.Status.RemovedBy = by
	return client.IgnoreNotFound(cli.Status().Patch(ctx, op, client.MergeFrom(was)))
}

// TakenOutBy is who had left go: whoever deleted app, took the component out, changed its type, or else changed where app's
// components are placed. It is nil where app is deleted and nobody is on record for that, and empty where nobody is for the rest.
func TakenOutBy(app *v1beta1.Application, left Left) *v2alpha1.OperationActor {
	if app.DeletionTimestamp != nil {
		return DeletedBy(app)
	}
	at := slices.IndexFunc(app.Spec.Components, func(c common.ApplicationComponent) bool { return c.Name == left.Component })
	if at < 0 {
		who := takenOut(app)[left.Component]
		return &who
	}
	if is, _, _ := strings.Cut(app.Spec.Components[at].Type, "@"); !SameType(is, left.Is.Type) {
		return &v2alpha1.OperationActor{User: TypeChangedBy(app, left.Component)}
	}
	return &v2alpha1.OperationActor{User: app.Annotations[oam.AnnotationPlacementChangedBy]}
}

// RecordTakenOut has app, which who updates from was, say who took out each component it no longer has: who, for those that were
// there, and whoever was already on record for the others. Whatever app says of it itself counts for nothing. It reports whether
// it changed app.
func RecordTakenOut(was, app *v1beta1.Application, who string, now time.Time) bool {
	by := takenOut(was)
	for _, c := range was.Spec.Components {
		by[c.Name] = v2alpha1.OperationActor{User: who, Time: &metav1.Time{Time: now.UTC().Truncate(time.Second)}}
	}
	for _, c := range app.Spec.Components {
		delete(by, c.Name)
	}
	if over := len(by) - maxTakenOut; over > 0 {
		names := make([]string, 0, len(by))
		for name := range by {
			names = append(names, name)
		}
		slices.SortFunc(names, func(a, b string) int {
			x, y := by[a].Time, by[b].Time
			switch {
			case x.Before(y):
				return -1
			case y.Before(x):
				return 1
			}
			return strings.Compare(a, b)
		})
		for _, name := range names[:over] {
			delete(by, name)
		}
	}
	value := ""
	if len(by) > 0 {
		record, err := json.Marshal(by)
		if err != nil {
			return false
		}
		value = string(record)
	}
	return annotate(app, oam.AnnotationComponentRemovedBy, value)
}

// RecordPlacement has app, which who updates from was, say who last changed its policies or its workflow, as RecordTakenOut does.
func RecordPlacement(was, app *v1beta1.Application, who string) bool {
	// The steps of was have the names they were given when it was stored.
	is := app.DeepCopy()
	oamutil.NameWorkflowSteps(is)
	if samePlacement(was, is) {
		who = was.Annotations[oam.AnnotationPlacementChangedBy]
	}
	return annotate(app, oam.AnnotationPlacementChangedBy, who)
}

// VersionChangedBy is who last moved obj to another version, or nil where nobody is on record.
func VersionChangedBy(obj metav1.Object) *v2alpha1.OperationActor {
	by := &v2alpha1.OperationActor{}
	if err := json.Unmarshal([]byte(obj.GetAnnotations()[oam.AnnotationVersionChangedBy]), by); err != nil || by.User == "" {
		return nil
	}
	return by
}

// RecordVersion has is, which by updates from was, say who last moved it to another version: by, where changed says that this does,
// and whoever was on record already where it does not. by is nil for KubeVela. It reports whether it changed is.
func RecordVersion(was, is metav1.Object, changed bool, by *v2alpha1.OperationActor) bool {
	value := was.GetAnnotations()[oam.AnnotationVersionChangedBy]
	if changed {
		value = ""
		if by != nil {
			record, err := json.Marshal(by)
			if err != nil {
				return false
			}
			value = string(record)
		}
	}
	return annotate(is, oam.AnnotationVersionChangedBy, value)
}
```

```go+
// Package deletedby keeps who deleted something on it, since Kubernetes does not: whoever it is may not approve the Operation
// Package versionchange has a Tenant, a TenantBlueprint or a SpokeCluster say who last moved it to another version, or published one.
package versionchange

import (
	"context"
	"encoding/json"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/features"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

// MutatingPath is where the API server sends what may change a version.
const MutatingPath = "/mutating-core-oam-dev-v1beta1-versionchanges"

// Register serves MutatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(MutatingPath, &webhook.Admission{Handler: Recorder{Self: &operation.Self{Client: mgr.GetClient()}, Live: mgr.GetAPIReader()}})
}

// Recorder writes who changes a version on what it is of, and keeps anybody from writing that themselves.
type Recorder struct {
	Self *operation.Self
	// Live reads sessions, past the cache.
	Live client.Reader
}

// Handle implements admission.Handler.
func (h Recorder) Handle(ctx context.Context, req admission.Request) admission.Response {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || req.SubResource != "" {
		return admission.Allowed("")
	}
	is, was := &unstructured.Unstructured{}, &unstructured.Unstructured{Object: map[string]interface{}{}}
	if err := json.Unmarshal(req.Object.Raw, &is.Object); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Update {
		if err := json.Unmarshal(req.OldObject.Raw, &was.Object); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
	}
	changed := false
	switch {
	case req.Kind.Kind == "TenantBlueprint":
		changed = was.GetAnnotations()[v1alpha1.AnnotationBlueprintVersion] != is.GetAnnotations()[v1alpha1.AnnotationBlueprintVersion]
	case req.Operation == admissionv1.Update:
		of := func(u *unstructured.Unstructured) any {
			ref, _, _ := unstructured.NestedFieldNoCopy(u.Object, "spec", "blueprintRef")
			return ref
		}
		changed = !equality.Semantic.DeepEqual(of(was), of(is))
	}
	var by *v2alpha1.OperationActor
	if changed {
		self, err := h.Self.Is(ctx, req.UserInfo)
		if err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		if !self {
			person, err := people.Behind(ctx, h.Live, req.UserInfo)
			if err != nil {
				return admission.Errored(http.StatusInternalServerError, err)
			}
			now := metav1.Now()
			by = &v2alpha1.OperationActor{User: req.UserInfo.Username, Person: person, Time: &now}
		}
	}
	if !oamoperation.RecordVersion(was, is, changed, by) {
		return admission.Allowed("")
	}
	raw, err := json.Marshal(is.Object)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, raw)
}
```

The name is copied onto the Operation as it is created, and added later where there was none yet. The webhook and the controller both hold an approval to it, so a request that one of them misses is refused by the other:

```go
// pkg/workflow/operation/approval.go
// TheirChange is why who may not approve op, or what it dispatched, for having removed what op removes, or moved what it upgrades, or
// "". Where nobody can be named for that, or is on record for deleting it, nobody may.
func TheirChange(op *v2alpha1.Operation, who string, links people.Links) string {
	if up := op.Spec.Upgrade; up != nil && up.ChangedBy != nil {
		return theirs("is for the move to version "+up.To+" by", "moves it", up.ChangedBy, who, links)
	}
	if op.Spec.Removal == nil {
		return ""
	}
	by := oamoperation.RemovedBy(op)
	if by == nil {
		return "removes what nobody is on record for deleting, so nobody may approve it until somebody who can be named deletes that again"
	}
	return theirs("removes what was removed by", "removes that", by, who, links)
}
```

## Drift, while something waits

Three things keep the Application's hands off what an Operation has, and all three are in what drift correction is given:

```go
// pkg/controller/core.oam.dev/v1beta1/application/application_controller.go
paused, err := handler.findPauses(logCtx)
if err == nil {
    err = handler.resourceKeeper.StateKeep(logCtx, handler.migrations.has, paused.has, handler.movedAway)
}
```

`StateKeep(ctx, except ...func(ManagedResource) bool)` passes over a resource that any of them has. If what is paused can't be read, nothing is corrected this time. The refresh of components outside the workflow goes through `paused.withholding(...)` for the same reason, and an apply the workflow makes goes through `pauses` and then `migrations.applying`.

```go
// pkg/controller/core.oam.dev/v1beta1/application/pause.go
// has reports whether an Operation pauses what mr is part of.
func (p pauses) has(mr v1beta1.ManagedResource) bool { return p.by(mr.Component, mr.Cluster) != nil }
```

## An addon's new version

An addon's definitions aren't in its Application. The CLI and VelaUX apply them beside it, so holding the Application back is not enough: the new definitions would be live, under the old version's workloads. What an enable would have applied is therefore **staged**: kept in a Secret until the Operation lets the upgrade go, then applied by the Application controller.

```mermaid
sequenceDiagram
    participant P as vela addon upgrade, or VelaUX
    participant A as API server
    participant C as Application controller
    participant O as Operation
    P->>P: upgradeIsHeld? a template is for this move
    P->>A: Secret <app>-staged-<digest>: definitions, parameters
    P->>A: Application at the new version, annotated with the digest
    C->>C: UpgradeHeld: neither renders nor applies
    C->>O: creates it
    O->>O: upgrade-target runs
    C->>C: ApplyStaged, then drops the annotation and the Secret
    C->>C: rolls the new version out
```

| | |
|---|---|
| Secret | `<app>-staged-<first 10 of the digest>`, owned by the installed Application |
| Key | `outputs.json.gz`, gzipped JSON of `staged`. At most 1,000,000 bytes packed, or the enable is refused |
| Annotation | `oam.AnnotationAddonStaged` on the Application: the SHA-256 of what is packed. A Secret that doesn't match is refused, *enable the addon again* |
| Somebody who may not read templates | is taken to be held. The controller, which may, applies at once what turns out to wait for nothing |

```go
// pkg/addon/staged.go
// staged is what an upgrade applies beside the addon's Application, kept in
// a Secret while an Operation holds the upgrade. The Application controller
// applies it once the Operation lets the upgrade go.
type staged struct {
	// By is the addon version it is of, addon:<addon>@<version>.
	By   string `json:"by"`
	Plan *Plan  `json:"plan,omitempty"`
	// Rendered are the definitions the version renders, applied or not, with
	// no more of each than PlanUpgrade reads.
	Rendered []*unstructured.Unstructured `json:"rendered,omitempty"`
	Outputs  []*unstructured.Unstructured `json:"outputs,omitempty"`
	// Args is the Secret with the parameters the version is enabled with, or
	// nil when there are none. Until the upgrade goes ahead the addon keeps
	// the parameters it is installed with.
	Args *unstructured.Unstructured `json:"args,omitempty"`
}

// stagedName is the Secret in which app has what digest is of.
func stagedName(app *v1beta1.Application, digest string) string {
	return app.Name + "-staged-" + digest[:min(len(digest), 10)]
}

// upgradeIsHeld reports whether an Operation is to run before the installed
// addon, of which app is the new Application, moves to app's version. Where
// the person may not see whether one is, it is taken to: the controller, which
// may, applies at once what turns out to wait for nothing. It returns the
// installed Application too, or nil.
func upgradeIsHeld(ctx context.Context, cli client.Client, app *v1beta1.Application) (*v1beta1.Application, bool, error) {
	installed := &v1beta1.Application{}
	if err := cli.Get(ctx, client.ObjectKeyFromObject(app), installed); err != nil {
		return nil, false, client.IgnoreNotFound(err)
	}
	target := operation.AddonTarget(app)
	if target == nil {
		return installed, false, nil
	}
	unseen := func(err error) (*v1beta1.Application, bool, error) {
		switch {
		case apierrors.IsForbidden(err):
			return installed, true, nil
		case meta.IsNoMatchError(err) || apierrors.IsNotFound(err):
			return installed, false, nil
		}
		return installed, false, err
	}
	templates, err := operation.UpgradeTemplates(ctx, cli, operation.AddonUpgrade(target.Name))
	if err != nil {
		return unseen(err)
	}
	if len(templates) == 0 {
		return installed, false, nil
	}
	move, err := operation.FindMove(ctx, cli, installed, app.Labels[oam.LabelAddonVersion])
	if err != nil {
		return unseen(err)
	}
	if move == nil {
		return installed, false, nil
	}
	tmpl, err := operation.FindUpgrade(ctx, cli, operation.AddonUpgrade(target.Name), move.From, move.To)
	// The controller holds an upgrade it cannot tell the template of, and says why.
	return installed, tmpl != nil || err != nil, nil
}

// stage keeps outputs for the Application controller, in a Secret that app,
// the new Application, names. installed owns it.
func stage(ctx context.Context, cli client.Client, app, installed *v1beta1.Application, s *staged) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("write down the definitions of the new version: %w", err)
	}
	var packed bytes.Buffer
	zip := gzip.NewWriter(&packed)
	if _, err := zip.Write(raw); err != nil {
		return err
	}
	if err := zip.Close(); err != nil {
		return err
	}
	if packed.Len() > maxStaged {
		return fmt.Errorf("the definitions of %s are too large to keep until its upgrade goes ahead: %d bytes compressed, and a Secret holds %d", s.By, packed.Len(), maxStaged)
	}
	sum := sha256.Sum256(packed.Bytes())
	digest := hex.EncodeToString(sum[:])
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: app.Namespace, Name: stagedName(app, digest),
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(installed, v1beta1.ApplicationKindVersionKind)}},
		Data: map[string][]byte{stagedKey: packed.Bytes()},
	}
	if err := cli.Create(ctx, secret); err != nil && !apierrors.IsAlreadyExists(err) {
		return fmt.Errorf("keep the definitions of %s until its upgrade goes ahead: %w", s.By, err)
	}
	if app.Annotations == nil {
		app.Annotations = map[string]string{}
	}
	app.Annotations[oam.AnnotationAddonStaged] = digest
	return nil
}

// dropStaged deletes what digest is of, which installed no longer names.
func dropStaged(ctx context.Context, cli client.Client, installed *v1beta1.Application, digest string) error {
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: installed.Namespace, Name: stagedName(installed, digest)}}
	if err := cli.Delete(ctx, secret); client.IgnoreNotFound(err) != nil {
		return fmt.Errorf("delete the definitions kept for an earlier upgrade: %w", err)
	}
	return nil
}

// renderedAs is as much of each definition as PlanUpgrade reads.
func renderedAs(defs []*unstructured.Unstructured) []*unstructured.Unstructured {
	out := make([]*unstructured.Unstructured, 0, len(defs))
	for _, d := range defs {
		u := &unstructured.Unstructured{Object: map[string]interface{}{}}
		u.SetGroupVersionKind(d.GroupVersionKind())
		u.SetNamespace(d.GetNamespace())
		u.SetName(d.GetName())
		u.SetLabels(d.GetLabels())
		u.SetAnnotations(d.GetAnnotations())
		for _, name := range []string{"crate", "apiVersion"} {
			if v, _, _ := unstructured.NestedString(d.Object, "spec", name); v != "" {
				_ = unstructured.SetNestedField(u.Object, v, "spec", name)
			}
		}
		out = append(out, u)
	}
	return out
}

// ApplyStaged applies what app, an addon's Application, keeps for an upgrade
// that has been let go, and reports whether there was any. It reads with
// reader and own, the caller's own access, and applies with ctx. What it does
// to definitions Applications stopped or started using since is what the
// upgrade would do now.
func ApplyStaged(ctx, own context.Context, reader client.Reader, cli client.Client, app *v1beta1.Application) (bool, error) {
	digest := app.Annotations[oam.AnnotationAddonStaged]
	if digest == "" {
		return false, nil
	}
	secret := &corev1.Secret{}
	if err := reader.Get(own, client.ObjectKey{Namespace: app.Namespace, Name: stagedName(app, digest)}, secret); err != nil {
		if apierrors.IsNotFound(err) {
			return true, fmt.Errorf("the definitions of version %s are gone, which were kept until its upgrade went ahead: enable the addon again", app.Labels[oam.LabelAddonVersion])
		}
		return true, fmt.Errorf("read the definitions kept for the upgrade: %w", err)
	}
	s, err := unpack(secret.Data[stagedKey], digest)
	if err != nil {
		return true, fmt.Errorf("read Secret %s: %w", secret.Name, err)
	}
	up, err := PlanUpgrade(ctx, cli, app.Name, s.Plan, s.Rendered)
	if err != nil {
		return true, err
	}
	if err := applyOutputs(ctx, cli, apply.NewAPIApplicator(cli), app, s.Outputs); err != nil {
		return true, err
	}
	if err := applyUpgrade(ctx, cli, s.By, up); err != nil {
		return true, err
	}
	if err := recordArgs(ctx, reader, cli, apply.NewAPIApplicator(cli), app, app.Labels[oam.LabelAddonName], s.Args); err != nil {
		return true, fmt.Errorf("record the parameters of the new version: %w", err)
	}
	// Whoever enables the addon meanwhile names another, which stays.
	done := app.DeepCopy()
	delete(done.Annotations, oam.AnnotationAddonStaged)
	if err := cli.Patch(own, done, client.MergeFromWithOptions(app.DeepCopy(), client.MergeFromWithOptimisticLock{})); err != nil {
		return true, err
	}
	if err := cli.Delete(own, secret); client.IgnoreNotFound(err) != nil {
		return true, fmt.Errorf("delete Secret %s, which has been applied: %w", secret.Name, err)
	}
	return true, nil
}

// unpack reads packed, which must be what digest is of.
func unpack(packed []byte, digest string) (*staged, error) {
	if sum := sha256.Sum256(packed); hex.EncodeToString(sum[:]) != digest {
		return nil, fmt.Errorf("it is not what the addon was enabled with: enable the addon again")
	}
	zip, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zip)
	if err != nil {
		return nil, err
	}
	s := &staged{}
	return s, json.Unmarshal(raw, s)
}

// CancelUpgrade puts the addon called name back to the version that is
// installed, with the parameters it is installed with, while an Operation
// holds its upgrade. Its Application is again what last finished rolling out,
// so nothing is rolled out for it, and the controller ends the Operation.
func CancelUpgrade(ctx context.Context, cli client.Client, name string) error {
	app, err := FetchAddonRelatedApp(ctx, cli, name)
	if err != nil {
		return err
	}
	if app.Status.GetCondition(operation.ConditionUpgradeHeld).Status != corev1.ConditionTrue {
		return ErrNoUpgradeHeld
	}
	last, err := lastFinished(ctx, cli, app)
	if err != nil {
		return err
	}
	version := app.Labels[oam.LabelAddonVersion]
	if last == nil {
		return ErrNoUpgradeHeld
	}
	op, err := operation.CurrentUpgrade(ctx, cli, app, operation.MoveFrom(app, last, version))
	if err != nil && !apierrors.IsForbidden(err) {
		return err
	}
	if op != nil && operation.UpgradeLetGo(op) {
		return fmt.Errorf("%w: Operation %s has let version %s go ahead", ErrNoUpgradeHeld, op.Name, version)
	}

	if err := last.Spec.DecodeError(); err != nil {
		return fmt.Errorf("read what is installed from ApplicationRevision %s: %w", last.Name, err)
	}
	was, installed := app.Annotations[oam.AnnotationAddonStaged], last.Spec.Application.DeepCopy()
	record, recorded := app.Annotations[oam.AnnotationAddonInstalledVersion]
	app.Spec, app.Labels, app.Annotations = installed.Spec, installed.Labels, installed.Annotations
	// The revision has what this was before its own rollout succeeded.
	if recorded {
		if app.Annotations == nil {
			app.Annotations = map[string]string{}
		}
		app.Annotations[oam.AnnotationAddonInstalledVersion] = record
	}
	if err := cli.Update(ctx, app); err != nil {
		return fmt.Errorf("put addon %s back to version %s: %w", name, app.Labels[oam.LabelAddonVersion], err)
	}
	if was != "" {
		if err := dropStaged(ctx, cli, app, was); err != nil {
			return err
		}
	}
	_, err = removeUnownedPending(ctx, cli, app.Name)
	return err
}

// lastFinished is the revision of app whose rollout finished last, or nil.
func lastFinished(ctx context.Context, cli client.Client, app *v1beta1.Application) (*v1beta1.ApplicationRevision, error) {
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return nil, fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	return operation.LastFinished(revisions), nil
}
```

The call in `pkg/addon/addon.go`, once all is rendered: `upgradeIsHeld`, then `stage` if it is, then the Application is written, then `dropStaged` for what an earlier enable had staged.

```go
// pkg/controller/core.oam.dev/v1beta1/application/addon_upgrade.go
// holdUpgrade is whether app is an addon whose move to a later version waits for an Operation, which it starts. Until then
// app is not parsed, revised, dispatched or collected, so the version that is installed stays as it is. What an upgrade that
// waits for nothing left to be applied beside app is applied here, and waited for too: app is looked at again with it there.
func (r *Reconciler) holdUpgrade(ctx context.Context, app *v1beta1.Application) (operation.Hold, error) {
	target := operation.AddonTarget(app)
	if target == nil {
		return operation.Hold{}, nil
	}
	was := app.Status.GetCondition(operation.ConditionUpgradeHeld)
	hold, err := r.upgradeHold(ctx, app, *target, was.Status == corev1.ConditionTrue)
	if err != nil {
		return hold, fmt.Errorf("find what the upgrade of addon %s waits for: %w", target.Name, err)
	}
	if hold.Held {
		app.Status.SetConditions(condition.Condition{Type: operation.ConditionUpgradeHeld, Status: corev1.ConditionTrue, LastTransitionTime: metav1.Now(),
			Reason: condition.ConditionReason(hold.Reason), Message: hold.Message})
		if err := r.patchStatus(ctx, app, common.ApplicationRunningWorkflow); err != nil {
			return hold, fmt.Errorf("say what the upgrade of addon %s waits for: %w", target.Name, err)
		}
		return hold, nil
	}
	applied, err := addon.ApplyStaged(auth.ContextWithUserInfo(ctx, app), ctx, r.reader(), r.Client, app)
	if err != nil {
		return hold, fmt.Errorf("apply the definitions of version %s of addon %s: %w", app.Labels[oam.LabelAddonVersion], target.Name, err)
	}
	app.Status.Conditions = slices.DeleteFunc(app.Status.Conditions, func(c condition.Condition) bool {
		return c.Type == operation.ConditionUpgradeHeld
	})
	hold.Held = applied
	return hold, nil
}

// upgradeHold is how the upgrade that app, the addon target, is in stands with its Operation. An Operation for a version app
// no longer is to move to is ended.
func (r *Reconciler) upgradeHold(ctx context.Context, app *v1beta1.Application, target v2alpha1.OperationTarget, was bool) (operation.Hold, error) {
	free := operation.Hold{Reason: tenancy.RemovalReleased}
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return free, nil
	}
	templates, err := operation.UpgradeTemplates(ctx, r.Client, operation.AddonUpgrade(target.Name))
	if err != nil || (len(templates) == 0 && !was) {
		return free, err
	}
	to := app.Labels[oam.LabelAddonVersion]
	if err := r.endUpgrades(ctx, app, to); err != nil {
		return free, err
	}
	move, err := operation.FindMove(ctx, r.Client, app, to)
	if err != nil || move == nil {
		return free, err
	}
	move.Clusters = clustersOf(app)
	return operation.HoldUpgrade(ctx, r.Client, app, target, *move, was, "")
}

// endUpgrades asks for the Operations to end that upgrade app to another version than to.
func (r *Reconciler) endUpgrades(ctx context.Context, app *v1beta1.Application, to string) error {
	ops, err := operation.UpgradesOf(ctx, r.Client, app)
	if err != nil {
		return err
	}
	for _, op := range ops {
		if op.Spec.Upgrade.To == to || op.IsTerminal() {
			continue
		}
		if err := operation.EndOperation(ctx, r.Client, app, op); err != nil {
			return err
		}
	}
	return nil
}
```

An upgrade whose rollout has begun is past holding. That is told by an ApplicationRevision of the new addon version with the publish version the Application has now:

```go
// pkg/oam/operation/upgrade.go
// rolloutBegun reports whether app, an addon as it was last enabled, has a revision of version already.
func rolloutBegun(ctx context.Context, cli client.Client, app *v1beta1.Application, version string) (bool, error) {
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return false, fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	published := oam.GetPublishVersion(app)
	return published != "" && slices.ContainsFunc(revisions, func(rev v1beta1.ApplicationRevision) bool {
		return rev.Labels[oam.LabelAddonVersion] == version && oam.GetPublishVersion(&rev) == published
	}), nil
}
```

`UpgradeHeld` is **taken off** once the upgrade goes. `RemovalHeld` and `ComponentRemovalHeld` become `False` and stay, since what they are on is going, and *it was let go* has to be told from *nobody has looked yet*.

## A Tenant's

```go
package tenancy

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// follows is the revision that t, which follows rev as f says, is to be set up with now: the one it is on while an Operation
// holds its upgrade, which hold then says, and that of an upgrade that has gone ahead until that is over.
func (r *Setup) follows(ctx context.Context, st *hubState, t *v1alpha1.Tenant, f *tenancy.Following, def *v1alpha1.BlueprintRef, pub *tenancy.Published, rev *v1alpha1.TenantBlueprintRevision) (now string, hold operation.Hold, err error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || t.Name == tenancy.PlatformTenant() {
		return rev.Name, hold, nil
	}
	ops, err := operation.UpgradesOf(ctx, r.Client, t)
	if err != nil {
		return "", hold, err
	}
	is, on := t.Status.Blueprint, ofBlueprint(t, f.Ref)
	for _, op := range ops {
		if op.IsTerminal() {
			continue
		}
		up := op.Spec.Upgrade
		same := on && up.Tenant != nil && up.Tenant.Blueprint == is.Name && up.Tenant.BlueprintNamespace == is.Namespace
		if same && operation.UpgradeLetGo(op) && isLater(up.To, rev.Spec.Version) {
			if to := tenancy.RevisionName(is.Name, up.To); pub.Blueprints[is.Namespace+"/"+to] != nil {
				return to, hold, nil
			}
		}
		if same && up.To == rev.Spec.Version {
			continue
		}
		if err := operation.EndOperation(ctx, r.Client, t, op); err != nil {
			return "", hold, err
		}
	}
	if !on || is.Revision == rev.Name {
		return rev.Name, hold, restart(ctx, r.Client, t, nil, tenancy.AnnotationRestartUpgrade)
	}
	up := describeUpgrade(st, t, rev)
	up.ChangedBy = movedBy(st.tenants[f.From], f, rev)
	if t.Annotations[tenancy.AnnotationRestartUpgrade] != "" {
		op, err := operation.CurrentUpgrade(ctx, r.Client, t, &up)
		if err != nil {
			return "", hold, err
		}
		if err := restart(ctx, r.Client, t, op, tenancy.AnnotationRestartUpgrade); err != nil {
			return "", hold, err
		}
	}
	if t.DeletionTimestamp != nil {
		return is.Revision, hold, nil
	}
	first, err := r.above(ctx, st, t, def, pub, rev)
	if err != nil {
		return "", hold, err
	}
	held := meta.IsStatusConditionTrue(t.Status.Conditions, operation.ConditionUpgradeHeld)
	hold, err = operation.HoldUpgrade(ctx, r.Client, t, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: t.Name}, up, held, first)
	if err != nil {
		return "", hold, fmt.Errorf("find what the upgrade of Tenant %s waits for: %w", t.Name, err)
	}
	if hold.Held {
		return is.Revision, hold, nil
	}
	return rev.Name, hold, nil
}

// movedBy is who had the Tenants that follow f go to rev: whoever had from, the Tenant that names the blueprint, go to that version,
// or else whoever published it. It is nil where nobody is on record.
func movedBy(from *v1alpha1.Tenant, f *tenancy.Following, rev *v1alpha1.TenantBlueprintRevision) *v2alpha1.OperationActor {
	var moved *v2alpha1.OperationActor
	if from != nil {
		moved = operation.VersionChangedBy(from)
	}
	if f.Ref.Revision != "" || moved != nil && moved.Time != nil && rev.CreationTimestamp.Before(moved.Time) {
		return moved
	}
	return operation.VersionChangedBy(rev)
}

// ofBlueprint reports whether t was set up with a revision of the blueprint that ref names.
func ofBlueprint(t *v1alpha1.Tenant, ref v1alpha1.BlueprintRef) bool {
	is := t.Status.Blueprint
	return is != nil && is.Revision != "" && is.Name == ref.Name && is.Namespace == ref.Namespace
}

// versionOf is the version that revision, of the blueprint called name, was published at. The revision may be gone.
func versionOf(name, revision string) string { return strings.TrimPrefix(revision, name+"-v") }

// isLater reports whether version b is later than a.
func isLater(a, b string) bool {
	x, err := semver.NewVersion(a)
	y, err2 := semver.NewVersion(b)
	return err == nil && err2 == nil && x.LessThan(y)
}

// above is what t waits for before its own upgrade to rev: the Tenant above it, where that is going to rev too and is held on
// its way there, or is not over it.
func (r *Setup) above(ctx context.Context, st *hubState, t *v1alpha1.Tenant, def *v1alpha1.BlueprintRef, pub *tenancy.Published, rev *v1alpha1.TenantBlueprintRevision) (string, error) {
	p := st.tenants[t.Spec.Parent]
	if p == nil || p.Name == tenancy.PlatformTenant() || p.DeletionTimestamp != nil {
		return "", nil
	}
	f := tenancy.Follow(roles.Chain(p.Name, st.tenants), def)
	if f == nil || !ofBlueprint(p, f.Ref) {
		return "", nil
	}
	if to, err := pub.Blueprint(f.Ref); err != nil || to.Namespace != rev.Namespace || to.Name != rev.Name {
		return "", nil //nolint:nilerr // it is going nowhere, and says why
	}
	waits := "waits for Tenant " + p.Name + " to be upgraded first"
	ops, err := operation.UpgradesOf(ctx, r.Client, p)
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(ops, func(op *v2alpha1.Operation) bool { return !op.IsTerminal() && op.Spec.Upgrade.To == rev.Spec.Version }) {
		return waits, nil
	}
	if meta.IsStatusConditionTrue(p.Status.Conditions, operation.ConditionUpgradeHeld) {
		return waits, nil
	}
	tmpl, err := operation.FindUpgrade(ctx, r.Client, operation.TenantUpgrade(f.Ref.Namespace, f.Ref.Name), versionOf(f.Ref.Name, p.Status.Blueprint.Revision), rev.Spec.Version)
	if err != nil || tmpl != nil {
		// Whatever is wrong with the templates holds the one above too, and is said there.
		return waits, nil //nolint:nilerr // see above
	}
	return "", nil
}

func describeUpgrade(st *hubState, t *v1alpha1.Tenant, rev *v1alpha1.TenantBlueprintRevision) v2alpha1.OperationUpgraded {
	is, info := t.Status.Blueprint, tenancy.ChainInfo(roles.Chain(t.Name, st.tenants), nil)
	of := &v2alpha1.OperationUpgradedTenant{Blueprint: is.Name, BlueprintNamespace: is.Namespace, Since: is.Since, Path: info.Tenant.Path, Attributes: info.Tenant.Attributes}
	clusters := map[string]bool{}
	for _, p := range st.projects {
		if tenancy.ProjectTenant(p) != t.Name || p.DeletionTimestamp != nil {
			continue
		}
		in := describeProject(p)
		for _, e := range in.Environments {
			for _, c := range e.Clusters {
				clusters[c] = true
			}
		}
		of.Projects = append(of.Projects, in)
	}
	return v2alpha1.OperationUpgraded{UID: t.UID, Namespace: tenantShared(t), From: versionOf(is.Name, is.Revision), To: rev.Spec.Version, Revision: is.Revision,
		Clusters: slices.Sorted(maps.Keys(clusters)), Tenant: of}
}

// endUpgrades asks for the Operations to end that upgrade t, which is being deleted, and is what they are until they have.
func (r *Reconciler) endUpgrades(ctx context.Context, t *v1alpha1.Tenant) ([]string, error) {
	ops, err := operation.UpgradesOf(ctx, r.Client, t)
	if err != nil {
		return nil, err
	}
	var left []string
	for _, op := range ops {
		if op.IsTerminal() {
			continue
		}
		if err := operation.EndOperation(ctx, r.Client, t, op); err != nil {
			return nil, err
		}
		left = append(left, "Operation "+op.Namespace+"/"+op.Name)
	}
	return left, nil
}

// upgradesTenant is the name of the Tenant that o, an Operation, upgrades, or "".
func upgradesTenant(o client.Object) string {
	op, ok := o.(*v2alpha1.Operation)
	if !ok || op.Namespace != oam.SystemDefinitionNamespace || op.Spec.Upgrade == nil || op.Spec.Upgrade.Tenant == nil {
		return ""
	}
	return op.Spec.Target.Name
}

// sinceWhen is when t came to be on the revision that status says it is on now.
func sinceWhen(t *v1alpha1.Tenant, status *v1alpha1.BlueprintStatus) *metav1.Time {
	if is := t.Status.Blueprint; is != nil && is.Name == status.Name && is.Namespace == status.Namespace && is.Revision == status.Revision {
		return is.Since
	}
	now := metav1.Now().Rfc3339Copy()
	return &now
}
```

```go
package tenancy

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var released = operation.Hold{Reason: tenancy.RemovalReleased}

// decideRemovals says on each Tenant and Project that is being deleted whether an Operation holds it, and starts the
// Operation. What is let go is never held again, since some of it may be gone.
func (r *Reconciler) decideRemovals(ctx context.Context, st *loaded) error {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return nil
	}
	for _, name := range keys(st.tenants) {
		t := st.tenants[name]
		if t.DeletionTimestamp == nil || tenancy.Going(t) {
			continue
		}
		d, err := r.tenantRemoval(ctx, st, t)
		if err != nil {
			return err
		}
		if err := r.decide(ctx, st, t, d); err != nil {
			return err
		}
	}
	projects := append([]*v1alpha1.Project{}, st.leaving...)
	for _, name := range keys(st.projects) {
		projects = append(projects, st.projects[name])
	}
	for i, p := range projects {
		if p.DeletionTimestamp == nil || tenancy.Going(p) {
			continue
		}
		d := released
		if moved := i < len(st.leaving); !moved {
			var err error
			if d, err = r.projectRemoval(ctx, st, p); err != nil {
				return err
			}
		}
		if err := r.decide(ctx, st, p, d); err != nil {
			return err
		}
	}
	return nil
}

func (r *Reconciler) decide(ctx context.Context, st *loaded, o client.Object, d operation.Hold) error {
	conditions := tenancy.RemovalConditions(o)
	was := append([]metav1.Condition{}, *conditions...)
	cond := metav1.Condition{Type: tenancy.ConditionRemovalHeld, Status: metav1.ConditionFalse, Reason: d.Reason, Message: d.Message, ObservedGeneration: o.GetGeneration()}
	if d.Held {
		cond.Status = metav1.ConditionTrue
	}
	st.retry = st.retry || d.Reason == tenancy.RemovalOperationRefused
	if meta.SetStatusCondition(conditions, cond); equality.Semantic.DeepEqual(was, *conditions) {
		return nil
	}
	return client.IgnoreNotFound(r.Client.Status().Update(ctx, o))
}

// tenantRemoval waits for the Tenants below t and for projects that somebody deleted by themselves, so that t's Operation
// finds all that is left as it was.
func (r *Reconciler) tenantRemoval(ctx context.Context, st *loaded, t *v1alpha1.Tenant) (operation.Hold, error) {
	if t.Name == tenancy.PlatformTenant() {
		return released, nil
	}
	upgrades, err := r.endUpgrades(ctx, t)
	if err != nil {
		return released, err
	}
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: t.Name}
	return r.removal(ctx, target, t, func() (*v2alpha1.OperationRemoved, string) {
		var first []string
		for _, name := range keys(st.tenants) {
			if st.tenants[name].Spec.Parent == t.Name {
				first = append(first, "Tenant "+name)
			}
		}
		removed := describeRemoved(t.UID, tenantShared(t), roles.Chain(t.Name, st.tenants), nil)
		for _, name := range keys(st.projects) {
			p := st.projects[name]
			if tenancy.ProjectTenant(p) != t.Name {
				continue
			}
			if p.DeletionTimestamp != nil {
				first = append(first, "project "+p.Name)
			}
			removed.Projects = append(removed.Projects, describeProject(p))
		}
		sort.Slice(removed.Projects, func(i, j int) bool { return removed.Projects[i].Name < removed.Projects[j].Name })
		var waits []string
		if len(first) > 0 {
			waits = append(waits, strings.Join(first, ", ")+" to go first")
		}
		if len(upgrades) > 0 {
			waits = append(waits, strings.Join(upgrades, ", ")+" to end")
		}
		if len(waits) == 0 {
			return removed, ""
		}
		return removed, "waits for " + strings.Join(waits, " and ")
	})
}

// projectRemoval lets a project go that its Tenant takes with it: the Tenant's Operation ran for it.
func (r *Reconciler) projectRemoval(ctx context.Context, st *loaded, p *v1alpha1.Project) (operation.Hold, error) {
	name := tenancy.ProjectTenant(p)
	if t := st.tenants[name]; name == tenancy.PlatformTenant() || t != nil && tenancy.Going(t) && p.Annotations[tenancy.AnnotationEndWith] != "" {
		return released, nil
	}
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: name, Name: p.Name}
	return r.removal(ctx, target, p, func() (*v2alpha1.OperationRemoved, string) {
		return describeRemoved(p.UID, tenancy.ProjectNamespace(p), roles.Chain(name, st.tenants), p), ""
	})
}

// removal is how the removal of o, which is target, stands with its Operation. describe says what goes with target, and what
// has to go before it.
func (r *Reconciler) removal(ctx context.Context, target v2alpha1.OperationTarget, o client.Object, describe func() (*v2alpha1.OperationRemoved, string)) (operation.Hold, error) {
	return operation.HoldRemoval(ctx, r.Client, operation.Removal{Target: target, UID: o.GetUID(), By: operation.DeletedBy(o), Describe: describe,
		Asked: func(op *v2alpha1.Operation) error {
			return restart(ctx, r.Client, o, op, tenancy.AnnotationRestartRemoval)
		}})
}

// restart has op, which holds the removal or the upgrade of o, run again for whoever annotation on o says asked, from the step
// that failed. The mark comes off after op is asked: if that is cut short, the next pass finds op asked, or running, and only
// takes it off. Without an op it only comes off.
func restart(ctx context.Context, cli client.Client, o client.Object, op *v2alpha1.Operation, annotation string) error {
	by := o.GetAnnotations()[annotation]
	if by == "" {
		return nil
	}
	if op != nil && op.IsTerminal() && !operation.LetGo(op) && op.Status.Request == nil {
		now := metav1.Now()
		raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{"resourceVersion": op.ResourceVersion},
			"status": map[string]interface{}{"request": v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: operation.FailedStep(op), By: by, Time: &now}}})
		if err != nil {
			return err
		}
		if err := cli.Status().Patch(ctx, op, client.RawPatch(types.MergePatchType, raw)); err != nil {
			return err
		}
	}
	raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{"resourceVersion": o.GetResourceVersion(),
		"annotations": map[string]interface{}{annotation: nil}}})
	if err != nil {
		return err
	}
	return client.IgnoreNotFound(cli.Patch(ctx, o, client.RawPatch(types.MergePatchType, raw)))
}

// tenantShared is the namespace of t's shared objects.
func tenantShared(t *v1alpha1.Tenant) string {
	if t.Status.Namespace != "" {
		return t.Status.Namespace
	}
	return tenancy.TenantNamespace(t.Name)
}

func describeRemoved(uid types.UID, namespace string, chain []*v1alpha1.Tenant, p *v1alpha1.Project) *v2alpha1.OperationRemoved {
	info := tenancy.ChainInfo(chain, p)
	out := &v2alpha1.OperationRemoved{UID: uid, Namespace: namespace, TenantPath: info.Tenant.Path, TenantAttributes: info.Tenant.Attributes}
	if p != nil {
		out.Projects = []v2alpha1.OperationRemovedProject{describeProject(p)}
	}
	return out
}

func describeProject(p *v1alpha1.Project) v2alpha1.OperationRemovedProject {
	info := tenancy.ChainInfo([]*v1alpha1.Tenant{{}}, p).Project
	out := v2alpha1.OperationRemovedProject{Name: p.Name, Namespace: tenancy.ProjectNamespace(p), Attributes: info.Attributes, Environments: map[string]v2alpha1.OperationRemovedEnvironment{}}
	for name, e := range info.Environments {
		out.Environments[name] = v2alpha1.OperationRemovedEnvironment{Namespace: e.Namespace, Clusters: e.Clusters}
	}
	return out
}

// removes reports whether o is an Operation that removes a Tenant or a Project.
func removes(o client.Object) bool {
	op, ok := o.(*v2alpha1.Operation)
	return ok && op.Spec.Removal != nil
}
```

The Tenant's plan is worked out whole on each pass, and a held Tenant is planned with the blueprint revision it is on. That is why drift is still put right while it waits, and a new project gets what the old version sets up.

## A cluster's

```go
package fleet

import (
	"context"
	"slices"

	"github.com/Masterminds/semver/v3"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// RevisionOf is the ClusterBlueprintRevision that up, a cluster's upgrade, moves it to.
func RevisionOf(up *v2alpha1.OperationUpgraded) string { return up.Cluster.Blueprint + "-v" + up.To }

// GoesTo reports whether sc is to be on revision: it is assigned it, or is in a rollout that has still to move it there.
func GoesTo(sc *v1beta1.SpokeCluster, revision string) bool {
	return sc.Assigned() == revision || Awaited(sc) == revision
}

// Awaited is the revision that a rollout has still to move sc to, or "". The rollout may be over, or gone.
func Awaited(sc *v1beta1.SpokeCluster) string {
	in, ref := sc.Status.Rollout, sc.Spec.BlueprintRef
	if in == nil || in.MovedAt != nil || in.PutBack || ref == nil || ref.Revision != "" || clusterrequires.VersionOf(ref.Name, in.To) == "" {
		return ""
	}
	return in.To
}

// upgradeTo is how sc moves to revision from what it was last sent, or nil where that is no later version of the same blueprint.
func upgradeTo(sc *v1beta1.SpokeCluster, revision string) *v2alpha1.OperationUpgraded {
	if sc.Spec.BlueprintRef == nil {
		return nil
	}
	blueprint, at := sc.Spec.BlueprintRef.Name, sc.Status.DispatchedRevision
	from, to := clusterrequires.VersionOf(blueprint, at), clusterrequires.VersionOf(blueprint, revision)
	if from == "" || to == "" || from == to {
		return nil
	}
	was, err := semver.NewVersion(from)
	is, err2 := semver.NewVersion(to)
	if err == nil && err2 == nil && !was.LessThan(is) {
		return nil
	}
	return &v2alpha1.OperationUpgraded{UID: sc.UID, Namespace: sc.Namespace, From: from, To: to, Revision: at, Clusters: []string{sc.Name},
		Cluster: &v2alpha1.OperationUpgradedCluster{Blueprint: blueprint, Since: sc.Status.DispatchedAt}}
}

// BeforeUpgrade is the template that runs before sc moves to revision, and how it moves, or nil for both where none does.
func BeforeUpgrade(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, revision string) (*v2alpha1.OperationTemplate, *v2alpha1.OperationUpgraded, error) {
	up := upgradeTo(sc, revision)
	if up == nil {
		return nil, nil, nil
	}
	tmpl, err := operation.FindClusterUpgrade(ctx, cli, sc, operation.ClusterUpgrade(sc.Namespace, up.Cluster.Blueprint), up.From, up.To)
	if err != nil || tmpl == nil {
		return nil, nil, err
	}
	return tmpl, up, nil
}

// Upgrading is the upgrade that UpgradeHeld says sc waits in, with its Operation once there is one, or nil for both.
func Upgrading(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) (*v2alpha1.OperationUpgraded, *v2alpha1.Operation, error) {
	if !meta.IsStatusConditionTrue(sc.Status.Conditions, operation.ConditionUpgradeHeld) {
		return nil, nil, nil
	}
	up := upgradeTo(sc, sc.Assigned())
	if up == nil {
		up = upgradeTo(sc, Awaited(sc))
	}
	if up == nil {
		return nil, nil, nil
	}
	op, err := operation.CurrentUpgrade(ctx, cli, sc, up)
	return up, op, err
}

// Awaits reports whether sc has still to go where op, an upgrade, takes it, and op is the last that was started for that.
func Awaits(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, op *v2alpha1.Operation) (bool, error) {
	up := op.Spec.Upgrade
	if up == nil || up.Cluster == nil || up.UID != sc.UID || !GoesTo(sc, RevisionOf(up)) {
		return false, nil
	}
	is := upgradeTo(sc, RevisionOf(up))
	if is == nil {
		return false, nil
	}
	last, err := operation.CurrentUpgrade(ctx, cli, sc, is)
	return last != nil && last.Name == op.Name, err
}

// HoldUpgrade is how the move of sc to revision stands with its Operation, which it starts if there is a template for one. Going
// to an earlier version waits for none. by is who moves it, or nil where nobody is on record.
func HoldUpgrade(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster, revision string, by *v2alpha1.OperationActor) (operation.Hold, error) {
	up := upgradeTo(sc, revision)
	if up == nil {
		return operation.Hold{Reason: tenancy.RemovalReleased}, nil
	}
	up.ChangedBy = by
	ops, err := operation.UpgradesOf(ctx, cli, sc)
	if err != nil {
		return operation.Hold{}, err
	}
	for _, op := range ops {
		// It has steps to run on the version that the cluster is on.
		if !op.IsTerminal() && op.Spec.Upgrade.To == up.From && operation.UpgradeLetGo(op) {
			return operation.Hold{Held: true, Reason: tenancy.RemovalWaitingForOperation, Message: "waits for Operation " + op.Namespace + "/" + op.Name + ", of its upgrade to " + up.From}, nil
		}
	}
	first := ""
	if sc.Status.Connection != v1beta1.ConnectionStateConnected {
		// One that can't be found out is said by HoldUpgrade.
		if tmpl, _, err := BeforeUpgrade(ctx, cli, sc, revision); err == nil && tmpl != nil {
			first = "waits for the cluster to be connected"
		}
	}
	held := meta.IsStatusConditionTrue(sc.Status.Conditions, operation.ConditionUpgradeHeld)
	return operation.HoldUpgrade(ctx, cli, sc, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: sc.Name}, *up, held, first)
}

// SayUpgrade writes hold on sc, which says nothing of an upgrade that is not held.
func SayUpgrade(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster, hold operation.Hold) error {
	was := sc.DeepCopy()
	if hold.Held {
		meta.SetStatusCondition(&sc.Status.Conditions, metav1.Condition{Type: operation.ConditionUpgradeHeld, Status: metav1.ConditionTrue,
			Reason: hold.Reason, Message: hold.Message, ObservedGeneration: sc.Generation})
	} else {
		meta.RemoveStatusCondition(&sc.Status.Conditions, operation.ConditionUpgradeHeld)
	}
	if equality.Semantic.DeepEqual(was.Status.Conditions, sc.Status.Conditions) {
		return nil
	}
	// The connect controller writes the other conditions, and the list is written whole.
	return clusterrequires.PatchStatus(ctx, cli, sc, was, true)
}

// EndUpgrades asks for the Operations to end that upgrade sc to what it is no longer to be on. to are the revisions it is still
// going to, or is on. One that upgraded it to what it is on now runs on.
func EndUpgrades(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster, to ...string) error {
	ops, err := operation.UpgradesOf(ctx, cli, sc)
	if err != nil {
		return err
	}
	for _, op := range ops {
		if op.IsTerminal() || op.Spec.Upgrade.Cluster == nil || slices.Contains(to, RevisionOf(op.Spec.Upgrade)) {
			continue
		}
		if err := operation.EndOperation(ctx, cli, sc, op); err != nil {
			return err
		}
	}
	return nil
}
```

```go
package clusterblueprint

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// mayHold puts the finalizer on sc that has its deletion wait, where some template is for that, and otherwise takes it off, so
// that a hub that has none deletes clusters without KubeVela's core controller.
func (r *Reconciler) mayHold(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	holds := false
	if r.Operations {
		var err error
		if holds, err = operation.HoldsClusterRemoval(ctx, r.Client, sc); err != nil {
			return err
		}
	}
	switch has := controllerutil.ContainsFinalizer(sc, v1beta1.SpokeClusterRemovalFinalizer); {
	case holds && !has:
		return r.finalizer(ctx, sc, v1beta1.SpokeClusterRemovalFinalizer, controllerutil.AddFinalizer)
	case has && !holds:
		return r.finalizer(ctx, sc, v1beta1.SpokeClusterRemovalFinalizer, controllerutil.RemoveFinalizer)
	}
	return nil
}

// heldBy are the clusters whose deletion o, an OperationTemplate, may be for: every one, where it is for that of clusters.
func (r *Reconciler) heldBy(ctx context.Context, o client.Object) []reconcile.Request {
	tmpl, ok := o.(*v2alpha1.OperationTemplate)
	if !ok || tmpl.Namespace != oam.SystemDefinitionNamespace || !tmpl.Spec.Attach.Removal() || operation.Scope(&tmpl.Spec.Attach) != v2alpha1.OperationAttachScopeCluster {
		return nil
	}
	all, err := r.mine(ctx, "")
	if err != nil {
		return nil
	}
	out := make([]reconcile.Request, len(all))
	for i := range all {
		out[i].NamespacedName = client.ObjectKeyFromObject(&all[i])
	}
	return out
}

// holdRemoval is whether sc, which is being deleted, waits for an Operation, which it starts. Nothing of sc may go until then.
// The finalizer says that it was not let go yet: once it is off, sc is never held again, since some of it may be gone. Whatever
// upgrades it ends.
func (r *Reconciler) holdRemoval(ctx context.Context, sc *v1beta1.SpokeCluster) (bool, error) {
	if r.Operations {
		if err := fleet.EndUpgrades(ctx, r.Client, sc); err != nil {
			return false, err
		}
	}
	if err := fleet.SayUpgrade(ctx, r.Client, sc, operation.Hold{}); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	if !controllerutil.ContainsFinalizer(sc, v1beta1.SpokeClusterRemovalFinalizer) {
		return false, nil
	}
	hold, err := r.removal(ctx, sc)
	if err != nil {
		return false, fmt.Errorf("find what the removal of cluster %s waits for: %w", sc.Name, err)
	}
	if err := r.sayRemoval(ctx, sc, hold); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	if hold.Held {
		return true, nil
	}
	return false, client.IgnoreNotFound(r.finalizer(ctx, sc, v1beta1.SpokeClusterRemovalFinalizer, controllerutil.RemoveFinalizer))
}

// removal is how the removal of sc stands with its Operation. A cluster that KubeVela never reached has nothing for one to keep,
// and in a namespace that is going Kubernetes lets no Operation be created.
func (r *Reconciler) removal(ctx context.Context, sc *v1beta1.SpokeCluster) (operation.Hold, error) {
	free := operation.Hold{Reason: tenancy.RemovalReleased}
	if !r.Operations || clusterdata.NeverReached(sc) {
		return free, nil
	}
	ns := &corev1.Namespace{}
	err := r.uncached().Get(ctx, client.ObjectKey{Name: sc.Namespace}, ns)
	if client.IgnoreNotFound(err) != nil {
		return free, fmt.Errorf("read namespace %s: %w", sc.Namespace, err)
	}
	if apierrors.IsNotFound(err) || ns.DeletionTimestamp != nil {
		free.Message = "namespace " + sc.Namespace + " is being deleted, and nothing can run in it"
		return free, nil
	}
	is, err := fleet.Describe(ctx, r.Client, sc)
	if err != nil {
		return free, err
	}
	return operation.HoldRemoval(ctx, r.Client, operation.Removal{
		Target: v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: sc.Name}, UID: sc.UID, By: operation.DeletedBy(sc), Cluster: sc,
		Describe: func() (*v2alpha1.OperationRemoved, string) {
			return &v2alpha1.OperationRemoved{UID: sc.UID, Namespace: sc.Namespace,
				Cluster: &v2alpha1.OperationRemovedCluster{OperationCluster: *is, Destroyed: sc.TakesDown()}}, ""
		}})
}

// sayRemoval writes hold on sc. One that nothing was ever for says nothing.
func (r *Reconciler) sayRemoval(ctx context.Context, sc *v1beta1.SpokeCluster, hold operation.Hold) error {
	was := sc.DeepCopy()
	if !hold.Held && meta.FindStatusCondition(sc.Status.Conditions, tenancy.ConditionRemovalHeld) == nil {
		return nil
	}
	cond := metav1.Condition{Type: tenancy.ConditionRemovalHeld, Status: metav1.ConditionFalse, Reason: hold.Reason, Message: hold.Message, ObservedGeneration: sc.Generation}
	if hold.Held {
		cond.Status = metav1.ConditionTrue
	}
	meta.SetStatusCondition(&sc.Status.Conditions, cond)
	if !equality.Semantic.DeepEqual(was.Status, sc.Status) {
		// The connect controller writes the other conditions, and the list is written whole.
		if err := clusterrequires.PatchStatus(ctx, r.Client, sc, was, true); err != nil {
			return err
		}
	}
	if !hold.Held {
		return nil
	}
	next := sc.Status.DeepCopy()
	stays(sc, next, v1beta1.SpokeDegraded, "deletion blocked: "+hold.Message)
	return r.write(ctx, sc, next)
}

// changedCluster is the SpokeCluster that o, an Operation, removes or upgrades.
func changedCluster(_ context.Context, o client.Object) []reconcile.Request {
	op, ok := o.(*v2alpha1.Operation)
	if !ok || op.Spec.Target == nil {
		return nil
	}
	if (op.Spec.Removal == nil || op.Spec.Removal.Cluster == nil) && (op.Spec.Upgrade == nil || op.Spec.Upgrade.Cluster == nil) {
		return nil
	}
	return []reconcile.Request{{NamespacedName: operation.TargetKey(op.Namespace, op.Spec.Target)}}
}
```

```go
// pkg/controller/clusterblueprint/upgrade.go
// holdUpgrade is what sc waits for before it is sent revision, or "". It starts the Operation there is a template for. A rollout
// moves a cluster only once that is over, and what it moved, or put back, waits for nothing here.
func (r *Reconciler) holdUpgrade(ctx context.Context, sc *v1beta1.SpokeCluster, revision string) (string, error) {
	if !r.Operations || movedByRollout(sc) {
		return "", nil
	}
	var by *v2alpha1.OperationActor
	if ref := sc.Spec.BlueprintRef; ref != nil && ref.Revision == revision {
		by = operation.VersionChangedBy(sc)
	}
	hold, err := fleet.HoldUpgrade(ctx, r.Client, sc, revision, by)
	if err != nil {
		return "", fmt.Errorf("find what the upgrade of cluster %s waits for: %w", sc.Name, err)
	}
	return hold.Message, fleet.SayUpgrade(ctx, r.Client, sc, hold)
}

func movedByRollout(sc *v1beta1.SpokeCluster) bool {
	return sc.Status.Rollout != nil && sc.Status.Rollout.MovedAt != nil && sc.Spec.BlueprintRef != nil && sc.Spec.BlueprintRef.Revision == ""
}

// endUpgrades ends the Operations that upgrade sc to a version it is no longer to go to, and says no more of one that it waited
// for once it goes to none.
func (r *Reconciler) endUpgrades(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	if !r.Operations {
		return fleet.SayUpgrade(ctx, r.Client, sc, operation.Hold{})
	}
	at, to, awaited := sc.Status.DispatchedRevision, sc.Assigned(), fleet.Awaited(sc)
	if awaited != "" {
		ro, err := rolloutqueue.Holder(sc, func(name string) (*v1beta1.ClusterRollout, error) {
			ro := &v1beta1.ClusterRollout{}
			if err := r.uncached().Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: name}, ro); err != nil {
				return nil, client.IgnoreNotFound(err)
			}
			return ro, nil
		})
		if err != nil {
			return err
		}
		if ro == nil || ro.Over() {
			awaited = ""
		}
	}
	if err := fleet.EndUpgrades(ctx, r.Client, sc, at, to, awaited); err != nil {
		return err
	}
	if (to == "" || to == at) && awaited == "" {
		return fleet.SayUpgrade(ctx, r.Client, sc, operation.Hold{})
	}
	return nil
}
```

A cluster's blueprint is in the cluster's own namespace. `hook.upgrade.namespace` on the template says which that is, and is `vela-system` where it is left out: a template for clusters kept elsewhere has to name it.

In a rollout, what a pool runs around each cluster comes first, and then the hook:

```go
package clusterrollout

import (
	"maps"
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	clusterfleet "github.com/oam-dev/kubevela/pkg/oam/fleet"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/poolops"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func (f *fleet) runner() poolops.Runner {
	return poolops.Runner{Client: f.Client, Live: f.APIReader}
}

// poolOf is the pool sc is in, or nil.
func (f *fleet) poolOf(sc *v1beta1.SpokeCluster) (*v1beta1.ClusterPool, error) {
	name := sc.Labels[v1beta1.LabelClusterPool]
	if name == "" {
		return nil, nil
	}
	of := &v1beta1.ClusterPool{}
	if err := f.APIReader.Get(f.ctx, client.ObjectKey{Namespace: sc.Namespace, Name: name}, of); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if !metav1.IsControlledBy(sc, of) {
		return nil, nil
	}
	return of, nil
}

// beforeUpdate runs what the pool of sc has before an update, and says whether sc, which stands for c, may be moved. It has as
// long as it takes: the step's timeout is from when c is moved. Each rollout runs it once: what ran for an earlier one that never
// moved sc may be long ago.
func (f *fleet) beforeUpdate(w *wave, c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster) (bool, error) {
	pool, err := f.poolOf(sc)
	if err != nil || pool == nil {
		return err == nil, err
	}
	is, err := f.runner().BeforeUpdate(f.ctx, pool, sc, c.To+" "+string(f.ro.UID))
	if err != nil {
		return false, err
	}
	if !is.Over {
		c.Status, c.Message, c.HeldSince = v1beta1.RolloutClusterWaiting, is.Says, nil
		w.waiting = append(w.waiting, c.Name+": "+is.Says)
		return false, nil
	}
	return true, nil
}

// updating notes that sc is updated, for what its pool runs after that. It goes just ahead of the move, once nothing holds it: a
// cluster that is never moved has nothing to run after.
func (f *fleet) updating(sc *v1beta1.SpokeCluster) error {
	pool, err := f.poolOf(sc)
	if err != nil || pool == nil {
		return err
	}
	was := sc.DeepCopy()
	poolops.Updated(pool, sc)
	if maps.Equal(was.Annotations, sc.Annotations) {
		return nil
	}
	return clusterrequires.Patch(f.ctx, f.Client, sc, was, true)
}

// mayUpgrade is whether the platform's Operation for the upgrade of sc, which stands for c, has let it go, which it starts. As
// with what a pool runs before, it has as long as it takes, and one that fails is a cluster that did.
func (f *fleet) mayUpgrade(w *wave, c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster) (bool, error) {
	if !f.Operations {
		return true, nil
	}
	var by *v2alpha1.OperationActor
	if who := f.ro.Spec.Invoker; who != nil {
		by = &v2alpha1.OperationActor{User: who.User, Person: who.Person, Time: f.ro.CreationTimestamp.DeepCopy()}
	}
	hold, err := clusterfleet.HoldUpgrade(f.ctx, f.Client, sc, c.To, by)
	if err != nil {
		return false, err
	}
	says, failed := hold, hold.Reason == tenancy.RemovalOperationFailed || hold.Reason == tenancy.RemovalRestartRefused
	if failed {
		// The rollout says it, and a cluster that is held is one that still waits.
		says = opoperation.Hold{}
	}
	if err := clusterfleet.SayUpgrade(f.ctx, f.Client, sc, says); err != nil {
		return false, err
	}
	switch {
	case !hold.Held:
		return true, nil
	case failed:
		w.bad(c, "Operation "+hold.Operation+" did not succeed")
	case hold.Reason == tenancy.RemovalWaitingForOperation:
		c.Status, c.Message, c.HeldSince = v1beta1.RolloutClusterWaiting, hold.Message, nil
		w.waiting = append(w.waiting, c.Name+": "+hold.Message)
	default:
		w.hold(c, hold.Message)
	}
	return false, nil
}

// updated forgets what was run before sc was moved. It goes after the move, so that a move that has to be made again runs
// nothing again.
func (f *fleet) updated(sc *v1beta1.SpokeCluster) error {
	if sc.Annotations[v1beta1.AnnotationPoolMemberUpdating] == "" {
		return nil
	}
	was := sc.DeepCopy()
	delete(sc.Annotations, v1beta1.AnnotationPoolMemberUpdating)
	return clusterrequires.Patch(f.ctx, f.Client, sc, was, false)
}

// look sees whether sc, which stands for c, is good, and whether what its pool has after an update is over.
func (f *fleet) look(w *wave, c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster) error {
	w.look(c, sc, c.To)
	if c.Status != v1beta1.RolloutClusterMoved || sc.Annotations[v1beta1.AnnotationPoolMemberUpdated] == "" {
		return nil
	}
	pool, err := f.poolOf(sc)
	if err != nil {
		return err
	}
	if pool == nil {
		return f.runner().Forget(f.ctx, sc)
	}
	is, err := f.runner().AfterUpdate(f.ctx, pool, sc)
	if err != nil || is.Over {
		return err
	}
	w.done = slices.DeleteFunc(w.done, func(n string) bool { return n == sc.Name })
	if is.Failed {
		w.bad(c, is.Says)
		return nil
	}
	c.Status, c.Message = v1beta1.RolloutClusterMoving, is.Says
	w.waiting = append(w.waiting, sc.Name+": "+is.Says)
	return nil
}
```

## What the CLI says of it

A command that starts a change which is then held must not say it is done, nor wait for good.

| Command | Where a template is for it |
|---|---|
| `vela delete` | deletes, then asks KubeVela every 200ms, for 10 seconds at most, what it waits for. With `--wait`, the default, it then shows that beside the spinner, and exits with an error after 5 minutes. With `--wait=false` it prints *is not removed yet* and exits 0 |
| `vela delete --force` | the same, but where it is held it stops with an error **before** it deletes any resource itself: it would take away what the Operation is to back up |
| `vela delete --interactive` | refused before anything is deleted, for the same reason |
| `vela addon disable` | prints what it waits for, and exits 0 |
| `vela addon enable`, `vela addon upgrade` | looks every 5 seconds for 10 minutes at most. Held, it prints *is not upgraded yet* with the command that follows it, and exits 0 |
| `vela uninstall` | refused while an installed addon has a removal hook: KubeVela would be gone before the Operation could run |

Somebody who may not read templates goes by what the controller says on the object alone.

```go
// references/cli/delete.go
// DeleteApp delete one application
func (opt *DeleteOptions) DeleteApp(f velacmd.Factory, cmd *cobra.Command, app *v1beta1.Application) error {
	ctx := cmd.Context()

	// delete the application interactively
	if opt.Interactive {
		if tmpl, err := removalTemplate(ctx, f.Client(), app); err != nil && !kerrors.IsForbidden(err) {
			return err
		} else if tmpl != nil {
			return fmt.Errorf("OperationTemplate %s runs first when application %s/%s is deleted: delete it without --interactive", tl(tmpl.Name), app.Namespace, app.Name)
		}
		if err := opt.interactiveDelete(ctx, f, cmd, app); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Exit interactive deletion mode. You can switch to normal mode and continue with automatic deletion.\n")
		return nil
	}

	if !opt.AssumeYes {
		if !NewUserInput().AskBool(fmt.Sprintf("Are you sure to delete the application %s/%s", app.Namespace, app.Name), &UserInputOptions{opt.AssumeYes}) {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "skip deleting application %s/%s\n", app.Namespace, app.Name)
			return nil
		}
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Start deleting application %s/%s\n", app.Namespace, app.Name)

	// orphan app
	if opt.Orphan {
		if err := opt.orphan(ctx, f, app); err != nil {
			return err
		}
	}

	// delete app
	if app.DeletionTimestamp == nil {
		if err := opt.delete(ctx, f, app); err != nil {
			return err
		}
	}

	held, err := removalWaits(ctx, f.Client(), app)
	if err != nil {
		return err
	}

	// force delete the application
	if opt.Force {
		if held != "" {
			return fmt.Errorf("application %s/%s is not removed yet: %s\n--force would delete its resources first: to go on without the Operation, skip it with vela operation skip", app.Namespace, app.Name, tl(held))
		}
		if err := com.PrepareToForceDeleteTerraformComponents(ctx, f.Client(), app.Namespace, app.Name); err != nil {
			return err
		}
		if err := opt.forceDelete(ctx, f, app); err != nil {
			return err
		}
	}

	// wait for deletion finished
	if opt.Wait {
		if err := opt.wait(ctx, f, app); err != nil {
			return err
		}
	}

	if held != "" && !opt.Wait {
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Application %s/%s is not removed yet: %s\nTo see how it goes: vela operation status -n %s\n", app.Namespace, app.Name, tl(held), app.Namespace)
		return nil
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Delete application %s/%s succeeded\n", app.Namespace, app.Name)
	return nil
}

func (opt *DeleteOptions) wait(ctx context.Context, f velacmd.Factory, app *v1beta1.Application) error {
	spinner := newTrackingSpinnerWithDelay(fmt.Sprintf("deleting application %s/%s", app.Namespace, app.Name), time.Second)
	spinner.Start()
	defer spinner.Stop()
	return wait.PollUntilContextTimeout(ctx, 2*time.Second, 5*time.Minute, true, func(ctx context.Context) (done bool, err error) {
		var msg string
		done, msg, err = opt.getDeletingStatus(ctx, f, client.ObjectKeyFromObject(app))
		applySpinnerNewSuffix(spinner, msg)
		return done, err
	})
}
```

```go
package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/util/wait"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// removalTemplate is the template that runs when app is deleted, or nil: its own, or else the first of those for its components.
// One whose workloads stay has none.
func removalTemplate(ctx context.Context, cli client.Client, app *v1beta1.Application) (*v2alpha1.OperationTemplate, error) {
	var tmpl *v2alpha1.OperationTemplate
	var err error
	if target := operation.AddonTarget(app); target != nil {
		tmpl, err = operation.FindRemoval(ctx, cli, target)
	} else if !slices.Contains(app.Finalizers, oam.FinalizerOrphanResource) {
		if tmpl, err = operation.FindApplicationRemoval(ctx, cli, app); err == nil && tmpl == nil {
			tmpl, err = componentRemovalTemplate(ctx, cli, app)
		}
	}
	if meta.IsNoMatchError(err) {
		return nil, nil
	}
	return tmpl, err
}

func componentRemovalTemplate(ctx context.Context, cli client.Client, app *v1beta1.Application) (*v2alpha1.OperationTemplate, error) {
	if app.Namespace == types.DefaultKubeVelaNS {
		return nil, nil
	}
	all, err := operation.ComponentRemovals(ctx, cli)
	if err != nil {
		return nil, err
	}
	for _, c := range app.Spec.Components {
		typ, _, _ := strings.Cut(c.Type, "@")
		if tmpl, err := operation.PickComponentRemoval(all, typ); err != nil || tmpl != nil {
			return tmpl, err
		}
	}
	return nil, nil
}

// removalWaits is what the removal of app, which was just deleted, waits for, or "". Where a template is for it, or whoever
// deleted it may not read the templates, that is for KubeVela to say.
func removalWaits(ctx context.Context, cli client.Client, app *v1beta1.Application) (string, error) {
	tmpl, err := removalTemplate(ctx, cli, app)
	if err == nil && tmpl == nil {
		return "", nil
	}
	held, seen := "", false
	_ = wait.PollUntilContextTimeout(ctx, 200*time.Millisecond, removalSaid, true, func(ctx context.Context) (bool, error) {
		live := &v1beta1.Application{}
		if err := cli.Get(ctx, client.ObjectKeyFromObject(app), live); err != nil {
			seen = kerrors.IsNotFound(err)
			return seen, client.IgnoreNotFound(err)
		}
		held = removalHeld(&live.Status)
		seen = held != "" || live.Status.Phase == common.ApplicationDeleting || live.Status.GetCondition(tenancy.ConditionRemovalHeld).Status == corev1.ConditionFalse
		return seen, nil
	})
	switch {
	case seen || kerrors.IsForbidden(err):
		return held, nil
	case err != nil:
		return "", err
	}
	return fmt.Sprintf("OperationTemplate %s runs first, and KubeVela has not started it", tmpl.Name), nil
}
```

```go
// references/cli/addon_removal.go
// removalHeld is what the removal of the Application with status waits for, or "": its own Operation, or else those of its
// components.
func removalHeld(status *commontypes.AppStatus) string {
	if status == nil {
		return ""
	}
	for _, of := range []condition.ConditionType{tenancy.ConditionRemovalHeld, tenancy.ConditionComponentRemovalHeld} {
		if held := status.GetCondition(of); held.Status == corev1.ConditionTrue {
			return held.Message
		}
	}
	return ""
}

func addonTarget(name string) *v2alpha1.OperationTarget {
	return &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: name}
}

// disabledMessage is how the addon called name, which was just deleted, goes: some of them wait for an Operation first.
func disabledMessage(ctx context.Context, cli client.Client, name string) string {
	done := fmt.Sprintf("Successfully disable addon:%s", name)
	tmpl, err := operation.FindRemoval(ctx, cli, addonTarget(name))
	if (err == nil && tmpl == nil) || meta.IsNoMatchError(err) {
		return done
	}
	held := ""
	_ = wait.PollUntilContextTimeout(ctx, 200*time.Millisecond, removalSaid, true, func(ctx context.Context) (bool, error) {
		app := &v1beta1.Application{}
		if err := cli.Get(ctx, operation.TargetKey("", addonTarget(name)), app); err != nil {
			return true, client.IgnoreNotFound(err)
		}
		held = removalHeld(&app.Status)
		return held != "" || app.Status.GetCondition(tenancy.ConditionRemovalHeld).Status == corev1.ConditionFalse, nil
	})
	if held == "" {
		return done
	}
	return fmt.Sprintf("Addon %s is not removed yet: %s\nTo see how it goes: vela addon status %s", tl(name), tl(held), tl(name))
}

// checkRemovalHooks refuses to uninstall KubeVela while an addon has an Operation to run before it goes, since nothing would
// be left to run it.
func checkRemovalHooks(ctx context.Context, cli client.Client) error {
	apps := &v1beta1.ApplicationList{}
	if err := cli.List(ctx, apps, client.InNamespace(types.DefaultKubeVelaNS), client.HasLabels{oam.LabelAddonName}); err != nil {
		return err
	}
	var waits []string
	for i := range apps.Items {
		app := &apps.Items[i]
		target := operation.AddonTarget(app)
		if target == nil || app.Status.GetCondition(tenancy.ConditionRemovalHeld).Status == corev1.ConditionFalse {
			continue
		}
		if held := removalHeld(&app.Status); held != "" {
			waits = append(waits, fmt.Sprintf("%s: %s", tl(target.Name), tl(held)))
			continue
		}
		tmpl, err := operation.FindRemoval(ctx, cli, target)
		switch {
		case meta.IsNoMatchError(err):
			return nil
		case err != nil:
			return err
		case tmpl != nil:
			waits = append(waits, fmt.Sprintf("%s: runs OperationTemplate %s when it is removed: disable it with vela addon disable %s, or delete the template to go without it", tl(target.Name), tl(tmpl.Name), tl(target.Name)))
		}
	}
	if len(waits) == 0 {
		return nil
	}
	return fmt.Errorf("these addons have an Operation to run first, which needs KubeVela:\n  %s", strings.Join(waits, "\n  "))
}
```

```go
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	commontypes "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

// addonTrackInterval is how often an addon that is being enabled is looked at, and addonRunningTimeout for how long.
var addonTrackInterval, addonRunningTimeout = 5 * time.Second, 600 * time.Second

// upgradeHeldError is an addon that stays at the version it is at until an Operation lets it go on.
type upgradeHeldError struct{ addon, waits string }

func (e *upgradeHeldError) Error() string {
	return fmt.Sprintf("Addon %s is not upgraded yet: %s\nTo see how it goes: vela addon status %s", tl(e.addon), tl(e.waits), tl(e.addon))
}

// unlessHeld is err, unless it is an upgrade that waits for an Operation: that has been asked for, and is said on out.
func unlessHeld(out io.Writer, err error) error {
	var held *upgradeHeldError
	if !errors.As(err, &held) {
		return err
	}
	_, err = fmt.Fprintln(out, held.Error())
	return err
}

// upgradeHeld is what the upgrade of the addon with status waits for, or "".
func upgradeHeld(status *commontypes.AppStatus) string {
	if status == nil {
		return ""
	}
	if held := status.GetCondition(operation.ConditionUpgradeHeld); held.Status == corev1.ConditionTrue {
		return held.Message
	}
	return ""
}

// upgradeWaits is whether app, an addon at rest, is about to move to a version an Operation comes before. The controller may
// not have seen it yet: a version is a label, which leaves the generation as it was. Whoever may not read what says so is
// told nothing.
func upgradeWaits(ctx context.Context, cli client.Client, app *v1beta1.Application) bool {
	target := operation.AddonTarget(app)
	if target == nil {
		return false
	}
	to := app.Labels[oam.LabelAddonVersion]
	move, err := operation.FindMove(ctx, cli, app, to)
	if err != nil || move == nil {
		return false
	}
	tmpl, err := operation.FindUpgrade(ctx, cli, operation.AddonUpgrade(target.Name), move.From, to)
	return err == nil && tmpl != nil
}
```

```go
// references/cli/addon.go
func waitApplicationRunning(k8sClient client.Client, addonName string) error {
	if dryRun {
		return nil
	}
	start := time.Now()
	ctx := context.Background()
	var app v1beta1.Application
	spinner := newTrackingSpinnerWithDelay("Waiting addon running ...", 1*time.Second)
	spinner.Start()
	defer spinner.Stop()

	for {
		err := k8sClient.Get(ctx, types2.NamespacedName{Name: addonutil.Addon2AppName(addonName), Namespace: types.DefaultKubeVelaNS}, &app)
		if err != nil {
			return client.IgnoreNotFound(err)
		}

		phase := app.Status.Phase
		if app.Generation > app.Status.ObservedGeneration {
			phase = common2.ApplicationStarting
		} else {
			if held := upgradeHeld(&app.Status); held != "" {
				return &upgradeHeldError{addon: addonName, waits: held}
			}
			switch app.Status.Phase {
			case common2.ApplicationRunning:
				if !upgradeWaits(ctx, k8sClient, &app) {
					return nil
				}
			case common2.ApplicationWorkflowSuspending:
				fmt.Printf("Enabling suspend, please run \"vela workflow resume %s -n vela-system\" to continue", addonutil.Addon2AppName(addonName))
				return nil
			case common2.ApplicationWorkflowTerminated, common2.ApplicationWorkflowFailed:
				return errors.Errorf("Enabling failed, please run \"vela status %s -n vela-system\" to check the status of the addon", addonutil.Addon2AppName(addonName))
			default:
			}
		}

		timeConsumed := int(time.Since(start).Seconds())
		applySpinnerNewSuffix(spinner, fmt.Sprintf("Waiting addon application running. It is now in phase: %s (timeout %d/%d seconds)...",
			phase, timeConsumed, int(addonRunningTimeout.Seconds())))
		if timeConsumed > int(addonRunningTimeout.Seconds()) {
			return errors.Errorf("Enabling timeout, please run \"vela status %s -n vela-system\" to check the status of the addon", addonutil.Addon2AppName(addonName))
		}
		time.Sleep(addonTrackInterval)
	}

}
```

## A crate's own templates

A crate's `operations/` become `OperationTemplate`s, on the hub only. They have to be applied after the definitions their steps use, and after the templates they dispatch, or the webhook refuses them. So they are arranged in tiers, each a component of the crate's Application:

| | |
|---|---|
| Component | `<crate>-<line>-ops` for the first tier of a line, then `<crate>-<line>-ops-2` and so on |
| `dependsOn` | `<crate>-<line>-defs`, for each line whose definitions it uses, and the tiers it dispatches into |
| A name that isn't in the crate | is passed over here. The webhook answers for it as the template is applied |

```go
// pkg/crate/service/operations.go
// numbered is base for the first tier of a line, and base-<n> for the nth.
func (t *operationsTier) numbered(base string) string {
	if t.nth == 1 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, t.nth)
}

func (t *operationsTier) name(crateName string) string {
	return t.numbered(crateName + "-" + t.line + "-ops")
}

// component is t in the crate Application, each template carrying its crate
// identity in its metadata only.
func (t *operationsTier) component(crateName, namespace string) map[string]interface{} {
	objects := make([]interface{}, 0, len(t.objects))
	for _, o := range t.objects {
		out := deepCopyMap(o)
		stampMetadata(out, crateName, t.line, namespace)
		objects = append(objects, out)
	}
	return objectsTier(t.name(crateName), objects, "")
}

// operationsTiers arranges the operations of lines, those parsed installs,
// into tiers, each after every tier it needs.
func operationsTiers(parsed *crate.Crate, lines []string) ([]*operationsTier, error) {
	var all []*plannedOperation
	operations, definitions := map[string]*plannedOperation{}, map[string]string{}
	for _, v := range lines {
		line := parsed.Lines[v]
		if len(line.Definitions) == 0 {
			continue
		}
		for _, def := range line.Definitions {
			definitions[installedName(parsed.Name, v, def)] = v
		}
		for _, obj := range line.Operations {
			op := &plannedOperation{line: v, ref: naming.Reference(parsed.Name, v, shortName(obj)), object: obj, definitions: []string{v}}
			all = append(all, op)
			operations[installedName(parsed.Name, v, obj)] = op
		}
	}
	for _, op := range all {
		if err := op.link(operations, definitions); err != nil {
			return nil, fmt.Errorf("render crate %s: operation %s: %w", parsed.Name, op.ref, err)
		}
	}
	for _, op := range all {
		if err := op.settle(nil); err != nil {
			return nil, fmt.Errorf("render crate %s: %w", parsed.Name, err)
		}
	}

	slices.SortStableFunc(all, func(a, b *plannedOperation) int { return a.depth - b.depth })
	var tiers []*operationsTier
	last := map[string]*operationsTier{}
	depth := map[*operationsTier]int{}
	for _, op := range all {
		t := last[op.line]
		if t == nil || depth[t] != op.depth {
			nth := 1
			if t != nil {
				nth = t.nth + 1
			}
			t = &operationsTier{line: op.line, nth: nth}
			tiers = append(tiers, t)
			last[op.line], depth[t] = t, op.depth
		}
		op.tier = t
		t.objects = append(t.objects, op.object)
		for _, v := range op.definitions {
			if !slices.Contains(t.definitions, v) {
				t.definitions = append(t.definitions, v)
			}
		}
		for _, below := range op.dispatches {
			if !slices.Contains(t.operations, below.tier) {
				t.operations = append(t.operations, below.tier)
			}
		}
	}
	return tiers, nil
}

// link finds what of the crate op names: the lines of its step types, and the
// operations it dispatches. The webhook answers for a name that is not here.
func (p *plannedOperation) link(operations map[string]*plannedOperation, definitions map[string]string) error {
	tmpl := &v2alpha1.OperationTemplate{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(p.object, tmpl); err != nil {
		return err
	}
	uses := func(typ string) {
		typ, _, _ = strings.Cut(typ, "@")
		if v, ok := definitions[naming.DefinitionNameOf(typ)]; ok && !slices.Contains(p.definitions, v) {
			p.definitions = append(p.definitions, v)
		}
	}
	for _, s := range tmpl.Spec.Workflow.Steps {
		uses(s.Type)
		for _, sub := range s.SubSteps {
			uses(sub.Type)
		}
	}
	for _, s := range tmpl.Spec.Sources {
		uses(s.Type)
	}
	dispatches, err := operation.Dispatches(&tmpl.Spec)
	if err != nil {
		return err
	}
	for _, d := range dispatches {
		if below, ok := operations[naming.DefinitionNameOf(d.Template)]; ok {
			p.dispatches = append(p.dispatches, below)
		}
	}
	return nil
}

// settle works out p's depth, below the operations in above.
func (p *plannedOperation) settle(above []*plannedOperation) error {
	if p.depth > 0 {
		return nil
	}
	if i := slices.Index(above, p); i >= 0 {
		said := "operation " + p.ref
		for n, next := range append(slices.Clone(above[i+1:]), p) {
			if n > 0 {
				said += ", which"
			}
			said += " dispatches " + next.ref
		}
		return fmt.Errorf("%s again, which would never end", said)
	}
	deepest := 0
	for _, below := range p.dispatches {
		if err := below.settle(append(slices.Clone(above), p)); err != nil {
			return err
		}
		deepest = max(deepest, below.depth)
	}
	p.depth = deepest + 1
	return nil
}
```

## Who may run a hook's template

The access model hands out `invoke` by a template's category and impact, and a hook's template gets those roles as any other does. Nobody has to hold one for the hook to run, since KubeVela starts it. The category is the annotation `custom.definition.oam.dev/category` on the `OperationTemplate`, and the impact is the highest of its steps'.

```go
// pkg/controller/access/generator.go
func operationTemplates(ctx context.Context, c client.Client) ([]roles.OperationTemplate, error) {
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(OperationTemplateGVK.GroupVersion().WithKind("OperationTemplateList"))
	if err := c.List(ctx, list); err != nil {
		return nil, err
	}
	var out []roles.OperationTemplate
	for _, o := range list.Items {
		held, scope := canBeHeld(ctx, c, o.Object)
		out = append(out, roles.OperationTemplate{Namespace: o.GetNamespace(), Name: o.GetName(),
			Module: o.GetLabels()[velatypes.LabelDefinitionCrate], Category: o.GetAnnotations()[AnnotationCategory],
			Impact: TemplateImpact(o.Object), Held: held, Scope: scope})
	}
	return out, nil
}

// canBeHeld reports whether an Operation of the template obj can wait for approval, as the engine decides it, and what it runs on.
// One whose steps cannot be looked up is taken to.
func canBeHeld(ctx context.Context, c client.Client, obj map[string]interface{}) (bool, string) {
	tmpl := &v2alpha1.OperationTemplate{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(obj, tmpl); err != nil {
		return true, ""
	}
	held, _, err := oamoperation.WouldHold(ctx, c, tmpl)
	return err != nil || len(held) > 0, string(oamoperation.Scope(&tmpl.Spec.Attach))
}

// TemplateImpact is the highest impact its steps' authors declare (meta.impact), sub-steps included; a template
// that declares none is safe.
func TemplateImpact(obj map[string]interface{}) v1alpha1.OperationImpact {
	best := roles.Impacts[0]
	var walk func(steps []interface{})
	walk = func(steps []interface{}) {
		for _, st := range steps {
			m, ok := st.(map[string]interface{})
			if !ok {
				continue
			}
			if v, ok, _ := unstructured.NestedString(m, "meta", "impact"); ok {
				i := v1alpha1.OperationImpact(strings.ToLower(v))
				if roles.ImpactRank(i) > roles.ImpactRank(best) {
					best = i
				}
			}
			if sub, ok, _ := unstructured.NestedSlice(m, "subSteps"); ok {
				walk(sub)
			}
		}
	}
	if steps, ok, _ := unstructured.NestedSlice(obj, "spec", "workflow", "steps"); ok {
		walk(steps)
	}
	if roles.ImpactRank(best) >= len(roles.Impacts) {
		// An impact nobody recognises is treated as the worst.
		return roles.Impacts[len(roles.Impacts)-1]
	}
	return best
}
```

## Taking the finalizer off

A held object is only there because of its finalizer. Whoever takes that off has skipped the Operation, so they are asked for the same: `skip` on each template that holds it. KubeVela's own account is let through, as nothing holds the object by the time it does so. `Decider` is asked, and the refusal says what is held and which template it needs.

```go
package application

import (
	"context"
	"fmt"
	"slices"

	corev1 "k8s.io/api/core/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// droppedFinalizer reports whether an update takes off the finalizer that an Application stays for until KubeVela has
// collected it.
func droppedFinalizer(old, app *v1beta1.Application) bool {
	return slices.Contains(old.Finalizers, oam.FinalizerResourceTracker) && !slices.Contains(app.Finalizers, oam.FinalizerResourceTracker)
}

// mayNotLetGo is why whoever made req may not have app go at once, or "". While it waits for an Operation, that is to skip the
// Operation, and asks for the same: skip on its template. KubeVela itself takes the finalizer off once nothing holds app.
func (h *ValidatingHandler) mayNotLetGo(ctx context.Context, app *v1beta1.Application, req admission.Request) (string, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return "", nil
	}
	for _, by := range []struct {
		condition condition.ConditionType
		holders   func(context.Context, client.Reader, *v1beta1.Application) ([]*v2alpha1.OperationTemplate, error)
	}{{tenancy.ConditionRemovalHeld, operation.HoldersOf}, {tenancy.ConditionComponentRemovalHeld, operation.LeavingHoldersOf}} {
		held := app.Status.GetCondition(by.condition)
		if held.Status != corev1.ConditionTrue {
			continue
		}
		holders, err := by.holders(ctx, h.Client, app)
		if err != nil {
			return "", fmt.Errorf("find what the removal of Application %s waits for: %w", app.Name, err)
		}
		if why, err := h.mayNotSkip(ctx, app, held.Message, holders, req); why != "" || err != nil {
			return why, err
		}
	}
	return "", nil
}

// mayNotSkip is why whoever made req may not do without what holders, which hold app, do first, or "".
func (h *ValidatingHandler) mayNotSkip(ctx context.Context, app *v1beta1.Application, held string, holders []*v2alpha1.OperationTemplate, req admission.Request) (string, error) {
	decider := h.Decider
	if decider == nil {
		decider = access.Logged(access.Review{Client: h.Client})
	}
	t, err := operation.MayNotSkip(ctx, h.Client, decider, app.Namespace, access.Subject{User: req.UserInfo.Username, Groups: req.UserInfo.Groups}, holders)
	if err != nil || t == nil {
		return "", err
	}
	return fmt.Sprintf("application %s/%s is held: %s. Taking its finalizer off would let it go at once, with its resources left behind, and no role %s holds grants skip on OperationTemplate %s/%s",
		app.Namespace, app.Name, held, req.UserInfo.Username, t.Namespace, t.Name), nil
}
```

```go
// Package clusterremoval has a SpokeCluster that waits for an Operation before it goes be let go only by who may skip that.
package clusterremoval

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// ValidatingPath is where the API server sends an update that takes SpokeClusterRemovalFinalizer off a SpokeCluster. vela-core
// serves it, not vela-cluster-core, which may read neither Operations nor what anybody may do.
const ValidatingPath = "/validating-core-oam-dev-v1beta1-clusterremovals"

// Register serves ValidatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Validator{Client: mgr.GetClient(), Reader: mgr.GetAPIReader(), Decider: access.Logged(access.Review{Client: mgr.GetClient()})}})
}

// Validator refuses to take SpokeClusterRemovalFinalizer off a SpokeCluster that waits for an Operation, which lets it go at once,
// to whoever may not skip that Operation. vela-core itself takes it off once nothing holds the cluster, or no template is for it
// any more. What holds it is read through Reader, past the cache.
type Validator struct {
	Client  client.Client
	Reader  client.Reader
	Decider access.Decider
}

// Handle implements admission.Handler.
func (h Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Update || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return admission.Allowed("")
	}
	was, next := &v1beta1.SpokeCluster{}, &v1beta1.SpokeCluster{}
	if err := json.Unmarshal(req.OldObject.Raw, was); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if err := json.Unmarshal(req.Object.Raw, next); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	held := meta.FindStatusCondition(was.Status.Conditions, tenancy.ConditionRemovalHeld)
	if !controllerutil.ContainsFinalizer(was, v1beta1.SpokeClusterRemovalFinalizer) || controllerutil.ContainsFinalizer(next, v1beta1.SpokeClusterRemovalFinalizer) ||
		held == nil || held.Status != "True" {
		return admission.Allowed("")
	}
	holders, err := operation.ClusterHoldersOf(ctx, h.Reader, was)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, fmt.Errorf("find what the removal of cluster %s waits for: %w", was.Name, err))
	}
	t, err := operation.MayNotSkip(ctx, h.Client, h.Decider, was.Namespace, access.Subject{User: req.UserInfo.Username, Groups: req.UserInfo.Groups}, holders)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if t == nil {
		return admission.Allowed("")
	}
	why := fmt.Sprintf("cluster %s/%s is held: %s. Taking its finalizer %s off would let it go at once, and no role %s holds grants skip on OperationTemplate %s/%s",
		was.Namespace, was.Name, held.Message, v1beta1.SpokeClusterRemovalFinalizer, req.UserInfo.Username, t.Namespace, t.Name)
	if access.AccessMode == access.ModeAudit {
		return admission.Allowed("").WithWarnings("--access-mode=enforce would refuse this: " + why)
	}
	return admission.Denied(why)
}
```

## Restarting what holds a removal or an upgrade

A Tenant's admin may not see the Operation that removes it, which is in the platform's namespace. They ask by an annotation on what is held, with their own name as its value, and the controller restarts the Operation for them.

```go
package tenancy

import (
	"context"
	"encoding/json"
	"fmt"

	authnv1 "k8s.io/api/authentication/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

// RestartRemoval asks, as whoever cli acts as, for the failed Operation that the removal of o waits for to run again. o is a
// Tenant or a Project. Admission lets whoever may delete it, who need not be able to see the Operation.
func RestartRemoval(ctx context.Context, cli client.Client, o client.Object) error {
	return askFor(ctx, cli, o, AnnotationRestartRemoval)
}

// RestartUpgrade asks, as whoever cli acts as, for the failed Operation that the upgrade of t waits for to run again.
// Admission lets whoever may change t, who need not be able to see the Operation.
func RestartUpgrade(ctx context.Context, cli client.Client, t *v1alpha1.Tenant) error {
	return askFor(ctx, cli, t, AnnotationRestartUpgrade)
}

// askFor puts the name of whoever cli acts as in annotation on o.
func askFor(ctx context.Context, cli client.Client, o client.Object, annotation string) error {
	who := &authnv1.SelfSubjectReview{}
	if err := cli.Create(ctx, who); err != nil {
		return fmt.Errorf("find who is asking: %w", err)
	}
	raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{
		"annotations": map[string]string{annotation: who.Status.UserInfo.Username}}})
	if err != nil {
		return err
	}
	return cli.Patch(ctx, o, client.RawPatch(types.MergePatchType, raw))
}
```

Two ValidatingAdmissionPolicies, `vela-tenancy-restart-removal` and `vela-tenancy-restart-upgrade`, keep that honest. They match an update that adds or changes the annotation, and let it through only where:

- the condition, `RemovalHeld` or `UpgradeHeld`, is `True` with the reason `OperationFailed` or `RestartRefused`, so there is something to restart;
- the value is the name of whoever makes the request;
- they may `delete` the object, for a removal, or `update` it, for an upgrade.

A `CREATE` with the annotation is refused, and the controller's own account is passed over.
