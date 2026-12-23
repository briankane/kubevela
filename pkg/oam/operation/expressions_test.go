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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWhichClusterADispatchStepNames(t *testing.T) {
	params := map[string]interface{}{"to": "eu", "n": 2.0}
	for cluster, is := range map[string]string{
		"":                                   "",
		"prod":                               "prod",
		"$(context.operationParams.to)":      "eu",
		"prod-$(context.operationParams.to)": "prod-eu",
		"$(context.operationParams.to == 'eu' ? 'a' : 'b')": "a",
		"$(context.cluster)": "",
		"$(context.operationParams.to)-$(context.appName)":                        "",
		"$(steps.a.outputs.b)":                                                    "",
		"$(source.a.b)":                                                           "",
		"$(context.operationParams.missing)":                                      "",
		"$(context.operationParams.n)":                                            "",
		"$(context.operationParams.to":                                            "",
		"$(context['operationParams']['to'])":                                     "eu",
		"$(has(context.operationParams.at) ? context.operationParams.at : 'far')": "far",
	} {
		require.Equal(t, is, Dispatch{DispatchProperties: DispatchProperties{Cluster: cluster}}.ClusterGiven(params), cluster)
	}
}
