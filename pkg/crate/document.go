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

package crate

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	pathpkg "path"
	"regexp"
	"strings"
	"unicode"

	utiljson "k8s.io/apimachinery/pkg/util/json"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/cue/condition"
	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// DocumentFileName is the crate document in a crate tree. A tree holding it
// is read from it, in place of _crate.cue and the v<N>/ directories.
const DocumentFileName = "crate.json"

// Document is a crate as data: what every SDK publishes. Its members are
// definition documents (structured.Document), package sources and plain
// objects; the reader checks each one and turns the crate into the model
// a crate tree parses to.
type Document struct {
	Crate       string `json:"crate"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
	// Placement is where the crate's objects install by default, hub or
	// runtime; a line's placement and an object's annotation win over it.
	Placement string `json:"placement,omitempty"`
	// Install is a component definition whose parameters are the crate's
	// install parameters and whose outputs are the objects built from them.
	Install json.RawMessage `json:"install,omitempty"`
	// Parameter is the crate's parameter schema as _crate.cue writes it, for
	// a crate with no install component; one with one takes its params.
	Parameter string `json:"parameter,omitempty"`
	// Condition decides whether the crate installs: a CUE file as
	// _crate.cue writes it, whose enabled field reads the crate's parameter,
	// the installer's context and read-only vela/kube.
	Condition string `json:"condition,omitempty"`
	// Auxiliary are crate-wide objects.
	Auxiliary []map[string]interface{} `json:"auxiliary,omitempty"`
	Lines     []LineDocument           `json:"lines"`
}

// LineDocument is one API line and its members.
type LineDocument struct {
	APIVersion string `json:"apiVersion"`
	// Enabled is the author's switch; absent means true.
	Enabled *bool `json:"enabled,omitempty"`
	// Placement is where the line's objects install by default.
	Placement string `json:"placement,omitempty"`
	// Condition decides whether the line installs: a CUE file as
	// _version.cue writes it, whose enabled field reads the crate's
	// parameter, the installer's context and read-only vela/kube. One that
	// reads the cluster is read again live once the line installs.
	Condition   string                   `json:"condition,omitempty"`
	Packages    []PackageDocument        `json:"packages,omitempty"`
	Definitions []json.RawMessage        `json:"definitions,omitempty"`
	Resources   []map[string]interface{} `json:"resources,omitempty"`
	// OperationTemplates and ApplicationTemplates are the line's templates,
	// installed after its definitions.
	OperationTemplates   []TemplateDocument `json:"operationTemplates,omitempty"`
	ApplicationTemplates []TemplateDocument `json:"applicationTemplates,omitempty"`
	// Source is a published definition module the line installs as its
	// definitions, after its own.
	Source *Source `json:"source,omitempty"`
}

// PackageDocument is a CueX package member: its CUE files by name, and the
// functions its server answers, whose CUE is functions.cue.
type PackageDocument struct {
	Name      string                `json:"name"`
	Templates map[string]string     `json:"templates,omitempty"`
	Functions []structured.Function `json:"functions,omitempty"`
	// Server is what answers the functions' calls: the crate installs it
	// on the hub, where the controller calls it.
	Server *PackageServer `json:"server,omitempty"`
}

// PackageServer is the server a package of functions is answered by: an
// image the author builds, listening on Port, which it reads from PORT, and
// answering the package VELA_PACKAGE names, <apiVersion>/<name>.
type PackageServer struct {
	Image    string `json:"image"`
	Port     int32  `json:"port,omitempty"`
	Replicas *int32 `json:"replicas,omitempty"`
}

// DefaultServerPort is the port a package's server listens on unless it
// names another.
const DefaultServerPort = 8080

// AnnotationPackageServer names the Service, and its port, that answers a
// Package's functions. The render writes the Package's endpoint from it,
// once the Service's namespace is known.
const AnnotationPackageServer = "crate.oam.dev/server"

// FunctionsFileName is the file of a package member's templates that holds
// the CUE of its functions.
const FunctionsFileName = "functions.cue"

// packageTemplates are a package member's CUE files: those written, and
// functions.cue for its functions, which call the Package it installs as.
func packageTemplates(crateName, apiVersion string, p PackageDocument) (map[string]string, error) {
	if len(p.Functions) == 0 {
		return p.Templates, nil
	}
	if _, ok := p.Templates[FunctionsFileName]; ok {
		return nil, fmt.Errorf("%s is its functions' CUE, written for it", FunctionsFileName)
	}
	if !packageClause.MatchString(p.Name) {
		return nil, fmt.Errorf("a package with functions is named as a CUE package is: a letter, then letters, digits and _")
	}
	src, err := structured.FunctionsCUE(p.Name, PackageName(crateName, apiVersion, p.Name), p.Functions)
	if err != nil {
		return nil, err
	}
	out := map[string]string{FunctionsFileName: src}
	for f, t := range p.Templates {
		out[f] = t
	}
	return out, nil
}

// packageClause is a package name CUE takes as a package clause.
var packageClause = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// CUEFileName is the crate document written in CUE: the same fields as
// crate.json, with each definition and package file named by its path in the
// crate tree. A definition file is a v2 definition as CUE writes one.
const CUEFileName = "crate.cue"

// cueDocument is crate.cue as it decodes: Document with files for members.
type cueDocument struct {
	Crate       string                   `json:"crate"`
	Version     string                   `json:"version"`
	Description string                   `json:"description,omitempty"`
	Placement   string                   `json:"placement,omitempty"`
	Install     string                   `json:"install,omitempty"`
	Parameter   string                   `json:"parameter,omitempty"`
	Condition   string                   `json:"condition,omitempty"`
	Auxiliary   []map[string]interface{} `json:"auxiliary,omitempty"`
	Lines       []struct {
		APIVersion string `json:"apiVersion"`
		Enabled    *bool  `json:"enabled,omitempty"`
		Placement  string `json:"placement,omitempty"`
		Condition  string `json:"condition,omitempty"`
		Packages   []struct {
			Name  string   `json:"name"`
			Files []string `json:"files"`
		} `json:"packages,omitempty"`
		Definitions          []string                 `json:"definitions,omitempty"`
		Resources            []map[string]interface{} `json:"resources,omitempty"`
		OperationTemplates   []TemplateDocument       `json:"operationTemplates,omitempty"`
		ApplicationTemplates []TemplateDocument       `json:"applicationTemplates,omitempty"`
	} `json:"lines"`
}

// ReadCUEFS reads a crate tree holding crate.cue: the document it describes,
// with every file it names read from fsys.
func ReadCUEFS(fsys fs.FS) (*Crate, error) {
	data, err := CUEDocument(fsys)
	if err != nil {
		return nil, err
	}
	return ReadDocument(data)
}

// CUEDocument is the crate document a crate tree's crate.cue describes, as
// crate.json, with every file it names read from fsys.
func CUEDocument(fsys fs.FS) ([]byte, error) {
	src, err := fs.ReadFile(fsys, CUEFileName)
	if err != nil {
		return nil, err
	}
	v := cuecontext.New().CompileBytes(src, cue.Filename(CUEFileName))
	if err := v.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("read %s: %w", CUEFileName, err)
	}
	var in cueDocument
	if err := v.Decode(&in); err != nil {
		return nil, fmt.Errorf("read %s: %w", CUEFileName, err)
	}
	file := func(path string) (json.RawMessage, error) {
		bs, err := fs.ReadFile(fsys, path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", CUEFileName, err)
		}
		return json.Marshal(string(bs))
	}
	doc := Document{Crate: in.Crate, Version: in.Version, Description: in.Description, Placement: in.Placement, Parameter: in.Parameter, Auxiliary: in.Auxiliary}
	if in.Install != "" {
		if doc.Install, err = file(in.Install); err != nil {
			return nil, err
		}
	}
	text := func(path string) (string, error) {
		bs, err := fs.ReadFile(fsys, path)
		if err != nil {
			return "", fmt.Errorf("%s: %w", CUEFileName, err)
		}
		return string(bs), nil
	}
	if in.Condition != "" {
		if doc.Condition, err = text(in.Condition); err != nil {
			return nil, err
		}
	}
	for _, l := range in.Lines {
		line := LineDocument{APIVersion: l.APIVersion, Enabled: l.Enabled, Placement: l.Placement, Resources: l.Resources,
			OperationTemplates: l.OperationTemplates, ApplicationTemplates: l.ApplicationTemplates}
		if l.Condition != "" {
			if line.Condition, err = text(l.Condition); err != nil {
				return nil, err
			}
		}
		for _, p := range l.Packages {
			pkg := PackageDocument{Name: p.Name, Templates: map[string]string{}}
			for _, f := range p.Files {
				bs, err := fs.ReadFile(fsys, f)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", CUEFileName, err)
				}
				pkg.Templates[pathpkg.Base(f)] = string(bs)
			}
			line.Packages = append(line.Packages, pkg)
		}
		for _, d := range l.Definitions {
			raw, err := file(d)
			if err != nil {
				return nil, err
			}
			line.Definitions = append(line.Definitions, raw)
		}
		doc.Lines = append(doc.Lines, line)
	}
	return json.Marshal(doc)
}

// PackagePath is the import path of a crate's package member.
func PackagePath(crateName, apiVersion, name string) string {
	return crateName + "/" + apiVersion + "/" + name
}

// PackageName is the stored name of a crate's package member, which its
// functions name as their provider.
func PackageName(crateName, apiVersion, name string) string {
	return crateName + "-" + apiVersion + "-" + name
}

// InstallDefinitionName is the stored name of a crate's install component.
func InstallDefinitionName(crateName string) string { return crateName + "-install" }

// ConditionSourceName is the stored name of a line's condition source.
func ConditionSourceName(crateName, apiVersion string) string {
	return crateName + "-" + apiVersion + "-enabled"
}

// ReadDocumentFS reads the crate document of a crate tree.
func ReadDocumentFS(fsys fs.FS) (*Crate, error) {
	data, err := fs.ReadFile(fsys, DocumentFileName)
	if err != nil {
		return nil, err
	}
	return ReadDocument(data)
}

// ReadDocument checks every member of a crate document and returns the crate
// it describes. Definitions are read against vela/definition, with the
// line's packages importable as PackagePath, exactly as they will be on the
// cluster.
func ReadDocument(data []byte) (*Crate, error) {
	var doc Document
	if err := utiljson.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("read %s: %w", DocumentFileName, err)
	}
	if err := validateCrateName(doc.Crate, DocumentFileName); err != nil {
		return nil, err
	}
	if err := validateCrateVersion(doc.Version, DocumentFileName); err != nil {
		return nil, err
	}
	if len(doc.Lines) == 0 {
		return nil, fmt.Errorf("%s: crate %q has no API lines", DocumentFileName, doc.Crate)
	}
	if err := documentPlacement(doc.Placement, DocumentFileName); err != nil {
		return nil, err
	}
	for i, obj := range doc.Auxiliary {
		if err := checkWholeObject(obj, fmt.Sprintf("%s: auxiliary[%d]", DocumentFileName, i)); err != nil {
			return nil, err
		}
		if err := checkObjectPlacement(obj, fmt.Sprintf("%s: auxiliary[%d]", DocumentFileName, i)); err != nil {
			return nil, err
		}
	}
	out := &Crate{
		Name:        doc.Crate,
		Version:     doc.Version,
		Description: doc.Description,
		Placement:   doc.Placement,
		Auxiliary:   doc.Auxiliary,
		Lines:       map[string]Line{},
	}

	// A crate's packages are importable by every member: the install
	// component and the line's definitions alike.
	var allPkgs []cuexruntime.Package
	pkgObjs := map[string][]map[string]interface{}{}
	for _, l := range doc.Lines {
		for _, p := range l.Packages {
			objs, pkg, err := packageMember(doc.Crate, l.APIVersion, p)
			if err != nil {
				return nil, err
			}
			allPkgs = append(allPkgs, pkg)
			pkgObjs[l.APIVersion] = append(pkgObjs[l.APIVersion], objs...)
		}
	}
	compile := memberCompiler(allPkgs)

	if len(doc.Install) > 0 {
		obj, kind, err := definitionMember(doc.Install, InstallDefinitionName(doc.Crate), compile)
		if err != nil {
			return nil, fmt.Errorf("install: %w", err)
		}
		if kind != "component" {
			return nil, fmt.Errorf("install: is a %s, not a component", kind)
		}
		setName(obj, InstallDefinitionName(doc.Crate))
		out.InstallMember = &InstallMember{Definition: InstallDefinitionName(doc.Crate)}
		// The install component's parameters are the crate's: its enabled
		// conditions read the values the component is given.
		if out.Parameters, err = installParameters(obj); err != nil {
			return nil, fmt.Errorf("install: %w", err)
		}
		out.Bootstrap = append(out.Bootstrap, obj)
	}
	if doc.Parameter != "" {
		if out.InstallMember != nil {
			return nil, fmt.Errorf("%s: parameter: the install component's params are the crate's parameters; declare them there", DocumentFileName)
		}
		var err error
		if out.Parameters, err = compileParameterSchema(DocumentFileName, doc.Parameter); err != nil {
			return nil, err
		}
	}
	if doc.Condition != "" {
		var err error
		if out.Condition, err = condition.ParseFile(DocumentFileName+": condition", doc.Condition, "enabled", conditionScope(out.Parameters)); err != nil {
			return nil, err
		}
	}

	var refs []templateRefs
	for _, l := range doc.Lines {
		where := fmt.Sprintf("%s: line %s", DocumentFileName, l.APIVersion)
		if err := validateAPIVersion(l.APIVersion, where); err != nil {
			return nil, err
		}
		if _, dup := out.Lines[l.APIVersion]; dup {
			return nil, fmt.Errorf("%s: declared twice", where)
		}
		if err := documentPlacement(l.Placement, where); err != nil {
			return nil, err
		}
		for i, obj := range l.Resources {
			if err := checkWholeObject(obj, fmt.Sprintf("%s: resources[%d]", where, i)); err != nil {
				return nil, err
			}
			if err := checkObjectPlacement(obj, fmt.Sprintf("%s: resources[%d]", where, i)); err != nil {
				return nil, err
			}
		}
		line := Line{APIVersion: l.APIVersion, Enabled: l.Enabled == nil || *l.Enabled, Placement: l.Placement, Source: l.Source}
		line.Auxiliary = append(append(line.Auxiliary, pkgObjs[l.APIVersion]...), l.Resources...)

		names := map[string]bool{}
		for _, p := range l.Packages {
			names[p.Name] = true
		}
		for i, raw := range l.Definitions {
			obj, _, err := definitionMember(raw, "", compile)
			if err != nil {
				return nil, fmt.Errorf("%s: definition %d: %w", where, i, err)
			}
			name := nameOf(obj)
			if names[name] {
				return nil, fmt.Errorf("%s: %q names two members", where, name)
			}
			names[name] = true
			line.Definitions = append(line.Definitions, obj)
		}
		for _, k := range templateKinds {
			members := l.OperationTemplates
			if k.kind == "ApplicationTemplate" {
				members = l.ApplicationTemplates
			}
			seen := map[string]bool{}
			for i, t := range members {
				at := fmt.Sprintf("%s: %s[%d]", where, k.key, i)
				obj, r, err := templateMember(k.kind, k.apiVersion, k.refs, t)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", at, err)
				}
				if seen[t.Name] {
					return nil, fmt.Errorf("%s: %q names two %ss", at, t.Name, k.kind)
				}
				seen[t.Name] = true
				line.Templates = append(line.Templates, obj)
				refs = append(refs, templateRefs{fmt.Sprintf("%s: %s %q", where, k.kind, t.Name), r})
			}
		}
		if len(line.Definitions) == 0 && line.Source == nil && len(line.Templates) == 0 {
			return nil, fmt.Errorf("%s: has no definitions", where)
		}

		if l.Condition != "" {
			var err error
			if line.Condition, err = condition.ParseFile(where, l.Condition, "enabled", conditionScope(out.Parameters)); err != nil {
				return nil, err
			}
		}
		out.Lines[l.APIVersion] = line
	}
	for _, r := range refs {
		if err := checkCrateRefs(out.Name, out.Lines, r.where, r.refs); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// memberCompilers compile a member with the packages its role renders with,
// the workflow packages unless the role registered its own, and the crate's
// own, so an import of a package member is checked against it.
type memberCompilers struct {
	pkgs   []cuexruntime.Package
	byRole map[string]structured.Compile
}

func memberCompiler(pkgs []cuexruntime.Package) *memberCompilers {
	return &memberCompilers{pkgs: pkgs, byRole: map[string]structured.Compile{}}
}

// forRole is the compiler of a member of role, such as #Trigger.
func (m *memberCompilers) forRole(role string) structured.Compile {
	base := providers.WorkflowPackages
	if f, ok := rolePackages[role]; ok {
		base = f
	} else {
		role = ""
	}
	if c, ok := m.byRole[role]; ok {
		return c
	}
	c := cuex.NewCompilerWithInternalPackages(append(base(), m.pkgs...)...)
	m.byRole[role] = func(src string) (cue.Value, error) {
		return c.CompileStringWithOptions(context.Background(), src, cuex.DisableResolveProviderFunctions{})
	}
	return m.byRole[role]
}

// rolePackages are the packages a role's members compile with, for a role
// whose engine has its own: triggers and actions, registered by
// pkg/apptrigger, which this package cannot import.
var rolePackages = map[string]func() []cuexruntime.Package{}

// RegisterRolePackages sets the packages members of role compile with.
func RegisterRolePackages(role string, pkgs func() []cuexruntime.Package) {
	rolePackages[role] = pkgs
}

// packageMember is a package member as the Package it installs as, and as a
// package the crate's other members import.
func packageMember(crateName, apiVersion string, p PackageDocument) ([]map[string]interface{}, cuexruntime.Package, error) {
	where := fmt.Sprintf("%s: line %s: package %q", DocumentFileName, apiVersion, p.Name)
	if p.Name == "" || len(p.Templates)+len(p.Functions) == 0 {
		return nil, nil, fmt.Errorf("%s: needs a name and its CUE or functions", where)
	}
	templates, err := packageTemplates(crateName, apiVersion, p)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", where, err)
	}
	pkg := &cuev1alpha1.Package{
		TypeMeta:   metav1.TypeMeta{APIVersion: cuev1alpha1.GroupVersion.String(), Kind: "Package"},
		ObjectMeta: metav1.ObjectMeta{Name: PackageName(crateName, apiVersion, p.Name)},
		Spec:       cuev1alpha1.PackageSpec{Path: PackagePath(crateName, apiVersion, p.Name), Templates: templates},
	}
	var server []map[string]interface{}
	switch {
	case len(p.Functions) > 0 && (p.Server == nil || p.Server.Image == ""):
		return nil, nil, fmt.Errorf("%s: a package of functions names the image that serves them", where)
	case p.Server != nil && len(p.Functions) == 0:
		return nil, nil, fmt.Errorf("%s: a server answers a package's functions, and it has none", where)
	case p.Server != nil:
		port := p.Server.Port
		if port == 0 {
			port = DefaultServerPort
		}
		pkg.Annotations = map[string]string{oam.AnnotationPlacement: "hub", AnnotationPackageServer: fmt.Sprintf("%s:%d", pkg.Name, port)}
		// The endpoint is the render's to write; this keeps the Package valid.
		pkg.Spec.Provider = &cuev1alpha1.Provider{Protocol: cuev1alpha1.ProtocolHTTP, Endpoint: fmt.Sprintf("http://%s:%d", pkg.Name, port)}
		server = serverObjects(pkg.Name, apiVersion+"/"+p.Name, *p.Server, port)
	}
	rt, err := cuexruntime.NewExternalPackage(pkg)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", where, err)
	}
	obj, err := runtime.DefaultUnstructuredConverter.ToUnstructured(pkg)
	if err != nil {
		return nil, nil, err
	}
	delete(obj, "status")
	meta, _ := obj["metadata"].(map[string]interface{})
	delete(meta, "creationTimestamp")
	return append([]map[string]interface{}{obj}, server...), rt, nil
}

// serverObjects are the Deployment and Service of a package's server, named
// as its Package and installed on the hub.
func serverObjects(name, member string, s PackageServer, port int32) []map[string]interface{} {
	replicas := int32(1)
	if s.Replicas != nil {
		replicas = *s.Replicas
	}
	labels := map[string]interface{}{"cuex.oam.dev/package": name}
	meta := func() map[string]interface{} {
		return map[string]interface{}{
			"name":        name,
			"labels":      map[string]interface{}{"cuex.oam.dev/package": name},
			"annotations": map[string]interface{}{oam.AnnotationPlacement: "hub"},
		}
	}
	return []map[string]interface{}{
		{
			"apiVersion": "apps/v1", "kind": "Deployment", "metadata": meta(),
			"spec": map[string]interface{}{
				"replicas": int64(replicas),
				"selector": map[string]interface{}{"matchLabels": labels},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{"labels": map[string]interface{}{"cuex.oam.dev/package": name}},
					"spec": map[string]interface{}{"containers": []interface{}{map[string]interface{}{
						"name":  "server",
						"image": s.Image,
						"env": []interface{}{
							map[string]interface{}{"name": "PORT", "value": fmt.Sprint(port)},
							map[string]interface{}{"name": "VELA_PACKAGE", "value": member},
						},
						"ports": []interface{}{map[string]interface{}{"name": "http", "containerPort": int64(port)}},
					}}},
				},
			},
		},
		{
			"apiVersion": "v1", "kind": "Service", "metadata": meta(),
			"spec": map[string]interface{}{
				"selector": map[string]interface{}{"cuex.oam.dev/package": name},
				"ports":    []interface{}{map[string]interface{}{"name": "http", "port": int64(port), "targetPort": "http"}},
			},
		},
	}
}

// DefinitionObject is the object a definition document installs as: a
// v2alpha1 Definition for a role the engine renders, the legacy definition
// otherwise. raw is a document as the SDKs publish one, or its CUE.
func DefinitionObject(raw json.RawMessage) (map[string]interface{}, error) {
	obj, _, err := definitionMember(raw, "", memberCompiler(nil))
	return obj, err
}

// definitionMember reads one definition document and returns the object it
// installs as, and its kind. A role the engine renders installs as a
// v2alpha1 Definition; any other role (policy, source) as the legacy
// definition the converter writes.
func definitionMember(raw json.RawMessage, name string, compilers *memberCompilers) (map[string]interface{}, string, error) {
	src, head, err := definitionSource(raw, name)
	if err != nil {
		return nil, "", err
	}
	role, _, err := structured.RoleOf(src)
	if err != nil {
		return nil, "", structured.Trace(raw, fmt.Errorf("%s %q: %w", head.Kind, head.Name, err))
	}
	compile := compilers.forRole(role)
	spec, ok, err := structured.Read(src, compile)
	switch {
	case err == nil && !ok:
		return nil, "", fmt.Errorf("is not a definition: a definition is one field, name: definition.#Role & {...}")
	case err == nil && spec.Name == "":
		return nil, "", fmt.Errorf("a definition needs a name")
	case err == nil && structured.Synthesized(spec.Role):
		labels, annotations, err := structured.Metadata(spec)
		if err != nil {
			return nil, "", err
		}
		d := &v2alpha1.Definition{
			TypeMeta:   metav1.TypeMeta{APIVersion: v2alpha1.SchemeGroupVersion.String(), Kind: v2alpha1.DefinitionKind},
			ObjectMeta: metav1.ObjectMeta{Name: spec.Name, Labels: labels, Annotations: annotations},
			Spec:       *spec,
		}
		obj, err := runtime.DefaultUnstructuredConverter.ToUnstructured(d)
		if err != nil {
			return nil, "", err
		}
		meta, _ := obj["metadata"].(map[string]interface{})
		delete(meta, "creationTimestamp")
		return obj, roleKind(spec.Role), nil
	case err == nil, err == structured.ErrNotSynthesized:
		// A crate installs a policy or a source as the X-Definition it runs as.
		legacy, _, err := structured.Convert(src, compile)
		if err != nil {
			return nil, "", fmt.Errorf("%s %q: %w", head.Kind, head.Name, err)
		}
		def := &definition.Definition{}
		if err := def.FromCUEString(legacy, nil); err != nil {
			return nil, "", fmt.Errorf("%s %q: %w", head.Kind, head.Name, err)
		}
		return def.Object, def.GetType(), nil
	default:
		return nil, "", structured.Trace(raw, fmt.Errorf("%s %q: %w", head.Kind, head.Name, err))
	}
}

// roleKind is a role's kind as a definition document names it: #Component
// is component, #WorkflowStep workflow-step.
func roleKind(role string) string {
	var b strings.Builder
	for i, r := range strings.TrimPrefix(role, "#") {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('-')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// definitionSource is a definition member's CUE: a definition document,
// written as CUE by FromJSON, or the CUE itself, given as a string. A
// non-empty name is the name it is stored under, set before it is read,
// since what is derived from a definition's name (a source's cache key)
// must be derived from that one.
func definitionSource(raw json.RawMessage, name string) (string, structured.Document, error) {
	var src string
	if json.Unmarshal(raw, &src) == nil {
		if name == "" {
			return src, structured.Document{Kind: "definition"}, nil
		}
		renamed, err := renameCUE(src, name)
		return renamed, structured.Document{Kind: "definition", Name: name}, err
	}
	if name != "" {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return "", structured.Document{}, err
		}
		fields["name"], _ = json.Marshal(name)
		var err error
		if raw, err = json.Marshal(fields); err != nil {
			return "", structured.Document{}, err
		}
	}
	var head structured.Document
	if err := json.Unmarshal(raw, &head); err != nil {
		return "", head, err
	}
	if head.Name == "" {
		return "", head, fmt.Errorf("%s: a definition needs a name", head.Kind)
	}
	src, err := structured.FromJSON(raw)
	if err != nil {
		return "", head, fmt.Errorf("%s %q: %w", head.Kind, head.Name, err)
	}
	return src, head, nil
}

// renameCUE is a definition file with its definition, the file's one
// top-level field, named name.
func renameCUE(src, name string) (string, error) {
	f, err := parser.ParseFile("definition.cue", src, parser.ParseComments)
	if err != nil {
		return "", err
	}
	var field *ast.Field
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.Field); ok {
			if field != nil {
				return "", fmt.Errorf("a definition file holds one definition")
			}
			field = fd
		}
	}
	if field == nil {
		return "", fmt.Errorf("a definition file holds one definition")
	}
	field.Label = ast.NewString(name)
	out, err := format.Node(f)
	return string(out), err
}

func nameOf(obj map[string]interface{}) string {
	meta, _ := obj["metadata"].(map[string]interface{})
	n, _ := meta["name"].(string)
	return n
}

// setName names a bootstrap member as it is stored: it carries no line, so
// stampIdentity does not name it.
func setName(obj map[string]interface{}, name string) {
	meta, _ := obj["metadata"].(map[string]interface{})
	if meta == nil {
		meta = map[string]interface{}{}
		obj["metadata"] = meta
	}
	meta["name"] = name
}

// documentPlacement checks a placement the document sets; empty sets none.
func documentPlacement(p, where string) error {
	if p == "" {
		return nil
	}
	if err := oam.ValidatePlacement(p); err != nil {
		return fmt.Errorf("%s: %w", where, err)
	}
	return nil
}

// installParameters is the parameter schema of the install component obj, a
// stored Definition.
func installParameters(obj map[string]interface{}) (*cue.Value, error) {
	d := &v2alpha1.Definition{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(obj, d); err != nil {
		return nil, err
	}
	src, err := structured.ParameterSchema(&d.Spec)
	if err != nil {
		return nil, err
	}
	v := cuecontext.New().CompileString(src).LookupPath(cue.ParsePath("parameter"))
	if err := v.Err(); err != nil {
		return nil, fmt.Errorf("parameter: %w", err)
	}
	return &v, nil
}
