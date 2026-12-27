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

package apptrigger

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/kubevela/kube-trigger/pkg/expression"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// UpdateRevision sets the Application's app.oam.dev/publishVersion, so the
// controller makes a new revision and runs the workflow on it.
type UpdateRevision struct {
	// Reader reads the Application past the cache, so the version it bumps is
	// the one stored.
	Reader client.Reader
	Client client.Client
	// version renders the version from the event; nil bumps an integer.
	version *expression.Properties
}

var _ engine.Action = &UpdateRevision{}

// NewUpdateRevision plans version, which may read the event with $( ). Empty
// bumps an integer publishVersion by one.
func NewUpdateRevision(reader client.Reader, cli client.Client, version string) (*UpdateRevision, error) {
	v, err := newVersion(version)
	if err != nil {
		return nil, err
	}
	return &UpdateRevision{Reader: reader, Client: cli, version: v}, nil
}

func newVersion(version string) (*expression.Properties, error) {
	if version == "" {
		return nil, nil
	}
	raw, err := json.Marshal(map[string]string{"version": version})
	if err != nil {
		return nil, err
	}
	return expression.NewProperties(&runtime.RawExtension{Raw: raw})
}

// Run sets the next version. A version the same as the current one writes
// nothing, so an event that leaves the release alone makes no revision.
func (a *UpdateRevision) Run(ctx context.Context, ev engine.Event) error {
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		app := &v1beta1.Application{}
		if err := a.Reader.Get(ctx, types.NamespacedName{Namespace: ev.Owner.Namespace, Name: ev.Owner.Name}, app); err != nil {
			return err
		}
		if ev.Owner.UID != "" && app.UID != ev.Owner.UID {
			return fmt.Errorf("the Application was deleted and made again since the trigger was synced")
		}
		current, ok := app.Annotations[oam.AnnotationPublishVersion]
		if !ok {
			return fmt.Errorf("the Application has no %s to update", oam.AnnotationPublishVersion)
		}
		next, err := a.next(ctx, current, ev)
		if err != nil {
			return err
		}
		if next == current {
			return nil
		}
		patch := client.MergeFromWithOptions(app.DeepCopy(), client.MergeFromWithOptimisticLock{})
		app.Annotations[oam.AnnotationPublishVersion] = next
		return a.Client.Patch(ctx, app, patch)
	})
}

func (a *UpdateRevision) next(ctx context.Context, current string, ev engine.Event) (string, error) {
	if a.version == nil {
		n, err := strconv.ParseInt(current, 10, 64)
		if err != nil {
			return "", fmt.Errorf("%s %q is not an integer to add one to: give the trigger a version", oam.AnnotationPublishVersion, current)
		}
		return strconv.FormatInt(n+1, 10), nil
	}
	rendered, err := a.version.Eval(ctx, ev.Context)
	if err != nil {
		return "", fmt.Errorf("version: %w", err)
	}
	out := map[string]interface{}{}
	if err := json.Unmarshal(rendered.Raw, &out); err != nil {
		return "", fmt.Errorf("version: %w", err)
	}
	var v string
	switch x := out["version"].(type) {
	case string:
		v = x
	case float64:
		v = strconv.FormatFloat(x, 'f', -1, 64)
	case nil:
	default:
		v = fmt.Sprint(x)
	}
	if v = strings.TrimSpace(v); v == "" {
		return "", fmt.Errorf("version rendered empty for this event")
	}
	return v, nil
}
