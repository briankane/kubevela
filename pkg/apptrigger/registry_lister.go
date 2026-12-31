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
	"errors"
	"fmt"
	"strings"

	"github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/storage/memory"

	"github.com/oam-dev/kubevela/pkg/addon"
	cuexregistry "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/registry"
	"github.com/oam-dev/kubevela/pkg/registry/component"
)

// Registries looks a registry up by name.
type Registries func(ctx context.Context, name string) (component.Registry, error)

// RegistryLister lists registries for vela/registry's listing calls, refusing
// one not granted to the calling namespace.
type RegistryLister struct {
	Registries Registries
	// Crates lists a crate's versions in a registry, by the registry's name,
	// as the crate service does.
	Crates func(ctx context.Context, registry, crate string) ([]string, error)
}

var _ cuexregistry.Lister = RegistryLister{}

func (l RegistryLister) get(ctx context.Context, namespace, name string) (component.Registry, error) {
	if name == "" {
		return component.Registry{}, fmt.Errorf("name a registry, as vela addon registry list shows them")
	}
	reg, err := l.Registries(ctx, name)
	if err != nil {
		return component.Registry{}, err
	}
	if err := reg.CheckUsableFrom(namespace); err != nil {
		return component.Registry{}, err
	}
	return reg, nil
}

// CrateVersions lists a crate's published versions.
func (l RegistryLister) CrateVersions(ctx context.Context, namespace, registry, crate string) ([]string, error) {
	if crate == "" {
		return nil, fmt.Errorf("name a crate")
	}
	if _, err := l.get(ctx, namespace, registry); err != nil {
		return nil, err
	}
	if l.Crates == nil {
		return nil, fmt.Errorf("crate versions cannot be listed here")
	}
	return l.Crates(ctx, registry, crate)
}

// AddonVersions lists an addon's versions in a versioned addon registry.
func (l RegistryLister) AddonVersions(ctx context.Context, namespace, registry, name string) ([]string, error) {
	if name == "" {
		return nil, fmt.Errorf("name an addon")
	}
	reg, err := l.get(ctx, namespace, registry)
	if err != nil {
		return nil, err
	}
	if !addon.IsVersionRegistry(reg) {
		return nil, fmt.Errorf("registry %q keeps one version of each addon; an addon trigger needs a Helm repository or OCI registry", registry)
	}
	vr, err := addon.ToVersionedRegistry(reg)
	if err != nil {
		return nil, err
	}
	charts, err := vr.GetAddonAvailableVersion(name)
	if err != nil {
		return nil, fmt.Errorf("registry %q: addon %s: %w", registry, name, err)
	}
	versions := make([]string, 0, len(charts))
	for _, c := range charts {
		versions = append(versions, c.Version)
	}
	return versions, nil
}

// ChartVersions lists a chart's versions in a Helm repository registry.
func (l RegistryLister) ChartVersions(ctx context.Context, namespace, registry, chart string) ([]string, error) {
	reg, err := l.get(ctx, namespace, registry)
	if err != nil {
		return nil, err
	}
	if reg.ChartRepositorySource() == nil {
		return nil, fmt.Errorf("registry %q is not a Helm repository", registry)
	}
	return component.ListChartRepositoryVersions(ctx, reg, chart)
}

func (l RegistryLister) oci(ctx context.Context, namespace, registry, repository string) (oci *component.HelmSource, repoRef, host string, plain bool, err error) {
	reg, err := l.get(ctx, namespace, registry)
	if err != nil {
		return nil, "", "", false, err
	}
	if oci = reg.OCIChartSource(); oci == nil {
		return nil, "", "", false, fmt.Errorf("registry %q is not an OCI registry", registry)
	}
	repoRef, host = component.OCIRepoRef(oci.URL, repository)
	return oci, repoRef, host, strings.HasPrefix(strings.ToLower(oci.URL), "http://"), nil
}

// Tags lists a repository's tags in an OCI registry.
func (l RegistryLister) Tags(ctx context.Context, namespace, registry, repository string) ([]string, error) {
	oci, repoRef, host, plain, err := l.oci(ctx, namespace, registry, repository)
	if err != nil {
		return nil, err
	}
	// Through the registry's rate-limit hold and call timeout, as every other OCI call is.
	if plain {
		return component.ListOCITagsWithPlainHTTP(ctx, repoRef, host, oci.Username, oci.Token)
	}
	return component.ListOCITags(ctx, repoRef, host, oci.Username, oci.Token)
}

// Digest reads a tag's manifest digest in an OCI registry.
func (l RegistryLister) Digest(ctx context.Context, namespace, registry, repository, tag string) (string, error) {
	oci, repoRef, host, plain, err := l.oci(ctx, namespace, registry, repository)
	if err != nil {
		return "", err
	}
	return component.OCIManifestDigest(ctx, repoRef, host, oci.Username, oci.Token, tag, "", plain)
}

