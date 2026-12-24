/*
Copyright 2026. The KubeVela Authors.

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
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestOfferedAreTheTemplatesARunWouldFind(t *testing.T) {
	tmpl := func(ns, name string, change ...func(*v2alpha1.OperationTemplate)) client.Object {
		o := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
		for _, c := range change {
			c(o)
		}
		return o
	}
	migration := func(o *v2alpha1.OperationTemplate) {
		o.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "a", To: "b"}}
	}
	removal := func(o *v2alpha1.OperationTemplate) { o.Spec.Attach = removes(v2alpha1.OperationAttachScopeTenant) }
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		tmpl("vela-system", "backup"), tmpl("vela-system", "restart"), tmpl("vela-system", "to-v2", migration), tmpl("vela-system", "drain"), tmpl("vela-system", "goodbye", removal),
		tmpl("payments", "restart"), tmpl("payments", "audit"), tmpl("other", "theirs"),
	).Build()

	for name, tc := range map[string]struct {
		ns     string
		refuse string
		want   []string
	}{
		"its own hide those of vela-system":             {ns: "payments", want: []string{"payments/audit", "vela-system/backup", "vela-system/drain", "payments/restart"}},
		"one refused still hides the one it is run for": {ns: "payments", refuse: "payments/restart", want: []string{"payments/audit", "vela-system/backup", "vela-system/drain"}},
		"one refused is left out":                       {ns: "payments", refuse: "vela-system/drain", want: []string{"payments/audit", "vela-system/backup", "payments/restart"}},
		"vela-system's own come once":                   {ns: "vela-system", want: []string{"vela-system/backup", "vela-system/drain", "vela-system/restart"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Offered(context.Background(), c, tc.ns, func(o *v2alpha1.OperationTemplate) (bool, error) {
				return o.Namespace+"/"+o.Name != tc.refuse, nil
			})
			require.NoError(t, err)
			var names []string
			for _, o := range got {
				names = append(names, o.Namespace+"/"+o.Name)
			}
			require.Equal(t, tc.want, names)
		})
	}
}

func TestParametersAreDescribed(t *testing.T) {
	got, err := DescribeParameters(&v2alpha1.OperationTemplateParameters{CUE: `
parameter: {
	// +usage=How long to keep it
	retentionDays: *30 | int
	bucket: string
	notify?: string
	level: "low" | "high"
	tags: [...string]
	limits: {cpu: string}
}`})
	require.NoError(t, err)
	require.Equal(t, []Parameter{
		{Name: "retentionDays", Type: "int", Description: "How long to keep it"},
		{Name: "bucket", Type: "string", Required: true},
		{Name: "notify", Type: "string"},
		{Name: "level", Type: "string", Required: true},
		{Name: "tags", Type: "list"},
		{Name: "limits", Type: "struct", Required: true},
	}, got)

	none, err := DescribeParameters(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = DescribeParameters(&v2alpha1.OperationTemplateParameters{CUE: "parameter: {"})
	require.ErrorContains(t, err, "does not compile")
}

func TestARunIsNamedForWhatWhereAndWhen(t *testing.T) {
	at := time.Date(2026, 8, 6, 23, 30, 0, 0, time.FixedZone("behind", -3600))
	db := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "payments-db"}
	require.Equal(t, "s3-backup-payments-db-20260807-8f2a", RunName("s3-backup", db, at, "8f2a"))
	require.Equal(t, "drain-op-20260807-8f2a", RunName("drain", nil, at, "8f2a"))
	long := RunName(strings.Repeat("a", 48), db, at, "8f2a")
	require.Equal(t, strings.Repeat("a", 48)+"-20260807-8f2a", long, "cut without leaving a dash behind")
	require.Len(t, RunName(strings.Repeat("a", 80), db, at, "8f2a"), 63)
}
