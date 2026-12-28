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

// Package access has a step of an Operation ask what whoever runs it may do.
package access

import (
	"context"
	_ "embed"
	"errors"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	wferrors "github.com/kubevela/workflow/pkg/errors"

	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// ProviderName is the name the package is imported by, after "vela/".
const ProviderName = "access"

// Vars are the parameters of each function.
type Vars struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
	Optional  bool   `json:"optional"`
}

// Params are the parameters of each function, as a provider takes them.
type Params = oamprovidertypes.Params[Vars]

// Answer is what each function returns.
type Answer struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

// Returns are the returns of each function.
type Returns = oamprovidertypes.Returns[Answer]

// asks is the function that asks about a kind of thing.
func asks(kind string) cuexruntime.ProviderFn {
	return oamprovidertypes.GenericProviderFn[Vars, Returns](func(_ context.Context, params *Params) (*Returns, error) {
		if params.Access == nil {
			return nil, refuse(params, "vela/access works in a step of an Operation only")
		}
		refusal, err := params.Access(oamprovidertypes.AccessTo{Kind: kind, Namespace: params.Params.Namespace, Name: params.Params.Name})
		if err != nil {
			return nil, err
		}
		if refusal != "" && !params.Params.Optional {
			return nil, refuse(params, refusal)
		}
		return &Returns{Returns: Answer{Allowed: refusal == "", Reason: refusal}}, nil
	})
}

// refuse fails the step for good, for why. The error it returns keeps the calls after this one from being made.
func refuse(params *Params, why string) error {
	if params.Action == nil {
		return errors.New(why)
	}
	params.Action.Fail(why)
	return wferrors.GenericActionError(wferrors.ActionTerminate)
}

//go:embed access.cue
var template string

// GetTemplate returns the CUE of the package.
func GetTemplate() string { return template }

// GetProviders returns its functions.
func GetProviders() map[string]cuexruntime.ProviderFn {
	return map[string]cuexruntime.ProviderFn{
		"cluster":            asks(oamprovidertypes.AccessToCluster),
		"application":        asks(oamprovidertypes.AccessToApplication),
		"operation-template": asks(oamprovidertypes.AccessToOperationTemplate),
	}
}
