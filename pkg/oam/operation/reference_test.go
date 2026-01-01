/*
Copyright 2021 The KubeVela Authors.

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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
)

// crateTemplate is an OperationTemplate a crate installed in ns.
func crateTemplate(ns, crate, line, name string, steps ...oamv1alpha1.WorkflowStep) *v2alpha1.OperationTemplate {
	t := templateIn(ns, naming.DefinitionName(crate, line, name), steps...)
	t.Labels = naming.IdentityLabels(crate, line, name)
	t.Annotations = map[string]string{naming.AnnoFullNameKey: naming.FullName(crate, line, name)}
	return t
}

func TestACratesTemplateIsFoundByItsReference(t *testing.T) {
	ctx := context.Background()
	c := hubOf(t, crateTemplate("vela-system", "pg", "v1", "backup"), templateIn("vela-system", "pg-v1-mine"), templateIn("vela-system", "plain"),
		// crate pg-v1-up's line v1 has a down, not crate pg's line v1 an up-v1-down.
		crateTemplate("vela-system", "pg-v1-up", "v1", "down"),
		crateTemplate("shop", "kit", "v1", "own"), crateTemplate("vela-system", "kit", "v1", "own"))

	for name, want := range map[string]string{
		"pg/v1/backup":       "vela-system/pg-v1-backup",
		"pg-v1-backup":       "vela-system/pg-v1-backup",
		"plain":              "vela-system/plain",
		"pg-v1-up/v1/down":   "vela-system/pg-v1-up-v1-down",
		"kit/v1/own":         "shop/kit-v1-own",
		"pg/v1/mine":         "",
		"pg/v1/up-v1-down":   "",
		"pg/v2/backup":       "",
		"pg/backup":          "",
		"pg/v1/backup/twice": "",
	} {
		got, err := FindTemplate(ctx, c, "shop", name)
		if want == "" {
			require.True(t, apierrors.IsNotFound(err), "%s: %v", name, err)
			continue
		}
		require.NoError(t, err, name)
		require.Equal(t, want, got.Namespace+"/"+got.Name)
	}

	// A template of that name that is no crate's does not stand before the crate's.
	c = hubOf(t, crateTemplate("vela-system", "pg", "v1", "backup"), templateIn("shop", "pg-v1-backup"))
	got, err := FindTemplate(ctx, c, "shop", "pg/v1/backup")
	require.NoError(t, err)
	require.Equal(t, "vela-system", got.Namespace)
}

func TestATemplateIsCalledByItsReference(t *testing.T) {
	require.Equal(t, "pg/v1/backup", TemplateReference(crateTemplate("vela-system", "pg", "v1", "backup")))
	require.Equal(t, "backup", TemplateReference(templateIn("vela-system", "backup")))
	claims := templateIn("vela-system", "backup")
	claims.Labels = naming.IdentityLabels("pg", "v1", "restore")
	require.Equal(t, "backup", TemplateReference(claims))
}

func TestACratesTemplateIsDispatchedByItsReference(t *testing.T) {
	ctx := context.Background()
	all := crateTemplate("vela-system", "pg", "v1", "backup-all", to("pg/v1/backup"))
	c := hubOf(t, all, crateTemplate("vela-system", "pg", "v1", "backup"))
	reached, err := Reach(ctx, c, all)
	require.NoError(t, err)
	require.Len(t, reached, 1)
	require.Equal(t, "pg-v1-backup", reached[0].Name)

	from := &v2alpha1.OperationTemplateSnapshot{Namespace: all.Namespace, Name: all.Name}
	taken := []v2alpha1.OperationTemplateSnapshot{{Namespace: "vela-system", Name: "pg-v1-backup"}}
	require.Equal(t, "pg-v1-backup", TakenChild(from, taken, "pg/v1/backup").Name)
	require.Equal(t, "pg-v1-backup", TakenChild(from, taken, "pg-v1-backup").Name)
	require.Nil(t, TakenChild(from, taken, "pg/v1/restore"))
}

func TestARunOfACratesTemplateHasAName(t *testing.T) {
	at := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	target := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "db"}
	require.Equal(t, "pg-v1-backup-db-20261227-abcd", RunName("pg/v1/backup", target, at, "abcd"))
}
