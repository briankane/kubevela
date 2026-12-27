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

package operation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/oam"
	kubevelaapp "github.com/oam-dev/kubevela/pkg/utils/app"
)

// RollbackPlan is what a rollback of an Application's workflow would do.
type RollbackPlan struct {
	// To is the revision the Application goes back to.
	To *v1beta1.ApplicationRevision
	// Deletes are the newer revisions that go with it, newest first: those that did not succeed or were not published.
	Deletes []*v1beta1.ApplicationRevision
}

// DeletedNames are the names of the revisions that go.
func (p *RollbackPlan) DeletedNames() []string {
	var out []string
	for _, rev := range p.Deletes {
		out = append(out, rev.Name)
	}
	return out
}

func checkRollback(app *v1beta1.Application) error {
	if w := app.Status.Workflow; w != nil && !w.Terminated && !w.Suspend && !w.Finished {
		return fmt.Errorf("can not rollback a running workflow")
	}
	return nil
}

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

// RevisionName is the revision of app that given names: in full, or by its number as v3 or 3.
func RevisionName(app *v1beta1.Application, given string) string {
	if strings.HasPrefix(given, app.Name+"-v") {
		return given
	}
	return app.Name + "-v" + strings.TrimPrefix(given, "v")
}

// ErrAtRevision is that of a rollback to the revision the Application has already.
var ErrAtRevision = errors.New("nothing to roll back")

// CheckRollbackTo is an error where app may not be put back to a revision that is named: VelaUX deploys the ones it
// manages from its own copy, and would undo it.
func CheckRollbackTo(app *v1beta1.Application) error {
	if app.Labels[velatypes.LabelSourceOfTruth] != velatypes.FromUX {
		return nil
	}
	name := app.Annotations[oam.AnnotationAppName]
	if name == "" {
		name = app.Name
	}
	return fmt.Errorf("%s is managed in VelaUX, which would undo this the next time it deploys: roll it back on its page there, /applications/%s/revisions", app.Name, name)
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
	if equality.Semantic.DeepEqual(app.Spec, rev.Spec.Application.Spec) {
		return "", already
	}
	if err := checkRollback(app); err != nil {
		return "", err
	}
	app.Spec = rev.Spec.Application.Spec
	return name, cli.Update(ctx, app)
}

// ScheduleRestart has KubeVela restart app's workflow at a time, or again and again. A run under way finishes first.
func ScheduleRestart(ctx context.Context, cli client.Client, app *v1beta1.Application, restart oam.WorkflowRestart) error {
	if err := restart.CheckMinimum(); err != nil {
		return err
	}
	value := "true"
	switch {
	case restart.Recurring:
		value = restart.Every.String()
	case !restart.Now:
		value = restart.At.UTC().Format(time.RFC3339)
	}
	return annotateRestart(ctx, cli, app, &value)
}

// CancelRestart drops the restarts scheduled for app's workflow, and says whether there were any.
func CancelRestart(ctx context.Context, cli client.Client, app *v1beta1.Application) (bool, error) {
	annotated := app.Annotations[oam.AnnotationWorkflowRestart] != ""
	if !annotated && app.Status.WorkflowRestartScheduledAt == nil {
		return false, nil
	}
	// The annotation goes first, or KubeVela would schedule the restart from it again.
	if err := annotateRestart(ctx, cli, app, nil); err != nil {
		return false, err
	}
	return true, cli.Status().Patch(ctx, app, client.RawPatch(types.MergePatchType, []byte(`{"status":{"workflowRestartScheduledAt":null}}`)))
}

func annotateRestart(ctx context.Context, cli client.Client, app *v1beta1.Application, value *string) error {
	patch, err := json.Marshal(map[string]any{"metadata": map[string]any{"annotations": map[string]*string{oam.AnnotationWorkflowRestart: value}}})
	if err != nil {
		return err
	}
	return cli.Patch(ctx, app, client.RawPatch(types.MergePatchType, patch))
}
