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

package tenancy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOwnAccountsAreWhereKubeVelaRuns(t *testing.T) {
	accounts := func(controllers ...string) []string { return ownAccounts(append(controllers, SystemControllers...)) }
	require.Equal(t, []string{"system:serviceaccount:vela-system:"}, accounts("admin"), "run outside the cluster")
	require.Equal(t, []string{"system:serviceaccount:vela-system:"}, accounts("system:serviceaccount:vela-system:core"))
	require.Equal(t, []string{"system:serviceaccount:vela-system:", "system:serviceaccount:kubevela:"}, accounts("system:serviceaccount:kubevela:core"),
		"installed outside the system definition namespace, and never kube-system for its controllers")
}
