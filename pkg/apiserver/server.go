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

// Package apiserver is vela-core's aggregated API server (KEP-2.38): vela.oam.dev, what a project may use and a
// render as the project. The hub API server authenticates and authorises each request; this server reads as
// itself and answers for the request's namespace.
package apiserver

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/pflag"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	openapinamer "k8s.io/apiserver/pkg/endpoints/openapi"
	"k8s.io/apiserver/pkg/registry/rest"
	genericapiserver "k8s.io/apiserver/pkg/server"
	genericoptions "k8s.io/apiserver/pkg/server/options"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/component-base/compatibility"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	upstreamcuex "github.com/kubevela/pkg/cue/cuex"

	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/openapi"
	"github.com/oam-dev/kubevela/pkg/apiserver/registry"
	viewspkg "github.com/oam-dev/kubevela/pkg/apiserver/views"
	velacache "github.com/oam-dev/kubevela/pkg/cache"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
)

// Options are the server's flags.
type Options struct {
	SecureServing  *genericoptions.SecureServingOptionsWithLoopback
	Authentication *genericoptions.DelegatingAuthenticationOptions
	Authorization  *genericoptions.DelegatingAuthorizationOptions
}

// NewOptions serves on 9443, delegating authentication and authorisation to the hub API server.
func NewOptions() *Options {
	o := &Options{
		SecureServing:  genericoptions.NewSecureServingOptions().WithLoopback(),
		Authentication: genericoptions.NewDelegatingAuthenticationOptions(),
		Authorization:  genericoptions.NewDelegatingAuthorizationOptions(),
	}
	o.SecureServing.BindPort = 9443
	// The self-signed certificate made when none is mounted goes where a read-only image can write.
	o.SecureServing.ServerCert.CertDirectory = filepath.Join(os.TempDir(), "vela-core-apiserver")
	// The hub's probes and discovery need no person.
	o.Authorization.AlwaysAllowPaths = append(o.Authorization.AlwaysAllowPaths, "/healthz", "/readyz", "/livez", "/openapi/*")
	o.Authorization.AlwaysAllowGroups = []string{"system:masters"}
	return o
}

// AddFlags binds the options.
func (o *Options) AddFlags(fs *pflag.FlagSet) {
	o.SecureServing.AddFlags(fs)
	o.Authentication.AddFlags(fs)
	o.Authorization.AddFlags(fs)
}

