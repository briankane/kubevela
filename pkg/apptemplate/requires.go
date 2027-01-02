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

package apptemplate

import (
	"context"
	"fmt"
	"strings"

	"github.com/Masterminds/semver/v3"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	velaversion "github.com/oam-dev/kubevela/version"
)

// CheckRanges says which version in requires is not a range.
func CheckRanges(r v1alpha1.TemplateRequires) error {
	check := func(what, version string) error {
		if version == "" {
			return nil
		}
		if _, err := semver.NewConstraint(version); err != nil {
			return fmt.Errorf("requires: the version of %s, %q, is not a range such as \">=1.2 <2\"", what, version)
		}
		return nil
	}
	if err := check("vela", r.Vela); err != nil {
		return err
	}
	for _, a := range r.Addons {
		if err := check("addon "+a.Name, a.Version); err != nil {
			return err
		}
	}
	for _, d := range r.Definitions {
		if strings.Contains(d.Name, "@") {
			return fmt.Errorf("requires: %s names a revision, which means something on one hub only: give a version range", d.Name)
		}
		if ofTrigger(d.Kind) && d.Version != "" {
			return fmt.Errorf("requires: %s %s has a version range, and a definition of that kind has no version", d.Kind, d.Name)
		}
		if err := check(string(d.Kind)+" "+d.Name, d.Version); err != nil {
			return err
		}
	}
	return nil
}

// Unmet is everything a template requires that is not on the hub.
type Unmet []string

func (u Unmet) Error() string { return "needs " + strings.Join(u, "; ") }

// within reports whether version is in a range that CheckRanges passed. Prereleases are compared as semver orders them:
// 2.1.0-beta.1 is in ">=2.0", and 2.0.0-beta.1 is not.
func within(rng, version string) bool {
	if rng == "" {
		return true
	}
	c, err := semver.NewConstraint(rng)
	if err != nil {
		return false
	}
	v, err := semver.NewVersion(version)
	if err != nil {
		return false
	}
	c.IncludePrerelease = true
	return c.Check(v)
}

func ranged(what, rng string) string { return strings.TrimSpace(what + " " + rng) }

// Resolve checks what a template requires against the hub, and pins each definition at the revision it has there. What is
// missing is returned as Unmet, all of it at once. ctx carries the namespace the template lives in.
func Resolve(ctx context.Context, cli client.Client, r v1alpha1.TemplateRequires) ([]v1alpha1.PinnedDefinition, error) {
	if err := CheckRanges(r); err != nil {
		return nil, err
	}
	var unmet Unmet
	// A build with no release version, as in development, is not held to a range.
	if v := velaversion.VelaVersion; velaversion.IsOfficialKubeVelaVersion(v) && !within(r.Vela, v) {
		unmet = append(unmet, fmt.Sprintf("KubeVela %s, and this is %s", r.Vela, v))
	}
	for _, a := range r.Addons {
		app := &v1beta1.Application{}
		err := cli.Get(ctx, types.NamespacedName{Namespace: oam.SystemDefinitionNamespace, Name: "addon-" + a.Name}, app)
		switch version := app.Labels[oam.LabelAddonVersion]; {
		case kerrors.IsNotFound(err):
			unmet = append(unmet, ranged("addon "+a.Name, a.Version)+", which is not enabled")
		case err != nil:
			return nil, err
		case !within(a.Version, version):
			unmet = append(unmet, fmt.Sprintf("addon %s %s, and %s is enabled", a.Name, a.Version, version))
		}
	}
	var pinned []v1alpha1.PinnedDefinition
	for _, d := range r.Definitions {
		p, missing, err := pin(ctx, cli, d)
		switch {
		case err != nil:
			return nil, err
		case missing != "":
			unmet = append(unmet, missing)
		default:
			pinned = append(pinned, p)
		}
	}
	if len(unmet) > 0 {
		return nil, unmet
	}
	return pinned, nil
}

