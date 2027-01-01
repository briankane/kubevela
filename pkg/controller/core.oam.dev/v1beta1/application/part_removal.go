/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package application

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/cache"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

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

var _ composition.Removals = (*partRemovals)(nil)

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

// load reads what is asked of p, once.
func (p *partRemovals) load() error {
	if p.read {
		return nil
	}
	var err error
	if p.free, err = nothingWaits(p.ctx, p.cli, p.h.app); err != nil {
		return err
	}
	if p.ops, err = operation.PartsLeavingOf(p.ctx, p.cli, p.h.app); err != nil {
		return err
	}
	if p.templates, err = operation.ComponentRemovals(p.ctx, p.cli); err != nil {
		return err
	}
	if p.revisions, err = appkeeper.ListApplicationRevisions(p.ctx, p.cli, p.h.app.Name, p.h.app.Namespace); err != nil {
		return fmt.Errorf("list the Application's revisions: %w", err)
	}
	p.read = true
	return nil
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

// removedBy is who had something that component had in cluster go: whoever last changed that since last was rolled out, where it is
// there still, or else whoever had the component itself go.
func removedBy(app *v1beta1.Application, last *v1beta1.ApplicationRevision, component, cluster string) *v2alpha1.OperationRemovedBy {
	of := operation.Left{Component: component, Cluster: cluster}
	for _, c := range app.Spec.Components {
		if c.Name != component || app.DeletionTimestamp != nil {
			continue
		}
		if _, moved := operation.Moved(app, component, cluster); !moved {
			return &v2alpha1.OperationRemovedBy{User: lastChangedBy(app, last, app.Spec.Components, component)}
		}
		of.Is.Type = bare(c.Type)
	}
	return operation.TakenOutBy(app, of)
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

// entries are those of the parts that have an Operation.
func (p *partRemovals) entries() []v1beta1.CompositionEntry {
	store := p.h.resourceKeeper.Compositions()
	return slices.DeleteFunc(append(store.List(), store.Retired()...), func(e v1beta1.CompositionEntry) bool {
		return e.Leaving == nil || e.Leaving.Operation == ""
	})
}

// waiting are the parts that wait, as status.leaving has them.
func (p *partRemovals) waiting() ([]common.LeavingComponent, error) {
	if p == nil {
		return nil, nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	entries := slices.DeleteFunc(p.entries(), func(e v1beta1.CompositionEntry) bool { return e.Leaving.LetGo })
	if len(entries) == 0 {
		return nil, nil
	}
	if err := p.load(); err != nil || p.free {
		return nil, err
	}
	var out []common.LeavingComponent
	for _, e := range entries {
		hold, asked := p.holds[e.Leaving.Operation]
		name, op := "", p.ops[e.Leaving.Operation]
		if op != nil {
			name = op.Name
			if !asked {
				hold = operation.Standing(op)
			}
		} else if !asked {
			hold = operation.Hold{Held: true, Message: "waits for its Operation to start"}
		}
		if !hold.Held {
			continue
		}
		out = append(out, common.LeavingComponent{Component: rootOf(e.Path), Part: e.Path, Type: bare(e.Type), Cluster: normaliseCluster(e.Cluster),
			Namespace: e.Namespace, Revision: e.Leaving.Revision, Operation: name, State: leavingState(hold.Reason), Message: hold.Message})
	}
	slices.SortFunc(out, func(a, b common.LeavingComponent) int {
		return slices.Compare([]string{a.Part, a.Cluster}, []string{b.Part, b.Cluster})
	})
	return out, nil
}

// sayPartsLeaving has app's status say which parts wait, beside the components it says so of already.
func (h *AppHandler) sayPartsLeaving() error {
	parts, err := h.partRemovals.waiting()
	if err != nil {
		return err
	}
	all := slices.DeleteFunc(slices.Clone(h.app.Status.Leaving), func(c common.LeavingComponent) bool { return c.Part != "" })
	h.app.Status.Leaving = append(all, parts...)
	sayHeld(h.app, h.app.Status.Leaving)
	return nil
}

// noPartsLeave ends the Operations of parts that status.leaving still has, where the Application has no composition left.
func (h *AppHandler) noPartsLeave() error {
	if h.partRemovals == nil || !slices.ContainsFunc(h.app.Status.Leaving, func(c common.LeavingComponent) bool { return c.Part != "" }) {
		return nil
	}
	if err := h.partRemovals.endStale(); err != nil {
		return err
	}
	return h.sayPartsLeaving()
}

// inLeaving reports whether e is, or is in, a part that is to be deleted, among entries.
func inLeaving(entries []v1beta1.CompositionEntry, e v1beta1.CompositionEntry) bool {
	return slices.ContainsFunc(entries, func(of v1beta1.CompositionEntry) bool {
		return of.Leaving != nil && of.Retired == e.Retired && normaliseCluster(of.Cluster) == normaliseCluster(e.Cluster) &&
			(e.Path == of.Path || strings.HasPrefix(e.Path, of.Path+"/"))
	})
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
