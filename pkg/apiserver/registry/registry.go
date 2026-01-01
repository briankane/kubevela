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

// Package registry serves vela.oam.dev's views as REST storage: every read is derived for the request's
// namespace, and a render writes nothing.
package registry

import (
	"context"
	"fmt"

	authenticationv1 "k8s.io/api/authentication/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metainternalversion "k8s.io/apimachinery/pkg/apis/meta/internalversion"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	genericrequest "k8s.io/apiserver/pkg/endpoints/request"
	"k8s.io/apiserver/pkg/registry/rest"

	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
)

// Column is one column of a list's table.
type Column struct {
	Name string
	Cell func(obj runtime.Object) interface{}
}

// View is a read-only namespaced resource, listed for the request's namespace.
type View struct {
	Resource  string
	Kind      string
	Empty     func() runtime.Object
	EmptyList func() runtime.Object
	// Items gives the items for a namespace, already filtered to what its project may use.
	Items func(ctx context.Context, ns string) ([]runtime.Object, error)
	// Selected and One replace Items where reading every item to answer for a few costs too much. One reports a
	// name that is not there as NotFound.
	Selected func(ctx context.Context, ns string, sel labels.Selector) ([]runtime.Object, error)
	One      func(ctx context.Context, ns, name string) (runtime.Object, error)
	// Detail fills in what only a get returns, such as a definition's schema.
	Detail  func(ctx context.Context, obj runtime.Object) runtime.Object
	Columns []Column
}

var (
	_ rest.Getter               = &View{}
	_ rest.Lister               = &View{}
	_ rest.Scoper               = &View{}
	_ rest.Storage              = &View{}
	_ rest.SingularNameProvider = &View{}
	_ rest.TableConvertor       = &View{}
	_ rest.CategoriesProvider   = &View{}
)

// New implements rest.Storage.
func (v *View) New() runtime.Object { return v.Empty() }

// Destroy implements rest.Storage.
func (v *View) Destroy() {}

// NamespaceScoped implements rest.Scoper.
func (v *View) NamespaceScoped() bool { return true }

// GetSingularName implements rest.SingularNameProvider.
func (v *View) GetSingularName() string { return v.Resource[:len(v.Resource)-1] }

// Categories implements rest.CategoriesProvider.
func (v *View) Categories() []string { return []string{"vela"} }

// NewList implements rest.Lister.
func (v *View) NewList() runtime.Object { return v.EmptyList() }

func namespace(ctx context.Context) (string, error) {
	ns, ok := genericrequest.NamespaceFrom(ctx)
	if !ok || ns == "" {
		return "", apierrors.NewBadRequest("a namespace is required: the views answer for its project")
	}
	return ns, nil
}

// Get implements rest.Getter.
func (v *View) Get(ctx context.Context, name string, _ *metav1.GetOptions) (runtime.Object, error) {
	ns, err := namespace(ctx)
	if err != nil {
		return nil, err
	}
	if v.One != nil {
		o, err := v.One(ctx, ns, name)
		switch {
		case err == nil:
			return o, nil
		case apierrors.IsNotFound(err):
			return nil, apierrors.NewNotFound(schema.GroupResource{Group: views.GroupName, Resource: v.Resource}, name)
		}
		return nil, apierrors.NewInternalError(err)
	}
	items, err := v.Items(ctx, ns)
	if err != nil {
		return nil, apierrors.NewInternalError(err)
	}
	for _, o := range items {
		if m, err := meta.Accessor(o); err == nil && m.GetName() == name {
			if v.Detail != nil {
				o = v.Detail(ctx, o)
			}
			return o, nil
		}
	}
	return nil, apierrors.NewNotFound(schema.GroupResource{Group: views.GroupName, Resource: v.Resource}, name)
}

// List implements rest.Lister.
func (v *View) List(ctx context.Context, opts *metainternalversion.ListOptions) (runtime.Object, error) {
	ns, err := namespace(ctx)
	if err != nil {
		return nil, err
	}
	sel := labels.Everything()
	if opts != nil && opts.LabelSelector != nil {
		sel = opts.LabelSelector
	}
	var items []runtime.Object
	if v.Selected != nil {
		items, err = v.Selected(ctx, ns, sel)
	} else {
		items, err = v.Items(ctx, ns)
	}
	if err != nil {
		return nil, apierrors.NewInternalError(err)
	}
	var kept []runtime.Object
	for _, o := range items {
		if m, err := meta.Accessor(o); err == nil && sel.Matches(labels.Set(m.GetLabels())) {
			kept = append(kept, o)
		}
	}
	list := v.EmptyList()
	if err := meta.SetList(list, kept); err != nil {
		return nil, apierrors.NewInternalError(err)
	}
	return list, nil
}

