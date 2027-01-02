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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/runtime/serializer"
)

// GroupName is the views' API group.
const GroupName = "vela.oam.dev"

// SchemeGroupVersion is vela.oam.dev/v1alpha1.
var SchemeGroupVersion = schema.GroupVersion{Group: GroupName, Version: "v1alpha1"}

var (
	// Scheme holds the views, registered as both the internal and the served version: they are one shape, so
	// nothing converts.
	Scheme = runtime.NewScheme()
	// Codecs serves them.
	Codecs = serializer.NewCodecFactory(Scheme)
)

func init() {
	for _, gv := range []schema.GroupVersion{SchemeGroupVersion, {Group: GroupName, Version: runtime.APIVersionInternal}} {
		Scheme.AddKnownTypes(gv, &Definition{}, &DefinitionList{}, &Package{}, &PackageList{}, &Destination{}, &DestinationList{}, &Revision{}, &RevisionList{}, &Render{}, &RoleOptions{}, &Membership{}, &GrantOptions{},
			&Config{}, &ConfigTemplate{}, &ConfigTemplateList{}, &ApplicationResourceTracker{}, &ApplicationResourceTrackerList{},
			&OperationTemplate{}, &OperationTemplateList{}, &OperationReview{},
			&Template{}, &TemplateList{})
	}
	metav1.AddToGroupVersion(Scheme, SchemeGroupVersion)
	metav1.AddToGroupVersion(Scheme, schema.GroupVersion{Version: "v1"})
	unversioned := schema.GroupVersion{Group: "", Version: "v1"}
	Scheme.AddUnversionedTypes(unversioned, &metav1.Status{}, &metav1.APIVersions{}, &metav1.APIGroupList{},
		&metav1.APIGroup{}, &metav1.APIResourceList{})
}
