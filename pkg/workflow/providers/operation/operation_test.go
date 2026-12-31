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
	"testing"

	"github.com/stretchr/testify/require"

	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

func TestRemoveTargetIsForAnOperation(t *testing.T) {
	_, err := Remove(context.Background(), &oamprovidertypes.Params[struct{}]{})
	require.EqualError(t, err, "vela/operation.#RemoveTarget works in a step of an Operation only")
}

func TestUpgradeTargetIsForAnOperation(t *testing.T) {
	_, err := Upgrade(context.Background(), &oamprovidertypes.Params[struct{}]{})
	require.EqualError(t, err, "vela/operation.#UpgradeTarget works in a step of an Operation only")
}
