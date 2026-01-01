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

package definition

import (
	"context"
	"strings"

	"github.com/pkg/errors"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// errNoResources is that no object has the labels of one that was rendered without a name.
var errNoResources = errors.New("no resources found")

// Gone names the rendered objects that were not in the cluster when a template context was read.
type Gone []string

// String says what is gone, or nothing.
func (g *Gone) String() string {
	if len(*g) == 0 {
		return ""
	}
	return strings.Join(*g, " is gone, ") + " is gone"
}

type goneKey struct{}

// ContextWithGone has GetTemplateContext leave out an object that is not in the cluster, and name it in gone, where it
// would fail.
func ContextWithGone(ctx context.Context, gone *Gone) context.Context {
	return context.WithValue(ctx, goneKey{}, gone)
}

// leaveOut is whether reading obj failed because it is not there and ctx has it left out for that.
func leaveOut(ctx context.Context, obj *unstructured.Unstructured, err error) bool {
	gone, ok := ctx.Value(goneKey{}).(*Gone)
	if !ok || !kerrors.IsNotFound(err) && !errors.Is(err, errNoResources) {
		return false
	}
	*gone = append(*gone, strings.TrimSpace(obj.GetKind()+" "+obj.GetName()))
	return true
}
