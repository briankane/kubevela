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

package velaux

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func TestOwnerName(t *testing.T) {
	app := func(labels, annotations map[string]string) *v1beta1.Application {
		return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop-prod", Labels: labels, Annotations: annotations}}
	}
	named := map[string]string{oam.AnnotationAppName: "shop"}
	cases := map[string]struct {
		app   *v1beta1.Application
		name  string
		owned bool
	}{
		"labelled from VelaUX":                 {app(map[string]string{types.LabelSourceOfTruth: types.FromUX}, named), "shop", true},
		"from VelaUX, no app-name annotation":  {app(map[string]string{types.LabelSourceOfTruth: types.FromUX}, nil), "shop-prod", true},
		"deployed by VelaUX before the label":  {app(nil, named), "shop", true},
		"made with the CLI":                    {app(nil, nil), "", false},
		"labelled from a CR, synced to VelaUX": {app(map[string]string{types.LabelSourceOfTruth: types.FromCR}, named), "", false},
		"an addon's":                           {app(map[string]string{types.LabelSourceOfTruth: types.FromInner}, named), "", false},
		"nil":                                  {nil, "", false},
	}
	for n, c := range cases {
		t.Run(n, func(t *testing.T) {
			name, owned := OwnerName(c.app)
			require.Equal(t, c.owned, owned)
			if owned {
				require.Equal(t, c.name, name)
			}
		})
	}
}

func TestPage(t *testing.T) {
	require.Equal(t, "/applications/shop/config", Page("", "shop", "config"))
	require.Equal(t, "https://ux.example.com/applications/a%2Fb/revisions", Page("https://ux.example.com/", "a/b", "revisions"))
}