// pin finds d on the hub, or says what is missing. The version is the pinned revision's own, since the definition may have
// changed since its newest revision was made.
func pin(ctx context.Context, cli client.Client, d v1alpha1.RequiredDefinition) (v1alpha1.PinnedDefinition, string, error) {
	what := ranged(string(d.Kind)+" "+d.Name, d.Version)
	out := v1alpha1.PinnedDefinition{Kind: d.Kind, Name: d.Name}
	if ofTrigger(d.Kind) {
		// These have no revisions, so an install uses them as they are.
		out.Type = d.Name
		missing, err := missingOfTrigger(ctx, cli, d)
		return out, missing, err
	}
	def, kind, err := definitionOf(d.Kind)
	if err != nil {
		return out, "", err
	}
	resolved, err := appfile.ResolveType(ctx, cli, d.Name, kind)
	if err != nil {
		return out, what + ": " + err.Error(), nil
	}
	if err := oamutil.GetDefinition(ctx, cli, def, resolved.Name); err != nil {
		if kerrors.IsNotFound(err) {
			return out, what + ", which is not on this hub", nil
		}
		return out, "", err
	}
	latest := latestRevision(def)
	if latest == nil {
		return out, what + ", which has no revision yet", nil
	}
	rev := &v1beta1.DefinitionRevision{}
	if err := cli.Get(ctx, types.NamespacedName{Namespace: def.GetNamespace(), Name: latest.Name}, rev); err != nil {
		if kerrors.IsNotFound(err) {
			return out, what + ", whose newest revision is not there yet", nil
		}
		return out, "", err
	}
	out.Version = versionIn(d.Kind, rev)
	switch {
	case d.Version != "" && out.Version == "":
		return out, what + ", and the one here has no version", nil
	case !within(d.Version, out.Version):
		return out, fmt.Sprintf("%s, and %s is here", what, out.Version), nil
	}
	out.Type = d.Name
	// A crate's type names its line, and stays on it.
	if strings.Contains(d.Name, "/") {
		out.RevisionHash = latest.RevisionHash
	} else {
		// The revision's name says how it is pinned: @v1.4.0 for a definition with a version of its own, where @v7 would mean
		// release 7, and @v7 for one without.
		out.Type = resolved.Name + "@" + strings.TrimPrefix(latest.Name, resolved.Name+"-")
	}
	return out, "", nil
}

// ofTrigger is whether a kind is one that triggers use, found in vela-system by name alone.
func ofTrigger(kind v1alpha1.DefinitionKind) bool {
	return kind == v1alpha1.DefinitionKindTrigger || kind == v1alpha1.DefinitionKindAction
}

// missingOfTrigger says why a trigger here could not use d, or nothing where it could.
func missingOfTrigger(ctx context.Context, cli client.Reader, d v1alpha1.RequiredDefinition) (string, error) {
	what := string(d.Kind) + " " + d.Name
	if !utilfeature.DefaultFeatureGate.Enabled(features.EnableApplicationTriggers) {
		return what + ", and triggers are off on this hub: turn on the EnableApplicationTriggers feature gate", nil
	}
	load := apptrigger.LoadAction
	if d.Kind == v1alpha1.DefinitionKindTrigger {
		if apptrigger.IsBuiltinSource(d.Name) {
			return "", nil
		}
		load = apptrigger.LoadTrigger
	}
	_, err := load(ctx, cli, d.Name)
	switch {
	case err == nil:
		return "", nil
	case kerrors.ReasonForError(err) != metav1.StatusReasonUnknown:
		return "", err
	}
	return what + ": " + err.Error(), nil
}

// definitionOf is an empty definition of a kind, and what the rest of KubeVela calls the kind.
func definitionOf(kind v1alpha1.DefinitionKind) (client.Object, velatypes.CapType, error) {
	switch kind {
	case v1alpha1.DefinitionKindComponent:
		return &v1beta1.ComponentDefinition{}, velatypes.TypeComponentDefinition, nil
	case v1alpha1.DefinitionKindTrait:
		return &v1beta1.TraitDefinition{}, velatypes.TypeTrait, nil
	case v1alpha1.DefinitionKindPolicy:
		return &v1beta1.PolicyDefinition{}, velatypes.TypePolicy, nil
	case v1alpha1.DefinitionKindWorkflowStep:
		return &v1beta1.WorkflowStepDefinition{}, velatypes.TypeWorkflowStep, nil
	case v1alpha1.DefinitionKindSource:
		return &v1beta1.SourceDefinition{}, velatypes.TypeSource, nil
	}
	return nil, "", fmt.Errorf("requires: %q is not a kind of definition", kind)
}

func latestRevision(def client.Object) *common.Revision {
	switch d := def.(type) {
	case *v1beta1.ComponentDefinition:
		return d.Status.LatestRevision
	case *v1beta1.TraitDefinition:
		return d.Status.LatestRevision
	case *v1beta1.PolicyDefinition:
		return d.Status.LatestRevision
	case *v1beta1.WorkflowStepDefinition:
		return d.Status.LatestRevision
	case *v1beta1.SourceDefinition:
		return d.Status.LatestRevision
	}
	return nil
}

func versionIn(kind v1alpha1.DefinitionKind, rev *v1beta1.DefinitionRevision) string {
	switch kind {
	case v1alpha1.DefinitionKindComponent:
		return rev.Spec.ComponentDefinition.Spec.Version
	case v1alpha1.DefinitionKindTrait:
		return rev.Spec.TraitDefinition.Spec.Version
	case v1alpha1.DefinitionKindPolicy:
		return rev.Spec.PolicyDefinition.Spec.Version
	case v1alpha1.DefinitionKindWorkflowStep:
		return rev.Spec.WorkflowStepDefinition.Spec.Version
	case v1alpha1.DefinitionKindSource:
		return rev.Spec.SourceDefinition.Spec.Version
	}
	return ""
}
