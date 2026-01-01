package registry

// #ReadFile fetches a single file from a named addon registry.
//
// The registry is looked up in the cluster's registry ConfigMap, so a
// SourceDefinition names a registry the platform has already configured rather
// than carrying a URL and a token of its own. Whatever auth that registry was
// registered with is what the read uses.
#ReadFile: {
	#do:       "read-file"
	#provider: "registry"

	// +usage=The params of this action
	$params: {
		// +usage=Name of a registry configured in this cluster, as listed by `vela registry ls`
		registry: string
		// +usage=Path of the file within the registry, relative to the registry's own root path
		path: string
		// +usage=Branch, tag or commit to read at. Defaults to whatever the registry's URL pinned.
		ref?: string
	}

	// +usage=The file's contents
	$returns?: {
		// +usage=The file contents, verbatim. Empty when found is false.
		content: string
		// +usage=Whether the registry had the file. A missing file is reported here rather than as an error, so an optional file can be read and fallen back on.
		found: bool
		...
	}
	...
}

// #MustReadFile reads a file that has to be there.
//
// #ReadFile hands a missing file back as found: false, which is what an
// optional override wants. A required file wants the opposite - noticing at
// resolution time rather than rendering an empty value that looks like data -
// so this asserts found and lets the unification fail if the file is absent.
#MustReadFile: {
	$params: {
		registry: string
		path:     string
		ref?:     string
	}

	// Bound through a let: writing {$params: $params} would make the inner
	// $params refer to the field being defined, not to this one, and the read
	// would go out with the abstract schema instead of the caller's values.
	let call = $params

	_read: #ReadFile & {$params: call}

	// Fails the evaluation if the file was not found. The reason is carried
	// inside the conflict because CUE has no custom error construct, and a bare
	// "conflicting values false and true" says nothing about which file.
	_found: true & [
		if _read.$returns.found {true},
		"required file \"\(call.path)\" is not in registry \"\(call.registry)\"",
	][0]

	$returns: {
		content: _read.$returns.content
		found:   true
	}
}

// #ChartVersions lists a chart's versions in a Helm repository registry.
//
// Like the other listings below it reads a registry as the namespace it is
// called for sees it: a registry not granted to that namespace is refused, and
// a call with no namespace (outside a trigger) is too.
#ChartVersions: {
	#do:       "chart-versions"
	#provider: "registry"
	$params: {
		// +usage=Name of a Helm repository registry
		registry: string
		// +usage=The chart
		chart: string
	}
	$returns?: {
		versions: [...string]
	}
}

// #Tags lists a repository's tags in an OCI registry.
#Tags: {
	#do:       "tags"
	#provider: "registry"
	$params: {
		// +usage=Name of an OCI registry
		registry: string
		// +usage=The repository within it
		repository: string
	}
	$returns?: {
		tags: [...string]
	}
}

// #Digest is the manifest digest of one tag in an OCI registry.
#Digest: {
	#do:       "digest"
	#provider: "registry"
	$params: {
		// +usage=Name of an OCI registry
		registry: string
		// +usage=The repository within it
		repository: string
		// +usage=The tag
		tag: string
	}
	$returns?: {
		digest: string
	}
}

// #Refs lists a git registry's branches and tags, each to its commit.
#Refs: {
	#do:       "refs"
	#provider: "registry"
	$params: {
		// +usage=Name of a git registry
		registry: string
	}
	$returns?: {
		// +usage=The branch the registry's URL names, or else the remote's default
		branch: string
		branches: [string]: string
		tags: [string]:     string
	}
}

// #CrateVersions lists a crate's published versions in a crate or addon
// registry, as vela crate publish tags them.
#CrateVersions: {
	#do:       "crate-versions"
	#provider: "registry"
	$params: {
		// +usage=Name of the registry
		registry: string
		// +usage=The crate
		crate: string
	}
	$returns?: {
		versions: [...string]
	}
}

// #AddonVersions lists an addon's versions in a versioned addon registry
// (a Helm repository or OCI one). A git registry keeps one version of each
// addon, and is refused.
#AddonVersions: {
	#do:       "addon-versions"
	#provider: "registry"
	$params: {
		// +usage=Name of the addon registry
		registry: string
		// +usage=The addon
		addon: string
	}
	$returns?: {
		versions: [...string]
	}
}

// #PathCommit finds the newest commit on a git registry's branch that changed
// a path, reading the last 100 commits of the branch.
#PathCommit: {
	#do:       "path-commit"
	#provider: "registry"
	$params: {
		// +usage=Name of a git registry
		registry: string
		// +usage=The branch
		ref: string
		// +usage=A file or directory in the repository, such as deploy/prod
		path: string
	}
	$returns?: {
		// +usage=The newest commit that changed the path; empty if none within the commits read
		commit: string
		// +usage=The path's git object at the branch's tip
		tree: string
	}
}
