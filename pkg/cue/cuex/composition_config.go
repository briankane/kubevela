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

package cuex

import (
	"context"
	"fmt"

	"github.com/kubevela/pkg/cue/cuex/providers"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/pkg/util/runtime"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
)

// compositionConfigTemplate is the vela/config a composition imports: the
// workflow's #ReadConfig, so a generated component compiles the same in both.
const compositionConfigTemplate = `package config

// #ReadConfig reads a Config's properties, such as an API credential. A
// composition reads only Configs in its Application's namespace.
#ReadConfig: {
	#do:       "read"
	#provider: "config"

	$params: {
		name:      string
		namespace: string
	}
	$returns: {
		config: {...}
	}
}
`

type compositionConfigVars struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

type compositionConfigResult struct {
	Config map[string]any `json:"config"`
}

// readCompositionConfig reads through the controller's Config reader, which
// refuses a sensitive Config, and only in the namespace the Application is
// in when the caller recorded one.
func readCompositionConfig(ctx context.Context, in *providers.Params[compositionConfigVars]) (*providers.Returns[compositionConfigResult], error) {
	if ns, ok := velaconfig.ConsumerNamespaceFrom(ctx); ok && in.Params.Namespace != ns {
		return nil, fmt.Errorf("a composition reads Configs only in its Application's namespace %q, not %q", ns, in.Params.Namespace)
	}
	res, err := velaconfig.Read(ctx, &velaconfig.ReadParams{Params: velaconfig.ReadVars{Name: in.Params.Name, Namespace: in.Params.Namespace}})
	if err != nil {
		return nil, err
	}
	props := res.Returns.Properties
	if props == nil {
		props = map[string]any{}
	}
	return &providers.Returns[compositionConfigResult]{Returns: compositionConfigResult{Config: props}}, nil
}

var compositionConfigPackage = runtime.Must(cuexruntime.NewInternalPackage("config", compositionConfigTemplate, map[string]cuexruntime.ProviderFn{
	"read": cuexruntime.GenericProviderFn[providers.Params[compositionConfigVars], providers.Returns[compositionConfigResult]](readCompositionConfig),
}))
