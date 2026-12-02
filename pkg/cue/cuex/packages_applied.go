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
	"sync"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/klog/v2"
)

var (
	reloadMu sync.Mutex
	// reloaders reload a compiler's external packages: the workload
	// compiler's, and each compiler registered with RegisterPackageReloader.
	reloaders = []func(context.Context) error{func(ctx context.Context) error {
		return WorkloadCompiler.Get().LoadExternalPackages(ctx)
	}}
)

// RegisterPackageReloader adds a compiler whose external packages
// PackagesApplied reloads.
func RegisterPackageReloader(reload func(context.Context) error) {
	reloadMu.Lock()
	defer reloadMu.Unlock()
	reloaders = append(reloaders, reload)
}

// PackagesApplied reloads the compilers' external packages when objs, just
// applied, hold a Package, so a definition can use a Package an Application
// installs, a crate's among them, without a watch on every Package.
func PackagesApplied(ctx context.Context, objs []*unstructured.Unstructured) {
	if !cuex.EnableExternalPackageForDefaultCompiler || cuex.EnableExternalPackageWatchForDefaultCompiler {
		return
	}
	applied := false
	for _, o := range objs {
		if o != nil && o.GroupVersionKind().Group == cuev1alpha1.GroupVersion.Group && o.GetKind() == "Package" {
			applied = true
		}
	}
	if !applied {
		return
	}
	reloadMu.Lock()
	defer reloadMu.Unlock()
	for _, reload := range reloaders {
		if err := reload(ctx); err != nil {
			klog.Errorf("reload external packages: %v", err)
		}
	}
}
