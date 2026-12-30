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

package providers

import (
	"context"

	"cuelang.org/go/cue"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/workflow/pkg/cue/model"
	"github.com/kubevela/workflow/pkg/cue/process"
	wfprovidertypes "github.com/kubevela/workflow/pkg/providers/types"

	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
)

// httpDo is the HTTP request in the http package and in the legacy op package.
const httpDo = "do"

// withAppSecrets returns fns with the HTTP request reading the Secrets it sends in the Application's
// namespace. It reads them on the hub, where context.namespace can be one that only a cluster has.
func withAppSecrets(fns map[string]cuexruntime.ProviderFn) map[string]cuexruntime.ProviderFn {
	do, ok := fns[httpDo]
	if !ok {
		return fns
	}
	out := make(map[string]cuexruntime.ProviderFn, len(fns))
	for name, fn := range fns {
		out[name] = fn
	}
	out[httpDo] = inAppNamespace{do}
	return out
}

// inAppNamespace runs a provider with context.appNamespace, where there is one, as its context.namespace.
type inAppNamespace struct{ cuexruntime.ProviderFn }

// Call implements cuexruntime.ProviderFn.
func (f inAppNamespace) Call(ctx context.Context, value cue.Value) (cue.Value, error) {
	if pCtx := wfprovidertypes.RuntimeParamsFrom(ctx).ProcessContext; pCtx != nil {
		if ns, _ := pCtx.GetData(velaprocess.ContextAppNamespace).(string); ns != "" {
			ctx = context.WithValue(ctx, wfprovidertypes.ProcessContextKey, process.Context(namespaced{pCtx, ns}))
		}
	}
	return f.ProviderFn.Call(ctx, value)
}

// namespaced is a process context whose namespace is another.
type namespaced struct {
	process.Context
	namespace string
}

// GetData implements process.Context.
func (n namespaced) GetData(key string) interface{} {
	if key == model.ContextNamespace {
		return n.namespace
	}
	return n.Context.GetData(key)
}
