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
	"fmt"
	"testing"

	"github.com/pkg/errors"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"

	velaerrors "github.com/oam-dev/kubevela/pkg/utils/errors"
)

func TestFindForbidden(t *testing.T) {
	refused := apierrors.NewForbidden(schema.GroupResource{Resource: "configmaps"}, "x", fmt.Errorf("not granted"))
	// As a spoke's refusal reaches the handler: wrapped by apply, listed by the dry run, wrapped by the keeper.
	err := fmt.Errorf("pre-dispatch dryrun failed: %w", velaerrors.ErrorList{errors.Wrap(refused, "cannot get object")})
	if got := findForbidden(err); got == nil || !apierrors.IsForbidden(got) {
		t.Fatalf("the refusal inside the list is found, got %v", got)
	}
	other := fmt.Errorf("pre-dispatch dryrun failed: %w", velaerrors.ErrorList{apierrors.NewConflict(schema.GroupResource{}, "x", fmt.Errorf("c"))})
	if got := findForbidden(other); got != nil {
		t.Fatalf("a conflict is not a refusal, got %v", got)
	}
}
