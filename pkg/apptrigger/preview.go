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
	"fmt"

	"github.com/kubevela/kube-trigger/pkg/engine"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// Preview says what action would do to app for ev, writing nothing: its type,
// the properties the event gives it, without running its template, and for
// update-revision the publishVersion it would set and whether that changes
// anything.
func Preview(ctx context.Context, app *v1beta1.Application, a v1beta1.ApplicationTriggerAction, ev engine.Event) (map[string]interface{}, error) {
	out := map[string]interface{}{"type": a.Type}
	props, err := renderProperties(ctx, a.Properties, ev)
	if err != nil {
		return nil, err
	}
	if len(props) > 0 {
		out["properties"] = props
	}
	if a.Type != ActionUpdateRevision {
		return out, nil
	}
	current, ok := app.Annotations[oam.AnnotationPublishVersion]
	if !ok {
		return nil, fmt.Errorf("the Application has no %s to update", oam.AnnotationPublishVersion)
	}
	version, _ := props["version"].(string)
	v, err := newVersion(version)
	if err != nil {
		return nil, err
	}
	next, err := (&UpdateRevision{version: v}).next(ctx, current, ev)
	if err != nil {
		return nil, err
	}
	out["publishVersion"] = next
	out["newRevision"] = next != current
	return out, nil
}

// Reads is what triggers.<name> reads once its TriggerDefinition gives output,
// as status.triggers[].observed records it.
func Reads(data map[string]interface{}) map[string]interface{} {
	return ObservedOf(common.ApplicationTriggerStatus{Observed: observed(data)})
}
