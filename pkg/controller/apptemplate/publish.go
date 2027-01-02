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

// Package apptemplate publishes ApplicationTemplates on the hub (KEP-2.9).
package apptemplate

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
	"github.com/kubevela/kube-trigger/pkg/engine"
	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/apptemplate/registry"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/validation"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/sources"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// retry is how soon a template that waits for the hub, for something it requires or a definition that fits, is looked at again.
const retry = 20 * time.Second

// Reasons the Published condition gives.
const (
	ReasonPublished   = "Published"
	ReasonDraft       = "Draft"
	ReasonRequires    = "RequirementsNotMet"
	ReasonDoesNotFit  = "DoesNotFit"
	ReasonInvalid     = "Invalid"
	ReasonBadVersion  = "InvalidVersion"
	ReasonChanged     = "VersionChanged"
	ReasonUnsupported = "NamespaceNotSupported"
)

// Publisher makes an ApplicationTemplateRevision of each version of a template that is published.
type Publisher struct {
	Client client.Client
	// Check renders what the template makes with this hub's definitions. Nil is checkComponents.
	Check func(ctx context.Context, cli client.Client, app *v1beta1.Application) error
}

// refusal is why a template is not published.
type refusal struct{ reason, message string }

func (r refusal) Error() string { return r.message }

// Reconcile implements reconcile.Reconciler.
func (r *Publisher) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	t := &v1alpha1.ApplicationTemplate{}
	if err := r.Client.Get(ctx, req.NamespacedName, t); err != nil {
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}
	if !t.DeletionTimestamp.IsZero() {
		return reconcile.Result{}, nil
	}
	message, err := r.publish(ctx, t)
	cond := metav1.Condition{Type: apptemplate.ConditionPublished, Status: metav1.ConditionTrue, Reason: ReasonPublished, Message: message, ObservedGeneration: t.Generation}
	var refused refusal
	switch {
	case errors.As(err, &refused):
		cond.Status, cond.Reason, cond.Message = metav1.ConditionFalse, refused.reason, refused.message
	case err != nil:
		return reconcile.Result{}, err
	}
	latest, err := r.latest(ctx, t)
	if err != nil {
		return reconcile.Result{}, err
	}
	next := t.Status.DeepCopy()
	next.LatestRevision = latest
	meta.SetStatusCondition(&next.Conditions, cond)
	if !equality.Semantic.DeepEqual(&t.Status, next) {
		t.Status = *next
		if err := r.Client.Status().Update(ctx, t); err != nil {
			return reconcile.Result{}, client.IgnoreNotFound(err)
		}
	}
	if cond.Reason == ReasonRequires || cond.Reason == ReasonDoesNotFit {
		return reconcile.Result{RequeueAfter: retry}, nil
	}
	return reconcile.Result{}, nil
}

// publish makes the revision of the template's version where there is none, and returns what to say of it.
func (r *Publisher) publish(ctx context.Context, t *v1alpha1.ApplicationTemplate) (string, error) {
	version := strings.TrimPrefix(t.Annotations[v1alpha1.AnnotationTemplateVersion], "v")
	if version == "" {
		return "", refusal{ReasonDraft, "a draft: nothing can install it until " + v1alpha1.AnnotationTemplateVersion + " gives it a version"}
	}
	if _, err := semver.StrictNewVersion(version); err != nil {
		return "", refusal{ReasonBadVersion, version + " is not a semantic version, such as 1.2.0"}
	}
	if t.Namespace != oam.SystemDefinitionNamespace {
		return "", refusal{ReasonUnsupported, "templates are published in " + oam.SystemDefinitionNamespace + " only"}
	}
	said, hash := "version "+version, tenancy.SpecHash(t.Spec)
	name := tenancy.RevisionName(t.Name, version)
	rev := &v1alpha1.ApplicationTemplateRevision{}
	err := r.Client.Get(ctx, client.ObjectKey{Namespace: t.Namespace, Name: name}, rev)
	switch {
	case err == nil && rev.Labels[oam.LabelTemplateName] != t.Name:
		return "", refusal{ReasonChanged, fmt.Sprintf("%s is a revision of template %s", name, rev.Labels[oam.LabelTemplateName])}
	case err == nil && rev.Spec.Hash != hash:
		return "", refusal{ReasonChanged, fmt.Sprintf("version %s is published with other content: a change needs a new version", version)}
	case err == nil:
		return said, nil
	case !kerrors.IsNotFound(err):
		return "", err
	}

	out, err := apptemplate.Render(t.Spec, apptemplate.Install{Name: t.Name})
	// Some of its parameters may have no default, so there is nothing to render until it is installed.
	rendered := err == nil
	if err != nil && !errors.Is(err, apptemplate.ErrParameters) {
		return "", refusal{ReasonInvalid, err.Error()}
	}
	if err := apptemplate.CheckContent(ctx, t.Spec); err != nil {
		return "", refusal{ReasonInvalid, err.Error()}
	}

	ctx = oamutil.SetNamespaceInCtx(ctx, t.Namespace)
	pinned, err := apptemplate.Resolve(ctx, r.Client, t.Spec.Requires)
	var unmet apptemplate.Unmet
	switch {
	case errors.As(err, &unmet):
		return "", refusal{ReasonRequires, unmet.Error()}
	case kerrors.ReasonForError(err) != metav1.StatusReasonUnknown:
		return "", err
	case err != nil:
		return "", refusal{ReasonInvalid, err.Error()}
	}
	if rendered {
		out.Pin(pinned)
		check := r.Check
		if check == nil {
			check = checkRendered
		}
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: t.Namespace, Name: t.Name}, Spec: out.Spec()}
		if err := check(ctx, r.Client, app); err != nil {
			return "", refusal{ReasonDoesNotFit, "with its defaults it does not render on this hub: " + err.Error()}
		}
	} else {
		said += "; not rendered here, as it has parameters that must be set"
	}
	rev = &v1alpha1.ApplicationTemplateRevision{
		ObjectMeta: metav1.ObjectMeta{Namespace: t.Namespace, Name: name, Labels: map[string]string{oam.LabelTemplateName: t.Name}},
		Spec:       v1alpha1.ApplicationTemplateRevisionSpec{Version: version, Hash: hash, Template: t.Spec, Definitions: pinned},
	}
	if err := r.Client.Create(ctx, rev); err != nil {
		if kerrors.IsInvalid(err) {
			return "", refusal{ReasonInvalid, err.Error()}
		}
		return "", err
	}
	return said, nil
}

