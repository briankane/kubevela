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

package v1beta1

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
)

func TestAnEmptyListOfComponentsIsWritten(t *testing.T) {
	for want, components := range map[string][]common.ApplicationComponent{"{}": nil, `{"components":[]}`: {}} {
		spec := ApplicationSpec{Components: components}
		b, err := json.Marshal(spec)
		require.NoError(t, err)
		require.JSONEq(t, want, string(b), "a CRD from before templates requires the list")
		u, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&spec)
		require.NoError(t, err)
		b, err = json.Marshal(u)
		require.NoError(t, err)
		require.JSONEq(t, want, string(b))
	}
}
