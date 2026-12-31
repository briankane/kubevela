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
package providers

import (
	"context"
	"fmt"

	"cuelang.org/go/cue"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"

	"github.com/oam-dev/kubevela/pkg/auth"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	addonprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/addon"
	crateprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/crate"
	velaregistry "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/registry"
	velaconfig "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	"github.com/oam-dev/kubevela/pkg/workflow/providers/helm"
)

// applicationCalls deliver an Application's components, or read the one whose workflow is running. Outside an
// Application's workflow there is none.
var applicationCalls = map[string]bool{
	"component-render": true, "component-apply": true, "load": true, "load-comps-in-order": true, "load-policies": true,
	"make-placement-decisions": true, "patch-application": true, "get-placements-from-topology-policies": true, "deploy": true,
	"load-terraform-components": true, "place-components": true, "component-placements": true,
}

// applicationPackages are the packages applicationCalls are in.
var applicationPackages = map[string]bool{LegacyProviderName: true, "oam": true, "multicluster": true, "terraform": true}

// controllerPackages read with the controller's own client, whoever the call is made for.
var controllerPackages = map[string]bool{
	helm.ProviderName: true, addonprovider.Package.GetName(): true, crateprovider.Package.GetName(): true,
	velaregistry.Package.GetName(): true, velaconfig.Package.GetName(): true,
}

// checkCall refuses a step that acts as someone other than the controller (auth.WithStepUser) the calls that cannot be
// made as them, or that need an Application's workflow.
func checkCall(ctx context.Context, provider cuexruntime.Provider, fn string, call cue.Value) error {
	if _, ok := auth.StepUserFrom(ctx); ok && provider != nil {
		switch name := provider.GetName(); {
		case applicationPackages[name] && applicationCalls[fn]:
			return fmt.Errorf("%s in package %s runs in an Application's workflow only", fn, name)
		case controllerPackages[name]:
			return fmt.Errorf("package %s does not run in an Operation: it reads as KubeVela, not as the account the Operation runs as", name)
		}
	}
	return velacuex.CheckCall(ctx, provider, fn, call)
}
