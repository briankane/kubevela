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
package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// FunctionAccess is a definition's admission followed by a check that the project or Tenant it is saved in may use every
// package function its template names (KEP-2.37, Authors and what their definitions do). Its calls are checked again at
// render.
type FunctionAccess struct {
	admission.Handler
	Kind   v1alpha1.LocalDefinitionKind
	Client client.Client
	// Decider answers from Client's RBAC when nil.
	Decider access.Decider
}

// Handle implements admission.Handler.
func (h *FunctionAccess) Handle(ctx context.Context, req admission.Request) admission.Response {
	resp := h.Handler.Handle(ctx, req)
	if !resp.Allowed || access.AccessMode == access.ModeOff || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) ||
		req.Namespace == "" || req.Namespace == oam.SystemDefinitionNamespace ||
		req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return resp
	}
	now, typ, err := cueTemplate(req.Object.Raw)
	if err != nil {
		return admission.Denied(fmt.Sprintf("reading its template: %v (requestUID=%s)", err, req.UID))
	}
	if req.Operation == admissionv1.Update {
		if old, was, err := cueTemplate(req.OldObject.Raw); err == nil && old == now && was == typ {
			return resp
		}
	}
	lib, err := FunctionLibrary(ctx, h.Client)
	if err != nil {
		return admission.Denied(fmt.Sprintf("reading the packages: %v (requestUID=%s)", err, req.UID))
	}
	decider := h.Decider
	if decider == nil {
		decider = access.Logged(access.Local{Reader: h.Client})
	}
	lacks, err := (&calls.Check{Reader: h.Client, Decider: decider}).Lacks(ctx, req.Namespace, lib.Uses(calls.KindOf(h.Kind, typ), now))
	switch {
	case err != nil:
		return admission.Denied(fmt.Sprintf("%v (requestUID=%s)", err, req.UID))
	case lacks == "":
		return resp
	case access.AccessMode == access.ModeAudit:
		return resp.WithWarnings("--access-mode=enforce would refuse this: " + lacks)
	}
	return admission.Denied(lacks)
}

// FunctionLibrary has the built-in packages and the hub's Packages.
func FunctionLibrary(ctx context.Context, c client.Reader) (*calls.Library, error) {
	var list cuev1alpha1.PackageList
	if err := c.List(ctx, &list); err != nil && !meta.IsNoMatchError(err) && !runtime.IsNotRegisteredError(err) {
		return nil, err
	}
	return calls.NewLibrary(list.Items), nil
}

// cueTemplate is the CUE template of a definition of any kind, or "", and a component's spec.type.
func cueTemplate(raw []byte) (template, typ string, err error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return "", "", nil
	}
	var d struct {
		Spec struct {
			Type      string `json:"type"`
			Schematic *struct {
				CUE *struct {
					Template string `json:"template"`
				} `json:"cue"`
			} `json:"schematic"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return "", "", err
	}
	if d.Spec.Schematic == nil || d.Spec.Schematic.CUE == nil {
		return "", d.Spec.Type, nil
	}
	return d.Spec.Schematic.CUE.Template, d.Spec.Type, nil
}
