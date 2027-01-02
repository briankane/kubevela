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

package operation

import (
	"context"
	"fmt"
	"strings"

	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/people"
)

// Answer is what Validator would say to a request of an Operation, were it made now.
type Answer struct {
	Allowed bool
	// NeedsForce is set on a restart that is allowed only with force. Reason and Causes then say why it takes it.
	NeedsForce bool
	Reason     string
	Causes     []metav1.StatusCause
	Warnings   []string
}

// Answers are what v would say to each of requests, made of op by who. None of them is made. A restart is answered with and
// without force, whichever it has. What Kubernetes' RBAC and other admission say is not in them.
func (v *Validator) Answers(ctx context.Context, who authnv1.UserInfo, op *v2alpha1.Operation, requests []v2alpha1.OperationRequest) ([]Answer, error) {
	person, err := people.Behind(ctx, v.Live, who)
	if err != nil {
		return nil, err
	}
	once := *v
	once.Decider = &remembering{Decider: v.Decider, said: map[string]access.Decision{}}
	out := make([]Answer, len(requests))
	for i, request := range requests {
		now := metav1.Now()
		request.By, request.Person, request.Time = who.Username, person, &now
		request.Invoker, request.StepSession = restarts(&request, who, person), ""
		if out[i], err = once.answer(ctx, who, op, request); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (v *Validator) answer(ctx context.Context, who authnv1.UserInfo, op *v2alpha1.Operation, request v2alpha1.OperationRequest) (Answer, error) {
	if pending := op.Status.Request; waits(&request, pending) {
		return Answer{Reason: notDone(pending)}, nil
	}
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Update, SubResource: statusSubresource,
		Namespace: op.Namespace, Name: op.Name, UserInfo: who}}
	decide := func(force bool) (Answer, error) {
		asked, made := op.DeepCopy(), request
		made.Force = force
		asked.Status.Request = &made
		d, err := v.decide(ctx, req, asked)
		if err != nil {
			return Answer{}, err
		}
		return Answer{Allowed: len(d.refusals) == 0, Reason: reasonOf(d.refusals), Causes: d.causes, Warnings: d.warnings}, nil
	}
	if request.Action != v2alpha1.OperationActionRestart {
		return decide(request.Force)
	}
	plain, err := decide(false)
	if err != nil || plain.Allowed {
		return plain, err
	}
	forced, err := decide(true)
	if err != nil || !forced.Allowed {
		return forced, err
	}
	plain.Allowed, plain.NeedsForce = true, true
	return plain, nil
}

// reasonOf is refusals as a person reads them, without the fields they are of.
func reasonOf(refusals field.ErrorList) string {
	said := make([]string, 0, len(refusals))
	for _, r := range refusals {
		if r.Detail == "" {
			said = append(said, fmt.Sprint(r.BadValue))
			continue
		}
		said = append(said, r.Detail)
	}
	return strings.Join(said, "; ")
}

// remembering asks Decider each question once. It is for one call of Answers, whose requests need much the same.
type remembering struct {
	access.Decider
	said map[string]access.Decision
}

// Decide implements access.Decider.
func (r *remembering) Decide(ctx context.Context, req access.Request) (access.Decision, error) {
	key := fmt.Sprintf("%q", []interface{}{req.Subject.User, req.Subject.Groups, req.Verb, req.Group, req.Resource, req.Name, req.Namespace})
	if d, ok := r.said[key]; ok {
		return d, nil
	}
	d, err := r.Decider.Decide(ctx, req)
	if err == nil {
		r.said[key] = d
	}
	return d, err
}