// Run serves until ctx ends.
func Run(ctx context.Context, o *Options) error {
	if err := o.SecureServing.MaybeDefaultWithSelfSignedCerts("localhost", nil, []net.IP{net.ParseIP("127.0.0.1")}); err != nil {
		return err
	}
	cfg := genericapiserver.NewRecommendedConfig(views.Codecs)
	cfg.EffectiveVersion = compatibility.NewEffectiveVersionFromString("1.37", "", "")
	namer := openapinamer.NewDefinitionNamer(views.Scheme)
	cfg.OpenAPIConfig = genericapiserver.DefaultOpenAPIConfig(openapi.GetOpenAPIDefinitions, namer)
	cfg.OpenAPIConfig.Info.Title, cfg.OpenAPIConfig.Info.Version = "vela.oam.dev", "v1alpha1"
	cfg.OpenAPIV3Config = genericapiserver.DefaultOpenAPIV3Config(openapi.GetOpenAPIDefinitions, namer)
	cfg.OpenAPIV3Config.Info.Title, cfg.OpenAPIV3Config.Info.Version = "vela.oam.dev", "v1alpha1"
	if err := o.SecureServing.ApplyTo(&cfg.SecureServing, &cfg.LoopbackClientConfig); err != nil {
		return err
	}
	if err := o.Authentication.ApplyTo(&cfg.Authentication, cfg.SecureServing, nil); err != nil {
		return err
	}
	if err := o.Authorization.ApplyTo(&cfg.Authorization); err != nil {
		return err
	}

	// The index is the controller's; this server reads trackers live, by label.
	velacache.OptimizeListOp = false
	restCfg, err := ctrl.GetConfig()
	if err != nil {
		return err
	}
	restCfg.UserAgent = "vela-core-apiserver"
	live, err := client.New(restCfg, client.Options{Scheme: common.Scheme})
	if err != nil {
		return err
	}
	// Nothing is served until the cache is filled, so a new replica takes no request it would answer from half of it.
	held, err := startCache(ctx, restCfg)
	if err != nil {
		return err
	}
	clusters, err := multicluster.NewClusterReader(restCfg, live.RESTMapper())
	if err != nil {
		return err
	}
	cli := newCaching(live, held, clusters)
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		// A render's provider calls are checked as the home of the definition making them, as on a reconcile.
		check := &calls.Check{Reader: cli, Decider: access.Logged(access.Local{Reader: cli})}
		velacuex.SetCallCheck(check.Call)
		application.CheckCompositions(check)
		upstreamcuex.DefaultCompiler.Get().CallCheck = velacuex.CheckCall
		renderscope.DefaultGrants.Shared = tenancy.SharedObjects(cli)
	}
	v := &viewspkg.Views{Client: cli, Decider: access.Local{Reader: cli}, Packages: func(ctx context.Context) ([]roles.Package, error) {
		out := calls.Builtins()
		var pkgs cuev1alpha1.PackageList
		if err := cli.List(ctx, &pkgs); err != nil {
			return out, nil //nolint:nilerr // without the Package CRD there are only the built-ins
		}
		for i := range pkgs.Items {
			if p, ok := calls.FromPackage(&pkgs.Items[i]); ok {
				out = append(out, p)
			}
		}
		return out, nil
	}}
	renderer := &viewspkg.Renderer{Client: cli, Config: restCfg}

	server, err := cfg.Complete().New("vela-core-apiserver", genericapiserver.NewEmptyDelegate())
	if err != nil {
		return err
	}
	group := genericapiserver.NewDefaultAPIGroupInfo(views.GroupName, views.Scheme, runtime.NewParameterCodec(views.Scheme), views.Codecs)
	group.VersionedResourcesStorageMap[views.SchemeGroupVersion.Version] = Storage(v, renderer, &viewspkg.ConfigWriter{Views: v, Client: cli}, live)
	if err := server.InstallAPIGroup(&group); err != nil {
		return fmt.Errorf("installing %s: %w", views.GroupName, err)
	}
	return server.PrepareRun().RunWithContext(ctx)
}

