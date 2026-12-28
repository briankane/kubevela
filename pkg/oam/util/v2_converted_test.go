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

package util_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	defv2alpha1 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/util"
)

// A policy or source written as a Definitions 2.0 Definition is read as the
// PolicyDefinition or SourceDefinition its revision records: the latest, or
// the one @v<n> pins. A Definition of another role, or one with no revision
// yet, is no such definition.
func TestAV2PolicyOrSourceIsReadAsItsConvertedDefinition(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, defv2alpha1.AddToScheme(scheme))
	ns := oam.SystemDefinitionNamespace
	def := func(name, role string, latest int64) *defv2alpha1.Definition {
		d := &defv2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: defv2alpha1.DefinitionSpec{Role: role, Name: name}}
		if latest > 0 {
			d.Status.LatestRevision = &common.Revision{Name: fmt.Sprintf("%s-v%d", name, latest), Revision: latest}
		}
		return d
	}
	template := func(n int64) *common.Schematic {
		return &common.Schematic{CUE: &common.CUE{Template: fmt.Sprintf("parameter: {}\nrevision: %d\n", n)}}
	}
	rev := func(d *defv2alpha1.Definition, n int64) *v1beta1.DefinitionRevision {
		r := &v1beta1.DefinitionRevision{
			ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: fmt.Sprintf("%s-v%d", d.Name, n), Labels: map[string]string{oam.LabelV2DefinitionName: d.Name}},
			Spec:       v1beta1.DefinitionRevisionSpec{Revision: n, DefinitionType: common.DefinitionV2Type, Definition: d.DeepCopy()},
		}
		meta := metav1.ObjectMeta{Namespace: ns, Name: d.Name}
		switch d.Spec.Role {
		case "#Policy":
			r.Spec.PolicyDefinition = v1beta1.PolicyDefinition{ObjectMeta: meta, Spec: v1beta1.PolicyDefinitionSpec{Schematic: template(n)}}
		case "#Source":
			r.Spec.SourceDefinition = v1beta1.SourceDefinition{ObjectMeta: meta, Spec: v1beta1.SourceDefinitionSpec{Schematic: template(n)}}
		}
		return r
	}
	audit, cfg, label, fresh := def("audit", "#Policy", 2), def("cfg", "#Source", 1), def("label", "#Trait", 1), def("fresh", "#Policy", 0)
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(audit, cfg, label, fresh,
		rev(audit, 1), rev(audit, 2), rev(cfg, 1), rev(label, 1)).Build()
	ctx := util.SetNamespaceInCtx(context.Background(), "team-a")

	for name, want := range map[string]string{"audit": "revision: 2", "audit@v1": "revision: 1", "audit@v2": "revision: 2"} {
		p := &v1beta1.PolicyDefinition{}
		require.NoError(t, util.GetCapabilityDefinition(ctx, cli, p, name, nil), name)
		require.Equal(t, "audit", p.Name, name)
		require.Contains(t, p.Spec.Schematic.CUE.Template, want, name)
	}
	s := &v1beta1.SourceDefinition{}
	require.NoError(t, util.GetCapabilityDefinition(ctx, cli, s, "cfg", nil))
	require.Contains(t, s.Spec.Schematic.CUE.Template, "revision: 1")

	err := util.GetCapabilityDefinition(ctx, cli, &v1beta1.PolicyDefinition{}, "cfg", nil)
	require.True(t, apierrors.IsNotFound(err), "a source is no policy: %v", err)
	err = util.GetCapabilityDefinition(ctx, cli, &v1beta1.PolicyDefinition{}, "label@v1", nil)
	require.True(t, apierrors.IsNotFound(err), "a trait is no policy: %v", err)
	err = util.GetCapabilityDefinition(ctx, cli, &v1beta1.PolicyDefinition{}, "fresh", nil)
	require.True(t, errors.Is(err, util.ErrDefinitionNotRecorded), "%v", err)
	err = util.GetCapabilityDefinition(ctx, cli, &v1beta1.PolicyDefinition{}, "nothing", nil)
	require.True(t, apierrors.IsNotFound(err), "%v", err)
}