// checkRendered renders app's components and traits with their definitions and builds its triggers, as admission does for
// an Application.
func checkRendered(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	ctx = validation.WithValidationOnly(ctx)
	p := appfile.NewApplicationParser(cli)
	af, err := p.GenerateAppFile(ctx, app)
	if err != nil {
		return err
	}
	if err := p.ValidateCUESchematicAppfile(ctx, af); err != nil {
		return err
	}
	return checkTriggers(ctx, cli, app)
}

// checkTriggers builds app's triggers without running any. One whose properties hold an expression is known only where it
// is installed.
func checkTriggers(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	if len(app.Spec.Triggers) == 0 {
		return nil
	}
	kinds, err := apptrigger.KindsIn(ctx, cli, cli.RESTMapper(), app.Namespace)
	if err != nil {
		return err
	}
	// Whether an install sets a publishVersion, which update-revision needs, is for whoever installs it.
	app = app.DeepCopy()
	oam.SetPublishVersion(app, "check")
	unresolved := apptrigger.Resolutions{}
	for _, t := range app.Spec.Triggers {
		if sources.HoldsExpression(t.Source.Properties) {
			unresolved[t.Name] = apptrigger.Resolution{For: t.Source.Properties.Raw, Waiting: "resolved where it is installed"}
		}
	}
	errs := apptrigger.Build(ctx, app, apptrigger.Settings{Kinds: kinds, Sources: apptrigger.DefinitionSources{Client: cli}},
		func(v1beta1.ApplicationTriggerAction) (engine.Action, error) { return engine.ActionFunc(nil), nil }, unresolved).Errors()
	for i, t := range app.Spec.Triggers {
		if e := apptrigger.CheckDefinition(ctx, cli, t.Action, field.NewPath("spec", "triggers").Index(i).Child("action")); e != nil {
			errs = append(errs, e)
		}
	}
	return errs.ToAggregate()
}

// latest is the revision of the newest release of t, or of its newest prerelease where it has no release.
func (r *Publisher) latest(ctx context.Context, t *v1alpha1.ApplicationTemplate) (string, error) {
	var list v1alpha1.ApplicationTemplateRevisionList
	if err := r.Client.List(ctx, &list, client.InNamespace(t.Namespace), client.MatchingLabels{oam.LabelTemplateName: t.Name}); err != nil {
		return "", err
	}
	var versions []string
	for _, rev := range list.Items {
		versions = append(versions, rev.Spec.Version)
	}
	if newest, _ := registry.Newest(registry.NewestFirst(versions)); newest != "" {
		return tenancy.RevisionName(t.Name, newest), nil
	}
	return "", nil
}

// SetupWithManager watches templates and their revisions.
func (r *Publisher) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).Named("application-template-publish").
		For(&v1alpha1.ApplicationTemplate{}).
		Watches(&v1alpha1.ApplicationTemplateRevision{}, ofTemplate).
		Complete(r)
}

// ofTemplate is the template a revision is of.
var ofTemplate = handler.EnqueueRequestsFromMapFunc(func(_ context.Context, o client.Object) []reconcile.Request {
	name := o.GetLabels()[oam.LabelTemplateName]
	if name == "" {
		return nil
	}
	return []reconcile.Request{{NamespacedName: client.ObjectKey{Namespace: o.GetNamespace(), Name: name}}}
})
