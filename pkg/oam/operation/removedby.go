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
// Package deletedby keeps who deleted something on it, since Kubernetes does not: whoever it is may not approve the Operation
package operation

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/deletedby"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
)

// maxTakenOut is how many of the components taken out of an Application it says by whom, the latest first.
const maxTakenOut = 100

// RemovedBy is who removed what op, a removal, is for, or nil where nobody is on record.
func RemovedBy(op *v2alpha1.Operation) *v2alpha1.OperationActor {
	if op.Status.RemovedBy != nil {
		return op.Status.RemovedBy
	}
	if op.Spec.Removal != nil {
		return op.Spec.Removal.RemovedBy
	}
	return nil
}

// DeletedBy is who deleted obj, or nil where nobody is on record.
func DeletedBy(obj metav1.Object) *v2alpha1.OperationActor {
	r := deletedby.Of(obj)
	if r == nil {
		return nil
	}
	return &v2alpha1.OperationActor{User: r.User, Person: r.Person, Time: r.At.DeepCopy()}
}

// noteRemover has op say that by removed what it is for, where nobody could be named for that until now.
func noteRemover(ctx context.Context, cli client.Client, op *v2alpha1.Operation, by *v2alpha1.OperationActor) error {
	if by == nil || people.Recorded(by.User, by.Person) == "" {
		return nil
	}
	if is := RemovedBy(op); is != nil && (is.User == "" || people.Recorded(is.User, is.Person) != "") {
		return nil
	}
	was := op.DeepCopy()
	op.Status.RemovedBy = by
	return client.IgnoreNotFound(cli.Status().Patch(ctx, op, client.MergeFrom(was)))
}

// noteRemoverOf is noteRemover for op, of a component of app, which has only its own delete to ask for again.
func noteRemoverOf(ctx context.Context, cli client.Client, app *v1beta1.Application, op *v2alpha1.Operation) error {
	if app.DeletionTimestamp == nil {
		return nil
	}
	return noteRemover(ctx, cli, op, DeletedBy(app))
}

// TakenOutBy is who had left go: whoever deleted app, took the component out, changed its type, or else changed where app's
// components are placed. It is nil where app is deleted and nobody is on record for that, and empty where nobody is for the rest.
func TakenOutBy(app *v1beta1.Application, left Left) *v2alpha1.OperationActor {
	if app.DeletionTimestamp != nil {
		return DeletedBy(app)
	}
	at := slices.IndexFunc(app.Spec.Components, func(c common.ApplicationComponent) bool { return c.Name == left.Component })
	if at < 0 {
		who := takenOut(app)[left.Component]
		return &who
	}
	if is, _, _ := strings.Cut(app.Spec.Components[at].Type, "@"); !SameType(is, left.Is.Type) {
		return &v2alpha1.OperationActor{User: TypeChangedBy(app, left.Component)}
	}
	return &v2alpha1.OperationActor{User: app.Annotations[oam.AnnotationPlacementChangedBy]}
}

func takenOut(app *v1beta1.Application) map[string]v2alpha1.OperationActor {
	by := map[string]v2alpha1.OperationActor{}
	if err := json.Unmarshal([]byte(app.Annotations[oam.AnnotationComponentRemovedBy]), &by); err != nil {
		return map[string]v2alpha1.OperationActor{}
	}
	return by
}

// RecordTakenOut has app, which who updates from was, say who took out each component it no longer has: who, for those that were
// there, and whoever was already on record for the others. Whatever app says of it itself counts for nothing. It reports whether
// it changed app.
func RecordTakenOut(was, app *v1beta1.Application, who string, now time.Time) bool {
	by := takenOut(was)
	for _, c := range was.Spec.Components {
		by[c.Name] = v2alpha1.OperationActor{User: who, Time: &metav1.Time{Time: now.UTC().Truncate(time.Second)}}
	}
	for _, c := range app.Spec.Components {
		delete(by, c.Name)
	}
	if over := len(by) - maxTakenOut; over > 0 {
		names := make([]string, 0, len(by))
		for name := range by {
			names = append(names, name)
		}
		slices.SortFunc(names, func(a, b string) int {
			x, y := by[a].Time, by[b].Time
			switch {
			case x.Before(y):
				return -1
			case y.Before(x):
				return 1
			}
			return strings.Compare(a, b)
		})
		for _, name := range names[:over] {
			delete(by, name)
		}
	}
	value := ""
	if len(by) > 0 {
		record, err := json.Marshal(by)
		if err != nil {
			return false
		}
		value = string(record)
	}
	return annotate(app, oam.AnnotationComponentRemovedBy, value)
}

// RecordPlacement has app, which who updates from was, say who last changed its policies or its workflow, as RecordTakenOut does.
func RecordPlacement(was, app *v1beta1.Application, who string) bool {
	// The steps of was have the names they were given when it was stored.
	is := app.DeepCopy()
	oamutil.NameWorkflowSteps(is)
	if samePlacement(was, is) {
		who = was.Annotations[oam.AnnotationPlacementChangedBy]
	}
	return annotate(app, oam.AnnotationPlacementChangedBy, who)
}

func samePlacement(a, b *v1beta1.Application) bool {
	read := func(app *v1beta1.Application) (out any, err error) {
		raw, err := json.Marshal(map[string]any{"policies": append([]v1beta1.AppPolicy{}, app.Spec.Policies...), "workflow": app.Spec.Workflow})
		if err == nil {
			err = json.Unmarshal(raw, &out)
		}
		return out, err
	}
	x, errX := read(a)
	y, errY := read(b)
	return errX == nil && errY == nil && equality.Semantic.DeepEqual(x, y)
}

// VersionChangedBy is who last moved obj to another version, or nil where nobody is on record.
func VersionChangedBy(obj metav1.Object) *v2alpha1.OperationActor {
	by := &v2alpha1.OperationActor{}
	if err := json.Unmarshal([]byte(obj.GetAnnotations()[oam.AnnotationVersionChangedBy]), by); err != nil || by.User == "" {
		return nil
	}
	return by
}

// RecordVersion has is, which by updates from was, say who last moved it to another version: by, where changed says that this does,
// and whoever was on record already where it does not. by is nil for KubeVela. It reports whether it changed is.
func RecordVersion(was, is metav1.Object, changed bool, by *v2alpha1.OperationActor) bool {
	value := was.GetAnnotations()[oam.AnnotationVersionChangedBy]
	if changed {
		value = ""
		if by != nil {
			record, err := json.Marshal(by)
			if err != nil {
				return false
			}
			value = string(record)
		}
	}
	return annotate(is, oam.AnnotationVersionChangedBy, value)
}

// annotate has obj say value under key, or nothing where that is "", and reports whether it changed obj.
func annotate(obj metav1.Object, key, value string) bool {
	on := obj.GetAnnotations()
	is, has := on[key]
	if value == "" {
		delete(on, key)
		obj.SetAnnotations(on)
		return has
	}
	if has && is == value {
		return false
	}
	if on == nil {
		on = map[string]string{}
	}
	on[key] = value
	obj.SetAnnotations(on)
	return true
}