// ConvertToTable implements rest.TableConvertor, so kubectl and k9s show the columns.
func (v *View) ConvertToTable(_ context.Context, obj runtime.Object, _ runtime.Object) (*metav1.Table, error) {
	t := &metav1.Table{ColumnDefinitions: []metav1.TableColumnDefinition{{Name: "Name", Type: "string", Format: "name"}}}
	for _, c := range v.Columns {
		t.ColumnDefinitions = append(t.ColumnDefinitions, metav1.TableColumnDefinition{Name: c.Name, Type: "string"})
	}
	var items []runtime.Object
	if meta.IsListType(obj) {
		var err error
		if items, err = meta.ExtractList(obj); err != nil {
			return nil, err
		}
	} else {
		items = []runtime.Object{obj}
	}
	for _, o := range items {
		m, err := meta.Accessor(o)
		if err != nil {
			return nil, err
		}
		row := metav1.TableRow{Cells: []interface{}{m.GetName()}, Object: runtime.RawExtension{Object: o}}
		for _, c := range v.Columns {
			row.Cells = append(row.Cells, c.Cell(o))
		}
		t.Rows = append(t.Rows, row)
	}
	return t, nil
}

// Renderer renders an Application as its namespace's project.
type Renderer func(ctx context.Context, ns string, r *views.Render) (*views.Render, error)

// Renders is create-only: the body is an Application, the result what the controller would apply.
type Renders struct {
	Render Renderer
}

var (
	_ rest.Creater              = &Renders{}
	_ rest.Scoper               = &Renders{}
	_ rest.SingularNameProvider = &Renders{}
)

// New implements rest.Storage.
func (r *Renders) New() runtime.Object { return &views.Render{} }

// Destroy implements rest.Storage.
func (r *Renders) Destroy() {}

// NamespaceScoped implements rest.Scoper.
func (r *Renders) NamespaceScoped() bool { return true }

// GetSingularName implements rest.SingularNameProvider.
func (r *Renders) GetSingularName() string { return "render" }

// Create implements rest.Creater. Nothing is stored, so dry run and a real create are the same.
func (r *Renders) Create(ctx context.Context, obj runtime.Object, validate rest.ValidateObjectFunc, _ *metav1.CreateOptions) (runtime.Object, error) {
	ns, err := namespace(ctx)
	if err != nil {
		return nil, err
	}
	in, ok := obj.(*views.Render)
	if !ok {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("not a Render: %T", obj))
	}
	if validate != nil {
		if err := validate(ctx, obj); err != nil {
			return nil, err
		}
	}
	return r.Render(ctx, ns, in)
}

// Configs is create-only: the body is a Config from a sensitive template, which the hub writes for the caller.
type Configs struct {
	Write func(ctx context.Context, ns string, c *views.Config, user authenticationv1.UserInfo, dryRun bool) (*views.Config, error)
}

var (
	_ rest.Creater              = &Configs{}
	_ rest.Scoper               = &Configs{}
	_ rest.SingularNameProvider = &Configs{}
)

// New implements rest.Storage.
func (c *Configs) New() runtime.Object { return &views.Config{} }

// Destroy implements rest.Storage.
func (c *Configs) Destroy() {}

// NamespaceScoped implements rest.Scoper.
func (c *Configs) NamespaceScoped() bool { return true }

// GetSingularName implements rest.SingularNameProvider.
func (c *Configs) GetSingularName() string { return "config" }

// Create implements rest.Creater.
func (c *Configs) Create(ctx context.Context, obj runtime.Object, validate rest.ValidateObjectFunc, opts *metav1.CreateOptions) (runtime.Object, error) {
	ns, err := namespace(ctx)
	if err != nil {
		return nil, err
	}
	in, ok := obj.(*views.Config)
	if !ok {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("not a Config: %T", obj))
	}
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	if validate != nil {
		if err := validate(ctx, obj); err != nil {
			return nil, err
		}
	}
	return c.Write(ctx, ns, in, user, opts != nil && len(opts.DryRun) > 0)
}

func caller(ctx context.Context) (authenticationv1.UserInfo, error) {
	who, ok := genericrequest.UserFrom(ctx)
	if !ok {
		return authenticationv1.UserInfo{}, apierrors.NewUnauthorized("the hub did not say who is asking")
	}
	user := authenticationv1.UserInfo{Username: who.GetName(), UID: who.GetUID(), Groups: who.GetGroups(), Extra: map[string]authenticationv1.ExtraValue{}}
	for k, v := range who.GetExtra() {
		user.Extra[k] = v
	}
	return user, nil
}

// RoleOptions is create-only: the body is what somebody needs to do, the result the roles they may assume to do it.
type RoleOptions struct {
	Find func(ctx context.Context, ns string, o *views.RoleOptions, user authenticationv1.UserInfo) (*views.RoleOptions, error)
}

var (
	_ rest.Creater              = &RoleOptions{}
	_ rest.Scoper               = &RoleOptions{}
	_ rest.SingularNameProvider = &RoleOptions{}
)

