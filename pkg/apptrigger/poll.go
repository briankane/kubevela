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

package apptrigger

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
	"github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/kubevela/kube-trigger/pkg/engine"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/registry/component"
)

// Poll source types: a Helm repository's charts, an OCI repository's tags,
// and a git repository's branches and tags, each read from a registry
// configured in the cluster (vela addon registry).
const (
	SourceTypeHelmRepository = "helm-repository"
	SourceTypeOCI            = "oci"
	SourceTypeGit            = "git"
)

// MinPollInterval is the shortest interval a registry source may poll at.
const MinPollInterval = time.Minute

// Registries looks a registry up by name, its credentials loaded.
type Registries func(ctx context.Context, name string) (component.Registry, error)

// Pollers poll registries for Applications' triggers. One is shared by every
// trigger, so the engine can tell that two targets are the same.
type Pollers struct {
	Registries Registries
}

func isPollSource(typ string) bool {
	return typ == SourceTypeHelmRepository || typ == SourceTypeOCI || typ == SourceTypeGit
}

type pollProperties struct {
	Registry   string           `json:"registry"`
	Chart      string           `json:"chart,omitempty"`
	Repository string           `json:"repository,omitempty"`
	Version    string           `json:"version,omitempty"`
	Tag        string           `json:"tag,omitempty"`
	Ref        string           `json:"ref,omitempty"`
	Interval   *metav1.Duration `json:"interval,omitempty"`
}

