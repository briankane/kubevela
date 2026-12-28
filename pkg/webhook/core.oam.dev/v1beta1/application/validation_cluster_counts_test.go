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
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestClusterCountsAreCheckedOnSave(t *testing.T) {
	for name, c := range map[string]struct{ topology, override, want string }{
		"none":                           {topology: `{"clusters":["a"]}`},
		"by labels":                      {topology: `{"clusterLabelSelector":{"env":"prod"},"minClusters":2,"components":[{"name":"db","minClusters":1}]}`},
		"by environment":                 {topology: `{"environment":"prod","minClusters":2}`},
		"by targets":                     {topology: `{"targets":["eu"],"minClusters":2}`},
		"with clusters":                  {topology: `{"clusters":["a","b"],"minClusters":2}`, want: "not with clusters"},
		"on the hub":                     {topology: `{"minClusters":2}`, want: "to choose clusters by"},
		"negative":                       {topology: `{"environment":"prod","minClusters":-1}`, want: "less than 0"},
		"a component negative":           {topology: `{"environment":"prod","components":[{"name":"db","minClusters":-1}]}`, want: "component db can't be less than 0"},
		"twice":                          {topology: `{"environment":"prod","components":[{"name":"db"},{"name":"db"}]}`, want: "component db is there twice"},
		"unknown":                        {topology: `{"environment":"prod","components":[{"name":"bd"}]}`, want: `no component "bd"`},
		"its own labels":                 {topology: `{"environment":"prod","components":[{"name":"db","clusterLabelSelector":{"disk":"yes"}}]}`},
		"own labels, clusters":           {topology: `{"clusters":["a"],"components":[{"name":"db","clusterLabelSelector":{"disk":"yes"}}]}`, want: "not with clusters"},
		"with":                           {topology: `{"environment":"prod","components":[{"name":"db","with":"web"}]}`},
		"with itself":                    {topology: `{"environment":"prod","components":[{"name":"db","with":"db"}]}`, want: "can't be with itself"},
		"with nobody":                    {topology: `{"environment":"prod","components":[{"name":"db","with":"wbe"}]}`, want: `no component "wbe"`},
		"with, and a count":              {topology: `{"environment":"prod","components":[{"name":"db","with":"web","minClusters":1}]}`, want: "goes where web does, so it can't have minClusters, maxClusters, startElsewhereAfter or clusterLabelSelector"},
		"with, in a row":                 {topology: `{"environment":"prod","components":[{"name":"db","with":"web"},{"name":"web","with":"db"}]}`, want: "name that one"},
		"at most":                        {topology: `{"environment":"prod","maxClusters":2,"components":[{"name":"db","maxClusters":1}]}`},
		"at most none":                   {topology: `{"environment":"prod","maxClusters":0}`, want: "can't be less than 1"},
		"more than it may":               {topology: `{"environment":"prod","minClusters":2,"components":[{"name":"db","maxClusters":1}]}`, want: "component db needs 2 clusters and may be on 1"},
		"all more than they may":         {topology: `{"environment":"prod","minClusters":2,"maxClusters":1}`, want: "minClusters can't be more than maxClusters"},
		"a reader needs more":            {topology: `{"environment":"prod","components":[{"name":"web","maxClusters":1},{"name":"db","minClusters":2}]}`, want: "component db needs 2 clusters, and web, which it reads or depends on in its own cluster, may be on 1"},
		"starts elsewhere":               {topology: `{"environment":"prod","startElsewhereAfter":"10m","components":[{"name":"db","maxClusters":1,"startElsewhereAfter":"never"}]}`},
		"starts elsewhere, on every one": {topology: `{"environment":"prod","startElsewhereAfter":"10m"}`, want: "startElsewhereAfter goes with maxClusters"},
		"one that is on every one":       {topology: `{"environment":"prod","components":[{"name":"db","startElsewhereAfter":"10m"}]}`, want: "startElsewhereAfter of component db goes with maxClusters"},
		"starts elsewhere at once":       {topology: `{"environment":"prod","maxClusters":1,"startElsewhereAfter":"5s"}`, want: "has to be 1m or longer, such as 10m, or never"},
		"starts elsewhere some time":     {topology: `{"environment":"prod","maxClusters":1,"startElsewhereAfter":"soon"}`, want: "has to be 1m or longer"},
		"from an override":               {topology: `{"environment":"prod","components":[{"name":"extra"}]}`, override: `{"components":[{"name":"extra","type":"webservice"}]}`},
	} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{Spec: v1beta1.ApplicationSpec{
				Components: []common.ApplicationComponent{{Name: "db", DependsOn: []string{"web"}}, {Name: "web"}},
				Policies:   []v1beta1.AppPolicy{{Name: "prod", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(c.topology)}}},
			}}
			if c.override != "" {
				app.Spec.Policies = append(app.Spec.Policies, v1beta1.AppPolicy{Name: "more", Type: "override", Properties: &runtime.RawExtension{Raw: []byte(c.override)}})
			}
			errs := validateClusterCounts(app)
			if c.want == "" {
				require.Empty(t, errs)
				return
			}
			require.Len(t, errs, 1)
			require.Contains(t, errs[0].Error(), c.want)
		})
	}
}