// Refs lists a git registry's branches and tags, each with the commit it names.
func (l RegistryLister) Refs(ctx context.Context, namespace, registry string) (cuexregistry.Refs, error) {
	reg, err := l.get(ctx, namespace, registry)
	if err != nil {
		return cuexregistry.Refs{}, err
	}
	url, branch, auth, err := gitRemote(reg)
	if err != nil {
		return cuexregistry.Refs{}, err
	}
	if strings.HasPrefix(url, "file://") || strings.HasPrefix(url, "/") {
		url = strings.TrimSuffix(url, ".git")
	}
	remote := git.NewRemote(memory.NewStorage(), &gitconfig.RemoteConfig{Name: "origin", URLs: []string{url}})
	// Peeled, so an annotated tag also lists the commit it names, as <tag>^{}.
	opts := &git.ListOptions{PeelingOption: git.AppendPeeled}
	if auth != nil {
		opts.Auth = auth
	}
	refs, err := remote.ListContext(ctx, opts)
	if err != nil {
		return cuexregistry.Refs{}, fmt.Errorf("listing %s: %w", registry, err)
	}
	out := cuexregistry.Refs{Branch: branch, Branches: map[string]string{}, Tags: map[string]string{}}
	var head *plumbing.Reference
	peeled := map[string]string{}
	for _, r := range refs {
		switch {
		case r.Name().IsBranch():
			out.Branches[r.Name().Short()] = r.Hash().String()
		case r.Name().IsTag():
			if base, ok := strings.CutSuffix(r.Name().Short(), "^{}"); ok {
				peeled[base] = r.Hash().String()
				continue
			}
			out.Tags[r.Name().Short()] = r.Hash().String()
		case r.Name() == plumbing.HEAD:
			head = r
		}
	}
	// A tag maps to the commit it names, not to an annotated tag's own object.
	for name, commit := range peeled {
		out.Tags[name] = commit
	}
	if out.Branch == "" && head != nil {
		if head.Type() == plumbing.SymbolicReference {
			out.Branch = head.Target().Short()
		} else {
			for name, commit := range out.Branches {
				if commit == head.Hash().String() {
					out.Branch = name
					break
				}
			}
		}
	}
	return out, nil
}

// pathDepth is how many commits of a branch PathCommit reads.
const pathDepth = 100

// PathCommit finds the newest commit on a branch that changed path, following
// first parents from the tip, within the last pathDepth commits.
func (l RegistryLister) PathCommit(ctx context.Context, namespace, registry, ref, path string) (cuexregistry.PathCommitResult, error) {
	path = strings.Trim(path, "/")
	if path == "" || strings.Contains(path, "..") {
		return cuexregistry.PathCommitResult{}, fmt.Errorf("path %q is not a path in the repository", path)
	}
	reg, err := l.get(ctx, namespace, registry)
	if err != nil {
		return cuexregistry.PathCommitResult{}, err
	}
	url, _, auth, err := gitRemote(reg)
	if err != nil {
		return cuexregistry.PathCommitResult{}, err
	}
	if strings.HasPrefix(url, "file://") || strings.HasPrefix(url, "/") {
		url = strings.TrimSuffix(url, ".git")
	}
	opts := &git.CloneOptions{URL: url, ReferenceName: plumbing.NewBranchReferenceName(ref), SingleBranch: true,
		Depth: pathDepth, NoCheckout: true, Tags: git.NoTags}
	if auth != nil {
		opts.Auth = auth
	}
	repo, err := git.CloneContext(ctx, memory.NewStorage(), nil, opts)
	if err != nil {
		return cuexregistry.PathCommitResult{}, fmt.Errorf("reading %s branch %s: %w", registry, ref, err)
	}
	head, err := repo.Head()
	if err != nil {
		return cuexregistry.PathCommitResult{}, err
	}
	cur, err := repo.CommitObject(head.Hash())
	if err != nil {
		return cuexregistry.PathCommitResult{}, err
	}
	tip, ok := pathObject(cur, path)
	if !ok {
		return cuexregistry.PathCommitResult{}, fmt.Errorf("%s has no path %s on branch %s", registry, path, ref)
	}
	out := cuexregistry.PathCommitResult{Tree: tip.String()}
	h := tip
	for {
		if cur.NumParents() == 0 {
			out.Commit = cur.Hash.String()
			return out, nil
		}
		parent, err := cur.Parent(0)
		if errors.Is(err, plumbing.ErrObjectNotFound) {
			// The shallow edge: the path has not changed within the commits read.
			return out, nil
		}
		if err != nil {
			return cuexregistry.PathCommitResult{}, err
		}
		if ph, ok := pathObject(parent, path); !ok || ph != h {
			out.Commit = cur.Hash.String()
			return out, nil
		}
		cur = parent
	}
}

// pathObject is path's object in c's tree.
func pathObject(c *object.Commit, path string) (plumbing.Hash, bool) {
	tree, err := c.Tree()
	if err != nil {
		return plumbing.ZeroHash, false
	}
	e, err := tree.FindEntry(path)
	if err != nil {
		return plumbing.ZeroHash, false
	}
	return e.Hash, true
}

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
