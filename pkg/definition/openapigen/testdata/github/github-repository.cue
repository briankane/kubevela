import (
	"encoding/json"
	"net"
	"vela/composition"
	"vela/config"
	"vela/http"
)

"github-repository": {
	type:        "component"
	description: "A GitHub repository in an organization."
	annotations: {
		"composition.oam.dev/api":            "github"
		"composition.oam.dev/generated-from": "GitHub v3 REST API 1.1.4 (repos/create-in-org, repos/get, repos/update, repos/delete)"
	}
	attributes: workload: type: "autodetects.core.oam.dev"
}

template: {
	parameter: {
		// +usage=Name of the Config in this namespace holding the API credential, and optionally a baseURL
		credentials: string
		// +usage=The organization name. The name is not case sensitive.
		org: string
		// +usage=Either `true` to allow auto-merge on pull requests, or `false` to disallow auto-merge. Defaults to false.
		allow_auto_merge?: bool
		// +usage=Either `true` to allow merging pull requests with a merge commit, or `false` to prevent merging pull requests with merge commits. Defaults to true.
		allow_merge_commit?: bool
		// +usage=Either `true` to allow rebase-merging pull requests, or `false` to prevent rebase-merging. Defaults to true.
		allow_rebase_merge?: bool
		// +usage=Either `true` to allow squash-merging pull requests, or `false` to prevent squash-merging. Defaults to true.
		allow_squash_merge?: bool
		// +usage=Pass `true` to create an initial commit with empty README. Defaults to false. Only used when the resource is created.
		auto_init?: bool
		// +usage=The custom properties for the new repository. The keys are the custom property names, and the values are the corresponding custom property values. Only used when the resource is created.
		custom_properties?: {...}
		// +usage=Either `true` to allow automatically deleting head branches when pull requests are merged, or `false` to prevent automatic deletion. **The authenticated user must be an organization owner to set this property to `true`.**. Defaults to false.
		delete_branch_on_merge?: bool
		// +usage=A short description of the repository.
		description?: string
		// +usage=Desired language or platform [.gitignore template](https://github.com/github/gitignore) to apply. Use the name of the template without the extension. For example, "Haskell". Only used when the resource is created.
		gitignore_template?: string
		// +usage=Whether downloads are enabled. Defaults to true. Only used when the resource is created.
		has_downloads?: bool
		// +usage=Either `true` to enable issues for this repository or `false` to disable them. Defaults to true.
		has_issues?: bool
		// +usage=Either `true` to enable projects for this repository or `false` to disable them. **Note:** If you're creating a repository in an organization that has disabled repository projects, the default is `false`, and if you pass `true`, the API... Defaults to true.
		has_projects?: bool
		// +usage=Either `true` to enable the wiki for this repository or `false` to disable it. Defaults to true.
		has_wiki?: bool
		// +usage=The hash algorithm to be used for this repository. This value cannot be changed after repository creation. Only used when the resource is created.
		hash_algorithm?: "sha1" | "sha256"
		// +usage=A URL with more information about the repository.
		homepage?: string
		// +usage=Either `true` to make this repo available as a template repository or `false` to prevent it. Defaults to false.
		is_template?: bool
		// +usage=Choose an [open source license template](https://choosealicense.com/) that best suits your needs, and then use the [license keyword](https://docs.github.com/articles/licensing-a-repository/#searching-github-by-license-type) as the... Only used when the resource is created.
		license_template?: string
		// +usage=The default value for a merge commit message.
		merge_commit_message?: "PR_BODY" | "PR_TITLE" | "BLANK"
		// +usage=Required when using `merge_commit_message`.
		merge_commit_title?: "PR_TITLE" | "MERGE_MESSAGE"
		// +usage=The name of the repository.
		name: string
		// +usage=Whether the repository is private. Defaults to false.
		private?: bool
		// +usage=The default value for a squash merge commit message:
		squash_merge_commit_message?: "PR_BODY" | "COMMIT_MESSAGES" | "BLANK"
		// +usage=Required when using `squash_merge_commit_message`.
		squash_merge_commit_title?: "PR_TITLE" | "COMMIT_OR_PR_TITLE"
		// +usage=The id of the team that will be granted access to this repository. This is only valid when creating a repository in an organization. Only used when the resource is created.
		team_id?: int
		// +usage=Either `true` to allow squash-merge commits to use pull request title, or `false` to use commit message. **This property is closing down. Please use `squash_merge_commit_title` instead.**. Defaults to false.
		use_squash_pr_title_as_default?: bool
		// +usage=The visibility of the repository.
		visibility?: "public" | "private"
		// +usage=Either `true` to allow private forks, or `false` to prevent private forks. Defaults to false. Set by an update after the resource is created.
		allow_forking?: bool
		// +usage=Either `true` to always allow a pull request head branch that is behind its base branch to be updated even if it is not required to be up to date before merging, or false otherwise. Defaults to false. Set by an update after the resource is created.
		allow_update_branch?: bool
		// +usage=Whether to archive this repository. `false` will unarchive a previously archived repository. Defaults to false. Set by an update after the resource is created.
		archived?: bool
		// +usage=Updates the default branch for this repository. Set by an update after the resource is created.
		default_branch?: string
		// +usage=Either `true` to allow pull requests for this repository or `false` to prevent pull requests. Defaults to true. Set by an update after the resource is created.
		has_pull_requests?: bool
		// +usage=The policy that controls who can create pull requests for this repository: `all` or `collaborators_only`. Set by an update after the resource is created.
		pull_request_creation_policy?: "all" | "collaborators_only"
		// +usage=Specify which security and analysis features to enable or disable for the repository. Set by an update after the resource is created.
		security_and_analysis?: {
			// +usage=Use the `status` property to enable or disable GitHub Advanced Security for this repository. For more information, see "[About GitHub Advanced...
			advanced_security?: {
				// +usage=Can be `enabled` or `disabled`.
				status?: string
			}
			// +usage=Use the `status` property to enable or disable GitHub Code Security for this repository.
			code_security?: {
				// +usage=Can be `enabled` or `disabled`.
				status?: string
			}
			// +usage=Use the `status` property to enable or disable secret scanning for this repository. For more information, see "[About secret scanning](/code-security/secret-security/about-secret-scanning)."
			secret_scanning?: {
				// +usage=Can be `enabled` or `disabled`.
				status?: string
			}
			// +usage=Use the `status` property to enable or disable secret scanning AI detection for this repository. For more information, see "[Responsible detection of generic secrets with...
			secret_scanning_ai_detection?: {
				// +usage=Can be `enabled` or `disabled`.
				status?: string
			}
			// +usage=Use the `status` property to enable or disable secret scanning delegated alert dismissal for this repository.
			secret_scanning_delegated_alert_dismissal?: {
				// +usage=Can be `enabled` or `disabled`.
				status?: string
			}
			// +usage=Use the `status` property to enable or disable secret scanning delegated bypass for this repository.
			secret_scanning_delegated_bypass?: {
				// +usage=Can be `enabled` or `disabled`.
				status?: string
			}
			// +usage=Feature options for secret scanning delegated bypass. This object is only honored when `security_and_analysis.secret_scanning_delegated_bypass.status` is set to `enabled`. You can send this object in the same request as...
			secret_scanning_delegated_bypass_options?: {
				// +usage=The bypass reviewers for secret scanning delegated bypass. If you omit this field, the existing set of reviewers is unchanged.
				reviewers?: [...{
					// +usage=The bypass mode for the reviewer. Defaults to "ALWAYS".
					mode?: "ALWAYS" | "EXEMPT"
					// +usage=The ID of the team or role selected as a bypass reviewer
					reviewer_id: int
					// +usage=The type of the bypass reviewer
					reviewer_type: "TEAM" | "ROLE"
				}]
			}
			// +usage=Use the `status` property to enable or disable secret scanning non-provider patterns for this repository. For more information, see "[Supported secret scanning...
			secret_scanning_non_provider_patterns?: {
				// +usage=Can be `enabled` or `disabled`.
				status?: string
			}
			// +usage=Use the `status` property to enable or disable secret scanning push protection for this repository. For more information, see "[Protecting pushes with secret scanning](/code-security/secret-scanning/protecting-pushes-with-secret-scanning)."
			secret_scanning_push_protection?: {
				// +usage=Can be `enabled` or `disabled`.
				status?: string
			}
		}
		// +usage=Either `true` to require contributors to sign off on web-based commits, or `false` to not require contributors to sign off on web-based commits. Defaults to false. Set by an update after the resource is created.
		web_commit_signoff_required?: bool
	}

	_api: {
		_cred: config.#ReadConfig & {$params: {name: parameter.credentials, namespace: context.namespace}}
		// A baseURL in the Config points the definition at another server, such
		// as a self-hosted install of the same API.
		base: *"https://api.github.com" | string
		if _cred.$returns.config.baseURL != _|_ {
			base: _cred.$returns.config.baseURL
		}
		header: {
			Accept:                 "application/vnd.github+json"
			Authorization:          "Bearer \(_cred.$returns.config["token"])"
			"Content-Type":         "application/json"
			"X-GitHub-Api-Version": "2022-11-28"
		}
	}

	_kind: "github-repository"
	_recorded: [for r in context.records if r.kind == _kind {r.id}]
	_lookup: {
		owner: parameter.org
		repo:  parameter.name
	}
	_id: [for i in _recorded {i}, _lookup][0]
	_known: true

	_createBody: {
		if parameter.allow_auto_merge != _|_ {allow_auto_merge: parameter.allow_auto_merge}
		if parameter.allow_merge_commit != _|_ {allow_merge_commit: parameter.allow_merge_commit}
		if parameter.allow_rebase_merge != _|_ {allow_rebase_merge: parameter.allow_rebase_merge}
		if parameter.allow_squash_merge != _|_ {allow_squash_merge: parameter.allow_squash_merge}
		if parameter.auto_init != _|_ {auto_init: parameter.auto_init}
		if parameter.custom_properties != _|_ {custom_properties: parameter.custom_properties}
		if parameter.delete_branch_on_merge != _|_ {delete_branch_on_merge: parameter.delete_branch_on_merge}
		if parameter.description != _|_ {description: parameter.description}
		if parameter.gitignore_template != _|_ {gitignore_template: parameter.gitignore_template}
		if parameter.has_downloads != _|_ {has_downloads: parameter.has_downloads}
		if parameter.has_issues != _|_ {has_issues: parameter.has_issues}
		if parameter.has_projects != _|_ {has_projects: parameter.has_projects}
		if parameter.has_wiki != _|_ {has_wiki: parameter.has_wiki}
		if parameter.hash_algorithm != _|_ {hash_algorithm: parameter.hash_algorithm}
		if parameter.homepage != _|_ {homepage: parameter.homepage}
		if parameter.is_template != _|_ {is_template: parameter.is_template}
		if parameter.license_template != _|_ {license_template: parameter.license_template}
		if parameter.merge_commit_message != _|_ {merge_commit_message: parameter.merge_commit_message}
		if parameter.merge_commit_title != _|_ {merge_commit_title: parameter.merge_commit_title}
		if parameter.name != _|_ {name: parameter.name}
		if parameter.private != _|_ {private: parameter.private}
		if parameter.squash_merge_commit_message != _|_ {squash_merge_commit_message: parameter.squash_merge_commit_message}
		if parameter.squash_merge_commit_title != _|_ {squash_merge_commit_title: parameter.squash_merge_commit_title}
		if parameter.team_id != _|_ {team_id: parameter.team_id}
		if parameter.use_squash_pr_title_as_default != _|_ {use_squash_pr_title_as_default: parameter.use_squash_pr_title_as_default}
		if parameter.visibility != _|_ {visibility: parameter.visibility}
	}

	_desired: {
		if parameter.allow_auto_merge != _|_ {allow_auto_merge: parameter.allow_auto_merge}
		if parameter.allow_forking != _|_ {allow_forking: parameter.allow_forking}
		if parameter.allow_merge_commit != _|_ {allow_merge_commit: parameter.allow_merge_commit}
		if parameter.allow_rebase_merge != _|_ {allow_rebase_merge: parameter.allow_rebase_merge}
		if parameter.allow_squash_merge != _|_ {allow_squash_merge: parameter.allow_squash_merge}
		if parameter.allow_update_branch != _|_ {allow_update_branch: parameter.allow_update_branch}
		if parameter.archived != _|_ {archived: parameter.archived}
		if parameter.default_branch != _|_ {default_branch: parameter.default_branch}
		if parameter.delete_branch_on_merge != _|_ {delete_branch_on_merge: parameter.delete_branch_on_merge}
		if parameter.description != _|_ {description: parameter.description}
		if parameter.has_issues != _|_ {has_issues: parameter.has_issues}
		if parameter.has_projects != _|_ {has_projects: parameter.has_projects}
		if parameter.has_pull_requests != _|_ {has_pull_requests: parameter.has_pull_requests}
		if parameter.has_wiki != _|_ {has_wiki: parameter.has_wiki}
		if parameter.homepage != _|_ {homepage: parameter.homepage}
		if parameter.is_template != _|_ {is_template: parameter.is_template}
		if parameter.merge_commit_message != _|_ {merge_commit_message: parameter.merge_commit_message}
		if parameter.merge_commit_title != _|_ {merge_commit_title: parameter.merge_commit_title}
		if parameter.name != _|_ {name: parameter.name}
		if parameter.private != _|_ {private: parameter.private}
		if parameter.pull_request_creation_policy != _|_ {pull_request_creation_policy: parameter.pull_request_creation_policy}
		if parameter.security_and_analysis != _|_ {security_and_analysis: parameter.security_and_analysis}
		if parameter.squash_merge_commit_message != _|_ {squash_merge_commit_message: parameter.squash_merge_commit_message}
		if parameter.squash_merge_commit_title != _|_ {squash_merge_commit_title: parameter.squash_merge_commit_title}
		if parameter.use_squash_pr_title_as_default != _|_ {use_squash_pr_title_as_default: parameter.use_squash_pr_title_as_default}
		if parameter.visibility != _|_ {visibility: parameter.visibility}
		if parameter.web_commit_signoff_required != _|_ {web_commit_signoff_required: parameter.web_commit_signoff_required}
	}

	_get: {
		url: "\(_api.base)/repos/\(net.PathEscape(_id.owner))/\(net.PathEscape(_id.repo))"
		request: header: _api.header
	}

	// Each call is a field that is always there, holding the call only when it
	// should run, so the fields after it can refer to it either way.

	// #apply converges the resource: find it, create it when missing, then
	// update what differs from the parameters.
	#apply: {
		current: {if _known {http.#Get & {$params: _get}}}
		_status: [if _known {current.$returns.statusCode}, 404][0]
		created: {if _status == 404 {http.#Do & {$params: {
			method: "POST"
			url:    "\(_api.base)/orgs/\(net.PathEscape(parameter.org))/repos"
			request: {header: _api.header, body: json.Marshal(_createBody)}
		}}}}
		_ok: [if _status == 404 {created.$returns.statusCode == 201}, _status == 200][0]
		_live: [
			if _ok if _status == 404 {json.Unmarshal(created.$returns.body)},
			if _ok if _status == 200 {json.Unmarshal(current.$returns.body)},
			{},
		][0]
		diff: {if _ok {composition.#Diff & {$params: {desired: _desired, live: _live}}}}
		_changed: [if _ok {len(diff.$returns.fields) > 0}, false][0]
		updated: {if _changed {http.#Do & {$params: {
			method: "PATCH"
			url:    "\(_api.base)/repos/\(net.PathEscape(_id.owner))/\(net.PathEscape(_id.repo))"
			request: {header: _api.header, body: json.Marshal(_desired)}
		}}}}
		_updatedOK: [if _changed {updated.$returns.statusCode < 300}, true][0]
		_state: [if _changed if _updatedOK {json.Unmarshal(updated.$returns.body)}, _live][0]

		outputs: {if _ok {
			if _state.clone_url != _|_ {cloneURL: _state.clone_url}
			if _state.default_branch != _|_ {defaultBranch: _state.default_branch}
			if _state.full_name != _|_ {fullName: _state.full_name}
			if _state.id != _|_ {id: _state.id}
			if _state.html_url != _|_ {url: _state.html_url}
		}}
		record: {if _ok if _updatedOK {composition.#Record & {$params: {
			kind: _kind
			id: {
				owner: _state.owner.login
				repo:  _state.name
			}
			fields: outputs
		}}}}
		errs: [
			if _status != 200 && _status != 404 {"GET \(_get.url) returned \(_status)"},
			if _status == 404 if !_ok {"POST \(created.$params.url) returned \(created.$returns.statusCode): \(created.$returns.body)"},
			if !_updatedOK {"PATCH \(updated.$params.url) returned \(updated.$returns.statusCode): \(updated.$returns.body)"},
		]
	}

	// #read observes only: whether the resource exists and which parameters
	// it no longer matches.
	#read: {
		current: {if _known {http.#Get & {$params: _get}}}
		exists: [if _known {current.$returns.statusCode == 200}, false][0]
		diff: {if exists {composition.#Diff & {$params: {desired: _desired, live: json.Unmarshal(current.$returns.body)}}}}
		drift: [if exists {diff.$returns.fields}, []][0]
	}

	// #delete removes what was recorded; something never recorded is not ours.
	#delete: {
		removed: {if len(_recorded) > 0 {http.#Delete & {$params: {
			url: "\(_api.base)/repos/\(net.PathEscape(_id.owner))/\(net.PathEscape(_id.repo))"
			request: header: _api.header
		}}}}
		errs: [
			if len(_recorded) > 0 if removed.$returns.statusCode >= 300 && removed.$returns.statusCode != 404 {"DELETE \(removed.$params.url) returned \(removed.$returns.statusCode)"},
		]
	}
}
