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
// that removes it (KEP-2.15).
package deletedby

import (
	"encoding/json"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// around is how far what a delete writes may be from when the API server says it was: the webhook is asked first, and neither
// has the other's clock.
const around = time.Minute

// Record is who asked for an object to be deleted.
type Record struct {
	// User is the username the delete was made under.
	User string `json:"user,omitempty"`
	// Person is who opened the session, where User is a role they assumed.
	Person string `json:"person,omitempty"`
	// UID is the object's. What is copied onto another counts for nothing there.
	UID types.UID `json:"uid"`
	// At is when they did.
	At metav1.Time `json:"at"`
	// PassedOn is set where KubeVela deletes the object because of what User did, so that the delete itself is not theirs.
	PassedOn bool `json:"passedOn,omitempty"`
}

// Username is who is behind r, or "" where nobody can be named.
func (r *Record) Username() string { return people.Recorded(r.User, r.Person) }

func read(obj metav1.Object) *Record {
	r := &Record{}
	if err := json.Unmarshal([]byte(obj.GetAnnotations()[oam.AnnotationDeletedBy]), r); err != nil || r.UID != obj.GetUID() {
		return nil
	}
	return r
}

// Of is who deleted obj, or nil where obj is not being deleted or nobody is on record.
func Of(obj metav1.Object) *Record {
	gone, r := obj.GetDeletionTimestamp(), read(obj)
	// One from before then is of a delete that did not go through.
	if gone == nil || r == nil || r.User == "" || r.At.Add(around).Before(gone.Time) {
		return nil
	}
	return r
}

// Keeps reports whether what obj says stays, now that who deletes it: somebody who can be named deleted it already, KubeVela has
// just said whose doing this delete is, or obj names who as it is. The API server asks again once a name is written.
func Keeps(obj metav1.Object, who Record) bool {
	if r := Of(obj); r != nil && r.Username() != "" {
		return true
	}
	r := read(obj)
	if r == nil || who.At.Sub(r.At.Time).Abs() >= around {
		return false
	}
	return r.PassedOn && obj.GetDeletionTimestamp() == nil || r.User == who.User && r.Person == who.Person
}

// Patch has obj, which it does not change, say r.
func Patch(obj metav1.Object, r Record) (client.Patch, error) {
	value, err := annotation(obj, r)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{"metadata": map[string]any{"uid": obj.GetUID(), "annotations": map[string]string{oam.AnnotationDeletedBy: value}}})
	return client.RawPatch(types.MergePatchType, body), err
}

// PassOn has obj, which KubeVela is about to write and then to delete, say that r is whose doing that is. Where r is nil it says
// that nobody is on record, rather than that KubeVela deleted it.
func PassOn(obj metav1.Object, r *Record) error {
	if r == nil {
		r = &Record{}
	}
	value, err := annotation(obj, Record{User: r.User, Person: r.Person, At: metav1.Now(), PassedOn: true})
	if err != nil {
		return err
	}
	on := obj.GetAnnotations()
	if on == nil {
		on = map[string]string{}
	}
	on[oam.AnnotationDeletedBy] = value
	obj.SetAnnotations(on)
	return nil
}

func annotation(obj metav1.Object, r Record) (string, error) {
	r.UID = obj.GetUID()
	value, err := json.Marshal(r)
	return string(value), err
}

// Records reports whether the objects of kind, which is of core.oam.dev, say who deleted them.
func Records(kind string) bool {
	switch kind {
	case "Application", "Tenant", "Project", "SpokeCluster":
		return true
	}
	return false
}