// Storage is the group's resources. live reads past the cache the others read from.
func Storage(v *viewspkg.Views, r *viewspkg.Renderer, w *viewspkg.ConfigWriter, live client.Reader) map[string]rest.Storage {
	resources := map[string]rest.Storage{
		"definitions": &registry.View{Resource: "definitions", Kind: "Definition",
			Empty: func() runtime.Object { return &views.Definition{} }, EmptyList: func() runtime.Object { return &views.DefinitionList{} },
			Items: func(ctx context.Context, ns string) ([]runtime.Object, error) {
				defs, err := v.Definitions(ctx, ns)
				out := make([]runtime.Object, 0, len(defs))
				for i := range defs {
					out = append(out, &defs[i])
				}
				return out, err
			},
			Detail: func(ctx context.Context, obj runtime.Object) runtime.Object {
				d := obj.(*views.Definition)
				d.Spec.Schema = v.Schema(ctx, d.Spec.Kind, d.Spec.Home, d.Spec.Name)
				d.Spec.Form = v.Form(ctx, d.Spec.Kind, d.Spec.Home, d.Spec.Name)
				return d
			},
			Columns: []registry.Column{
				{Name: "Kind", Cell: func(o runtime.Object) interface{} { return o.(*views.Definition).Spec.Kind }},
				{Name: "Home", Cell: func(o runtime.Object) interface{} { return o.(*views.Definition).Spec.Home }},
				{Name: "Module", Cell: func(o runtime.Object) interface{} { return o.(*views.Definition).Spec.Module }},
				{Name: "Granted", Cell: func(o runtime.Object) interface{} { return o.(*views.Definition).Spec.Granted }},
			}},
		"packages": &registry.View{Resource: "packages", Kind: "Package",
			Empty: func() runtime.Object { return &views.Package{} }, EmptyList: func() runtime.Object { return &views.PackageList{} },
			Items: func(ctx context.Context, ns string) ([]runtime.Object, error) {
				pkgs, err := v.PackageViews(ctx, ns)
				out := make([]runtime.Object, 0, len(pkgs))
				for i := range pkgs {
					out = append(out, &pkgs[i])
				}
				return out, err
			},
			Columns: []registry.Column{
				{Name: "Path", Cell: func(o runtime.Object) interface{} { return o.(*views.Package).Spec.Path }},
				{Name: "Functions", Cell: func(o runtime.Object) interface{} { return len(o.(*views.Package).Spec.Functions) }},
			}},
		"destinations": &registry.View{Resource: "destinations", Kind: "Destination",
			Empty: func() runtime.Object { return &views.Destination{} }, EmptyList: func() runtime.Object { return &views.DestinationList{} },
			Items: func(ctx context.Context, ns string) ([]runtime.Object, error) {
				ts, err := v.Destinations(ctx, ns)
				out := make([]runtime.Object, 0, len(ts))
				for i := range ts {
					out = append(out, &ts[i])
				}
				return out, err
			},
			Columns: []registry.Column{
				{Name: "Cluster", Cell: func(o runtime.Object) interface{} { return o.(*views.Destination).Spec.Cluster }},
				{Name: "Env", Cell: func(o runtime.Object) interface{} { return o.(*views.Destination).Spec.Env }},
				{Name: "Alias", Cell: func(o runtime.Object) interface{} { return o.(*views.Destination).Spec.Alias }},
			}},
		"revisions": &registry.View{Resource: "revisions", Kind: "Revision",
			Empty: func() runtime.Object { return &views.Revision{} }, EmptyList: func() runtime.Object { return &views.RevisionList{} },
			One: func(ctx context.Context, ns, name string) (runtime.Object, error) { return v.Revision(ctx, ns, name) },
			Selected: func(ctx context.Context, ns string, sel labels.Selector) ([]runtime.Object, error) {
				revs, err := v.Revisions(ctx, ns, sel)
				out := make([]runtime.Object, 0, len(revs))
				for i := range revs {
					out = append(out, &revs[i])
				}
				return out, err
			},
			Columns: []registry.Column{
				{Name: "Application", Cell: func(o runtime.Object) interface{} { return o.(*views.Revision).Labels[oam.LabelAppName] }},
				{Name: "Succeeded", Cell: func(o runtime.Object) interface{} { return o.(*views.Revision).Status.Succeeded }},
				{Name: "Created", Cell: func(o runtime.Object) interface{} {
					return o.(*views.Revision).CreationTimestamp.UTC().Format(time.RFC3339)
				}},
			}},
		"configtemplates": &registry.View{Resource: "configtemplates", Kind: "ConfigTemplate",
			Empty: func() runtime.Object { return &views.ConfigTemplate{} }, EmptyList: func() runtime.Object { return &views.ConfigTemplateList{} },
			One: func(ctx context.Context, ns, name string) (runtime.Object, error) {
				return v.ConfigTemplate(ctx, ns, name)
			},
			Items: func(ctx context.Context, ns string) ([]runtime.Object, error) {
				ts, err := v.ConfigTemplates(ctx, ns)
				out := make([]runtime.Object, 0, len(ts))
				for i := range ts {
					out = append(out, &ts[i])
				}
				return out, err
			},
			Columns: []registry.Column{
				{Name: "Home", Cell: func(o runtime.Object) interface{} { return o.(*views.ConfigTemplate).Spec.Home }},
				{Name: "Scope", Cell: func(o runtime.Object) interface{} { return o.(*views.ConfigTemplate).Spec.Scope }},
				{Name: "Sensitive", Cell: func(o runtime.Object) interface{} { return o.(*views.ConfigTemplate).Spec.Sensitive }},
				{Name: "Description", Cell: func(o runtime.Object) interface{} { return o.(*views.ConfigTemplate).Spec.Description }},
			}},
		"operationtemplates": &registry.View{Resource: "operationtemplates", Kind: "OperationTemplate",
			Empty: func() runtime.Object { return &views.OperationTemplate{} }, EmptyList: func() runtime.Object { return &views.OperationTemplateList{} },
			One: func(ctx context.Context, ns, name string) (runtime.Object, error) {
				return v.OperationTemplateNamed(ctx, ns, name)
			},
			Items: func(ctx context.Context, ns string) ([]runtime.Object, error) {
				ts, err := v.OperationTemplates(ctx, ns)
				out := make([]runtime.Object, 0, len(ts))
				for i := range ts {
					out = append(out, &ts[i])
				}
				return out, err
			},
			Columns: []registry.Column{
				{Name: "Home", Cell: func(o runtime.Object) interface{} { return o.(*views.OperationTemplate).Spec.Home }},
				{Name: "Impact", Cell: func(o runtime.Object) interface{} { return o.(*views.OperationTemplate).Spec.Impact }},
				{Name: "Description", Cell: func(o runtime.Object) interface{} { return o.(*views.OperationTemplate).Spec.Description }},
			}},
		"applicationresourcetrackers": &registry.View{Resource: "applicationresourcetrackers", Kind: "ApplicationResourceTracker",
			Empty:     func() runtime.Object { return &views.ApplicationResourceTracker{} },
			EmptyList: func() runtime.Object { return &views.ApplicationResourceTrackerList{} },
			One:       func(ctx context.Context, ns, name string) (runtime.Object, error) { return v.Tracker(ctx, ns, name) },
			Selected: func(ctx context.Context, ns string, sel labels.Selector) ([]runtime.Object, error) {
				ts, err := v.Trackers(ctx, ns, sel)
				out := make([]runtime.Object, 0, len(ts))
				for i := range ts {
					out = append(out, &ts[i])
				}
				return out, err
			},
			Columns: []registry.Column{
				{Name: "Application", Cell: func(o runtime.Object) interface{} {
					return o.(*views.ApplicationResourceTracker).Labels[oam.LabelAppName]
				}},
				{Name: "Type", Cell: func(o runtime.Object) interface{} { return o.(*views.ApplicationResourceTracker).Spec.Type }},
				{Name: "Generation", Cell: func(o runtime.Object) interface{} {
					return o.(*views.ApplicationResourceTracker).Spec.ApplicationGeneration
				}},
				{Name: "Objects", Cell: func(o runtime.Object) interface{} {
					return len(o.(*views.ApplicationResourceTracker).Spec.ManagedResources)
				}},
			}},
		"configs":      &registry.Configs{Write: w.Write},
		"renders":      &registry.Renders{Render: r.Render},
		"roleoptions":  &registry.RoleOptions{Find: (&viewspkg.RoleFinder{Client: w.Client}).Find},
		"memberships":  &registry.Memberships{Of: (&viewspkg.Members{Client: w.Client}).Of},
		"grantoptions": &registry.GrantOptions{Find: (&viewspkg.GrantFinder{Client: w.Client}).Find},
	}
	if utilfeature.DefaultFeatureGate.Enabled(features.EnableOperations) {
		// Not logged: nobody is refused anything by a review.
		resources["operationreviews"] = &registry.OperationReviews{Answer: (&viewspkg.OperationReviewer{Client: w.Client, Live: live,
			Decider: access.Review{Client: w.Client}}).Answer}
	}
	if utilfeature.DefaultFeatureGate.Enabled(features.EnableApplicationTemplates) {
		resources["templates"] = &registry.View{Resource: "templates", Kind: "Template",
			Empty: func() runtime.Object { return &views.Template{} }, EmptyList: func() runtime.Object { return &views.TemplateList{} },
			One: func(ctx context.Context, ns, name string) (runtime.Object, error) { return v.Template(ctx, ns, name) },
			Items: func(ctx context.Context, ns string) ([]runtime.Object, error) {
				ts, err := v.Templates(ctx, ns)
				out := make([]runtime.Object, 0, len(ts))
				for i := range ts {
					out = append(out, &ts[i])
				}
				return out, err
			},
			Columns: []registry.Column{
				{Name: "Version", Cell: func(o runtime.Object) interface{} { return o.(*views.Template).Spec.Version }},
				{Name: "Category", Cell: func(o runtime.Object) interface{} { return o.(*views.Template).Spec.Category }},
				{Name: "Description", Cell: func(o runtime.Object) interface{} { return o.(*views.Template).Spec.Description }},
			}}
	}
	return resources
}