// parsePollSource checks a registry source's properties and makes its poll.
func parsePollSource(typ string, raw *runtime.RawExtension, p *Pollers) (*engine.PollSource, error) {
	var props pollProperties
	if raw != nil && len(raw.Raw) > 0 {
		dec := json.NewDecoder(strings.NewReader(string(raw.Raw)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&props); err != nil {
			return nil, err
		}
	}
	if props.Registry == "" {
		return nil, fmt.Errorf("%s needs a registry, as vela addon registry list shows them", typ)
	}
	t := registryTarget{Kind: typ, Registry: props.Registry, Version: props.Version, pollers: p}
	switch typ {
	case SourceTypeHelmRepository:
		if props.Chart == "" {
			return nil, fmt.Errorf("helm-repository needs a chart")
		}
		if props.Repository != "" || props.Tag != "" || props.Ref != "" {
			return nil, fmt.Errorf("helm-repository takes chart and version")
		}
		t.Name = props.Chart
	case SourceTypeOCI:
		if props.Repository == "" {
			return nil, fmt.Errorf("oci needs a repository")
		}
		if props.Chart != "" || props.Ref != "" {
			return nil, fmt.Errorf("oci takes repository, and tag or version")
		}
		if props.Tag != "" && props.Version != "" {
			return nil, fmt.Errorf("oci follows one tag or a version range, not both")
		}
		t.Name, t.Tag = props.Repository, props.Tag
	case SourceTypeGit:
		if props.Chart != "" || props.Repository != "" || props.Tag != "" {
			return nil, fmt.Errorf("git takes ref, or a version range over its tags")
		}
		if props.Ref != "" && props.Version != "" {
			return nil, fmt.Errorf("git follows a branch or a version range over its tags, not both")
		}
		t.Ref = props.Ref
	}
	if props.Version != "" {
		if _, err := semver.NewConstraint(props.Version); err != nil {
			return nil, fmt.Errorf("version %q is not a semver range: %w", props.Version, err)
		}
	}
	src := &engine.PollSource{Kind: typ, Target: t}
	if props.Interval != nil {
		if props.Interval.Duration < MinPollInterval {
			return nil, fmt.Errorf("interval %s is below the minimum, %s", props.Interval.Duration, MinPollInterval)
		}
		src.Interval = props.Interval.Duration
	}
	return src, nil
}

// registryTarget is one thing to poll in a registry.
type registryTarget struct {
	Kind     string
	Registry string
	Name     string
	Version  string
	Tag      string
	Ref      string
	pollers  *Pollers
}

var _ engine.PollTarget = registryTarget{}

// Key is the registry and what is read from it, so every Application
// following one chart, tag or branch shares one poll.
func (t registryTarget) Key() string {
	return strings.Join([]string{t.Kind, t.Registry, t.Name, t.Version, t.Tag, t.Ref}, "|")
}

// Poll reads the registry. The result is allowed only to the namespaces the
// registry grants, as it stands at this poll.
func (t registryTarget) Poll(ctx context.Context) (engine.PollResult, error) {
	if t.pollers == nil || t.pollers.Registries == nil {
		return engine.PollResult{}, fmt.Errorf("registry sources are not available in this controller")
	}
	reg, err := t.pollers.Registries(ctx, t.Registry)
	if err != nil {
		return engine.PollResult{}, err
	}
	var res engine.PollResult
	switch t.Kind {
	case SourceTypeHelmRepository:
		res, err = t.pollChart(ctx, reg)
	case SourceTypeOCI:
		res, err = t.pollOCI(ctx, reg)
	case SourceTypeGit:
		res, err = t.pollGit(ctx, reg)
	default:
		err = fmt.Errorf("unknown registry source %s", t.Kind)
	}
	if err != nil {
		return engine.PollResult{}, err
	}
	res.Data["registry"] = t.Registry
	res.Allows = func(o engine.Owner) error { return reg.CheckUsableFrom(o.Namespace) }
	return res, nil
}

func (t registryTarget) pollChart(ctx context.Context, reg component.Registry) (engine.PollResult, error) {
	if reg.ChartRepositorySource() == nil {
		return engine.PollResult{}, fmt.Errorf("registry %q is not a Helm repository", reg.Name)
	}
	versions, err := component.ListChartRepositoryVersions(ctx, reg, t.Name)
	if err != nil {
		return engine.PollResult{}, err
	}
	v, err := highest(versions, t.Version)
	if err != nil {
		return engine.PollResult{}, fmt.Errorf("chart %s: %w", t.Name, err)
	}
	return engine.PollResult{State: v, Data: map[string]interface{}{"chart": t.Name, "version": v}}, nil
}

func (t registryTarget) pollOCI(ctx context.Context, reg component.Registry) (engine.PollResult, error) {
	oci := reg.OCIChartSource()
	if oci == nil {
		return engine.PollResult{}, fmt.Errorf("registry %q is not an OCI registry", reg.Name)
	}
	repoRef, host := component.OCIRepoRef(oci.URL, t.Name)
	plain := strings.HasPrefix(strings.ToLower(oci.URL), "http://")
	tag := t.Tag
	if tag == "" {
		tags, err := component.ListOCITagsWithTransport(repoRef, host, oci.Username, oci.Token, plain)
		if err != nil {
			return engine.PollResult{}, err
		}
		if tag, err = highest(tags, t.Version); err != nil {
			return engine.PollResult{}, fmt.Errorf("repository %s: %w", t.Name, err)
		}
	}
	digest, err := component.OCIManifestDigest(ctx, repoRef, host, oci.Username, oci.Token, tag, "", plain)
	if err != nil {
		return engine.PollResult{}, err
	}
	data := map[string]interface{}{"repository": t.Name, "tag": tag, "digest": digest}
	if t.Tag == "" {
		data["version"] = tag
	}
	return engine.PollResult{State: tag + "@" + digest, Data: data}, nil
}

// gitRemote is a registry's git URL with its branch split off, as an addon
// registry writes it (https://github.com/org/repo/tree/<branch>/<path>), and
// its credentials.
func gitRemote(reg component.Registry) (url, branch string, auth *githttp.BasicAuth, err error) {
	var token string
	switch {
	case reg.Git != nil:
		url, token = reg.Git.URL, reg.Git.Token
	case reg.Gitlab != nil:
		url, token = reg.Gitlab.URL, reg.Gitlab.Token
	case reg.Gitee != nil:
		url, token = reg.Gitee.URL, reg.Gitee.Token
	default:
		return "", "", nil, fmt.Errorf("registry %q is not a git registry", reg.Name)
	}
	if before, after, ok := strings.Cut(url, "/tree/"); ok {
		url = before
		branch, _, _ = strings.Cut(after, "/")
	}
	if token != "" {
		auth = &githttp.BasicAuth{Username: "x-access-token", Password: token}
	}
	return strings.TrimSuffix(url, "/") + ".git", branch, auth, nil
}

func (t registryTarget) pollGit(ctx context.Context, reg component.Registry) (engine.PollResult, error) {
	url, branch, auth, err := gitRemote(reg)
	if err != nil {
		return engine.PollResult{}, err
	}
	if strings.HasPrefix(url, "file://") || strings.HasPrefix(url, "/") {
		url = strings.TrimSuffix(url, ".git")
	}
	remote := git.NewRemote(memory.NewStorage(), &gitconfig.RemoteConfig{Name: "origin", URLs: []string{url}})
	opts := &git.ListOptions{}
	if auth != nil {
		opts.Auth = auth
	}
	refs, err := remote.ListContext(ctx, opts)
	if err != nil {
		return engine.PollResult{}, fmt.Errorf("listing %s: %w", reg.Name, err)
	}
	if t.Version != "" {
		tags := map[string]plumbing.Hash{}
		names := []string{}
		for _, r := range refs {
			if r.Name().IsTag() {
				n := r.Name().Short()
				tags[n] = r.Hash()
				names = append(names, n)
			}
		}
		tag, err := highest(names, t.Version)
		if err != nil {
			return engine.PollResult{}, fmt.Errorf("tags of %s: %w", reg.Name, err)
		}
		commit := tags[tag].String()
		return engine.PollResult{State: tag + "@" + commit,
			Data: map[string]interface{}{"tag": tag, "version": tag, "commit": commit}}, nil
	}
	ref := t.Ref
	if ref == "" {
		ref = branch
	}
	want := plumbing.HEAD
	if ref != "" {
		want = plumbing.NewBranchReferenceName(ref)
	}
	byName := map[plumbing.ReferenceName]*plumbing.Reference{}
	for _, r := range refs {
		byName[r.Name()] = r
	}
	r, ok := byName[want]
	for ok && r.Type() == plumbing.SymbolicReference {
		r, ok = byName[r.Target()]
	}
	if !ok {
		return engine.PollResult{}, fmt.Errorf("%s has no branch %q", reg.Name, ref)
	}
	if ref == "" {
		ref = strings.TrimPrefix(r.Name().String(), "refs/heads/")
	}
	return engine.PollResult{State: r.Hash().String(),
		Data: map[string]interface{}{"ref": ref, "commit": r.Hash().String()}}, nil
}

// highest is the highest semver version among names within constraint, or the
// highest of all when constraint is empty. A leading v is allowed.
func highest(names []string, constraint string) (string, error) {
	var c *semver.Constraints
	if constraint != "" {
		var err error
		if c, err = semver.NewConstraint(constraint); err != nil {
			return "", err
		}
	}
	type cand struct {
		name string
		v    *semver.Version
	}
	var found []cand
	for _, n := range names {
		v, err := semver.NewVersion(n)
		if err != nil || (c != nil && !c.Check(v)) {
			continue
		}
		found = append(found, cand{n, v})
	}
	if len(found) == 0 {
		if constraint == "" {
			return "", fmt.Errorf("no semver versions")
		}
		return "", fmt.Errorf("no version within %s", constraint)
	}
	sort.Slice(found, func(i, j int) bool { return found[i].v.GreaterThan(found[j].v) })
	return found[0].name, nil
}

// ObservedFields is what each registry source records in
// status.triggers[].observed, and so what triggers.<name> may read.
var ObservedFields = map[string][]string{
	SourceTypeHelmRepository: {"chart", "version"},
	SourceTypeOCI:            {"repository", "tag", "digest", "version"},
	SourceTypeGit:            {"ref", "tag", "version", "commit"},
}

// ReadsIn returns the paths of every read of one root in the blobs.
type ReadsIn func(root string, blobs ...*runtime.RawExtension) ([][]string, error)

// ValidateReads checks every triggers.<name>.<field> read in app: in its
// components and traits, sources, policies and workflow steps. Each names a
// trigger of app with a registry source, and a field that source records.
func ValidateReads(app *v1beta1.Application, readsIn ReadsIn) field.ErrorList {
	types := map[string]string{}
	for _, t := range app.Spec.Triggers {
		types[t.Name] = t.Source.Type
	}
	var errs field.ErrorList
	check := func(p *field.Path, blobs ...*runtime.RawExtension) {
		reads, err := readsIn("triggers", blobs...)
		if err != nil {
			return // reported by the expression checks
		}
		for _, path := range reads {
			if e := checkRead(types, path); e != "" {
				errs = append(errs, field.Invalid(p, "triggers."+strings.Join(path, "."), e))
			}
		}
	}
	for i, c := range app.Spec.Components {
		blobs := []*runtime.RawExtension{c.Properties}
		for _, tr := range c.Traits {
			blobs = append(blobs, tr.Properties)
		}
		check(field.NewPath("spec", "components").Index(i), blobs...)
	}
	for i, src := range app.Spec.Sources {
		check(field.NewPath("spec", "sources").Index(i), src.Properties)
	}
	for i, pol := range app.Spec.Policies {
		check(field.NewPath("spec", "policies").Index(i), pol.Properties)
	}
	if app.Spec.Workflow != nil {
		for i, step := range app.Spec.Workflow.Steps {
			blobs := []*runtime.RawExtension{step.Properties}
			for _, sub := range step.SubSteps {
				blobs = append(blobs, sub.Properties)
			}
			check(field.NewPath("spec", "workflow", "steps").Index(i), blobs...)
		}
	}
	return errs
}

func checkRead(types map[string]string, path []string) string {
	if len(path) < 2 {
		return "read a field of one trigger, such as triggers.<name>.version"
	}
	typ, ok := types[path[0]]
	if !ok {
		return fmt.Sprintf("the application has no trigger named %q", path[0])
	}
	fields, ok := ObservedFields[typ]
	if !ok {
		return fmt.Sprintf("trigger %q has a %s source, which records nothing to read; only helm-repository, oci and git sources do", path[0], typ)
	}
	if !slices.Contains(fields, path[1]) {
		return fmt.Sprintf("a %s trigger records %s", typ, strings.Join(fields, ", "))
	}
	return ""
}