// New implements rest.Storage.
func (r *RoleOptions) New() runtime.Object { return &views.RoleOptions{} }

// Destroy implements rest.Storage.
func (r *RoleOptions) Destroy() {}

// NamespaceScoped implements rest.Scoper.
func (r *RoleOptions) NamespaceScoped() bool { return true }

// GetSingularName implements rest.SingularNameProvider.
func (r *RoleOptions) GetSingularName() string { return "roleoptions" }

// Create implements rest.Creater. Nothing is stored, so dry run and a real create are the same.
func (r *RoleOptions) Create(ctx context.Context, obj runtime.Object, _ rest.ValidateObjectFunc, _ *metav1.CreateOptions) (runtime.Object, error) {
	ns, err := namespace(ctx)
	if err != nil {
		return nil, err
	}
	in, ok := obj.(*views.RoleOptions)
	if !ok {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("not RoleOptions: %T", obj))
	}
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	return r.Find(ctx, ns, in, user)
}

// Memberships is create-only: the result is the Tenants and projects whoever creates it belongs to.
type Memberships struct {
	Of func(ctx context.Context, user authenticationv1.UserInfo) (*views.Membership, error)
}

var (
	_ rest.Creater              = &Memberships{} //nolint:misspell // the interface's name
	_ rest.Scoper               = &Memberships{}
	_ rest.SingularNameProvider = &Memberships{}
)

// New implements rest.Storage.
func (r *Memberships) New() runtime.Object { return &views.Membership{} }

// Destroy implements rest.Storage.
func (r *Memberships) Destroy() {}

// NamespaceScoped implements rest.Scoper.
func (r *Memberships) NamespaceScoped() bool { return false }

// GetSingularName implements rest.SingularNameProvider.
func (r *Memberships) GetSingularName() string { return "membership" }

// Create implements the interface. Nothing is stored, so dry run and a real create are the same.
func (r *Memberships) Create(ctx context.Context, _ runtime.Object, _ rest.ValidateObjectFunc, _ *metav1.CreateOptions) (runtime.Object, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	return r.Of(ctx, user)
}

// GrantOptions is create-only: the result is what may be granted in the namespace, and what to write for the change in the body.
type GrantOptions struct {
	Find func(ctx context.Context, ns string, o *views.GrantOptions, user authenticationv1.UserInfo) (*views.GrantOptions, error)
}

var (
	_ rest.Creater              = &GrantOptions{}
	_ rest.Scoper               = &GrantOptions{}
	_ rest.SingularNameProvider = &GrantOptions{}
)

// New implements rest.Storage.
func (r *GrantOptions) New() runtime.Object { return &views.GrantOptions{} }

// Destroy implements rest.Storage.
func (r *GrantOptions) Destroy() {}

// NamespaceScoped implements rest.Scoper.
func (r *GrantOptions) NamespaceScoped() bool { return true }

// GetSingularName implements rest.SingularNameProvider.
func (r *GrantOptions) GetSingularName() string { return "grantoptions" }

// Create implements rest.Creater. Nothing is stored, so dry run and a real create are the same.
func (r *GrantOptions) Create(ctx context.Context, obj runtime.Object, _ rest.ValidateObjectFunc, _ *metav1.CreateOptions) (runtime.Object, error) {
	ns, err := namespace(ctx)
	if err != nil {
		return nil, err
	}
	in, ok := obj.(*views.GrantOptions)
	if !ok {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("not GrantOptions: %T", obj))
	}
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	return r.Find(ctx, ns, in, user)
}

// OperationReviews is create-only: the body names an Operation, the result is what whoever creates it may ask of it.
type OperationReviews struct {
	Answer func(ctx context.Context, ns string, o *views.OperationReview, user authenticationv1.UserInfo) (*views.OperationReview, error)
}

var (
	_ rest.Creater              = &OperationReviews{} //nolint:misspell // the interface's name
	_ rest.Scoper               = &OperationReviews{}
	_ rest.SingularNameProvider = &OperationReviews{}
)

// New implements rest.Storage.
func (r *OperationReviews) New() runtime.Object { return &views.OperationReview{} }

// Destroy implements rest.Storage.
func (r *OperationReviews) Destroy() {}

// NamespaceScoped implements rest.Scoper.
func (r *OperationReviews) NamespaceScoped() bool { return true }

// GetSingularName implements rest.SingularNameProvider.
func (r *OperationReviews) GetSingularName() string { return "operationreview" }

// Create implements the interface. Nothing is stored, so dry run and a real create are the same.
func (r *OperationReviews) Create(ctx context.Context, obj runtime.Object, _ rest.ValidateObjectFunc, _ *metav1.CreateOptions) (runtime.Object, error) {
	ns, err := namespace(ctx)
	if err != nil {
		return nil, err
	}
	in, ok := obj.(*views.OperationReview)
	if !ok {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("not an OperationReview: %T", obj))
	}
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	return r.Answer(ctx, ns, in, user)
}
