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

package apptemplate

import (
	"context"
	"errors"
	"fmt"
	"time"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// ConditionPublished is how the hub answers for the version a template carries.
const ConditionPublished = "Published"

const (
	// settle is how long an answer may still be about the version before: a new version of the same content leaves the
	// template's generation as it was.
	settle = 2 * time.Second
	poll   = 500 * time.Millisecond
)

// ErrNoAnswer is a hub that has neither published a version nor said why not.
var ErrNoAnswer = errors.New("nothing on the hub has looked at it: is the EnableApplicationTemplates feature gate on?")

// OtherContent is a version that is published with other content.
type OtherContent struct{ Name, Version string }

func (o OtherContent) Error() string {
	return fmt.Sprintf("version %s of %s is published with other content: a change needs a new version", o.Version, o.Name)
}

// Refused is why the hub will not publish a version.
type Refused struct{ Message string }

func (r Refused) Error() string { return r.Message }

// Published is the hub's revision of the version t carries, or nil. It is an OtherContent where t holds something else.
func Published(ctx context.Context, cli client.Reader, t *v1alpha1.ApplicationTemplate) (*v1alpha1.ApplicationTemplateRevision, error) {
	version := t.Annotations[v1alpha1.AnnotationTemplateVersion]
	rev := &v1alpha1.ApplicationTemplateRevision{}
	err := cli.Get(ctx, client.ObjectKey{Namespace: t.Namespace, Name: tenancy.RevisionName(t.Name, version)}, rev)
	switch {
	case kerrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, err
	case rev.Spec.Hash != tenancy.SpecHash(t.Spec):
		return nil, OtherContent{Name: t.Name, Version: version}
	}
	return rev, nil
}

// Send writes t, asking the hub to publish the version it carries.
func Send(ctx context.Context, cli client.Client, t *v1alpha1.ApplicationTemplate) error {
	live := &v1alpha1.ApplicationTemplate{}
	err := cli.Get(ctx, client.ObjectKeyFromObject(t), live)
	if kerrors.IsNotFound(err) {
		return cli.Create(ctx, t.DeepCopy())
	}
	if err != nil {
		return err
	}
	if live.Annotations == nil {
		live.Annotations = map[string]string{}
	}
	live.Annotations[v1alpha1.AnnotationTemplateVersion] = t.Annotations[v1alpha1.AnnotationTemplateVersion]
	live.Spec = t.Spec
	return cli.Update(ctx, live)
}

// Answer waits for the hub to publish the version t carries. It is Refused where the hub says why not, and ErrNoAnswer where
// it says nothing in time.
func Answer(ctx context.Context, cli client.Reader, t *v1alpha1.ApplicationTemplate, timeout time.Duration) (*v1alpha1.ApplicationTemplateRevision, error) {
	sent := time.Now()
	var rev *v1alpha1.ApplicationTemplateRevision
	var refused error
	err := wait.PollUntilContextTimeout(ctx, poll, timeout, true, func(ctx context.Context) (bool, error) {
		var err error
		if rev, err = Published(ctx, cli, t); err != nil || rev != nil {
			return rev != nil, err
		}
		live := &v1alpha1.ApplicationTemplate{}
		if err := cli.Get(ctx, client.ObjectKeyFromObject(t), live); err != nil {
			return false, err
		}
		refused = nil
		c := meta.FindStatusCondition(live.Status.Conditions, ConditionPublished)
		if c != nil && c.ObservedGeneration == live.Generation && c.Status == metav1.ConditionFalse {
			refused = Refused{c.Message}
		}
		return refused != nil && time.Since(sent) > settle, nil
	})
	switch {
	case rev != nil:
		return rev, nil
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case errors.As(err, &OtherContent{}):
		return nil, err
	case err != nil && !wait.Interrupted(err) && time.Since(sent) < timeout-settle:
		return nil, err
	case refused != nil:
		return nil, refused
	}
	// The client gives up a little before the deadline, with an error of its own.
	return nil, ErrNoAnswer
}
