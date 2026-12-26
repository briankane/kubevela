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

package component

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTaggedPackages(t *testing.T) {
	tags := map[string]string{}
	for _, tag := range []string{"app-template-redis-1.0.0", "app-template-redis-1.1.0-rc-2.0.0", "app-template-web-2-1.0.0", "app-template-bad-latest", "redis-3.0.0", "v1.0.0"} {
		tags[tag] = ""
	}
	require.Len(t, TaggedPackages("app-template-", tags), 2)
	require.ElementsMatch(t, []string{"1.0.0", "1.1.0-rc-2.0.0"}, TaggedPackages("app-template-", tags)["app-template-redis"])
	require.Equal(t, []string{"1.0.0"}, TaggedPackages("app-template-", tags)["app-template-web-2"])
}
