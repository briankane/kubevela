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

package sdk_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/sdk"
)

// A float stays a float in the CUE it is written as, whole or not: 0.0 is
// not 0, which CUE reads as an int.
func TestAFloatIsWrittenAsOne(t *testing.T) {
	x := sdk.Local("x")
	require.Equal(t, "(x + 2.0)", sdk.Add(x, 2.0).Cue())
	require.Equal(t, "(x + 2.5)", sdk.Add(x, 2.5).Cue())
	require.Equal(t, "(x + 2)", sdk.Add(x, 2).Cue())
}
