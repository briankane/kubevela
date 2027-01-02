package repos

import (
	"encoding/json"
	"net"
	"strings"
)

// #Client is where and as whom a function calls: credentials names the Config
// the http provider applies, or the caller sets a credential header; base
// defaults to the document's server.
#Client: {
	base:         *"https://api.github.com" | string
	credentials?: string
	header: {
		Accept:                 *"application/vnd.github+json" | string
		"Content-Type":         *"application/json" | string
		"X-GitHub-Api-Version": *"2022-11-28" | string
		[string]:               string
	}
}

// #Call is what every function shares: the call to the http provider and its
// decoded answer.
#Call: {
	#do:       "do"
	#provider: "http"
	client:    #Client
	$params: {
		method: string
		url:    string
		request: {
			header: client.header
			body?:  string
			if client.credentials != _|_ {
				auth: config: client.credentials
			}
		}
		...
	}
	$returns: {
		statusCode?: int
		body?:       string
		header?: [string]: [...string]
		...
	}
	// status is the answer's status code.
	status: $returns.statusCode
	// response is the answer's body decoded, null when it has none or it is
	// not JSON.
	response: [if $returns.body != _|_ if json.Valid($returns.body) {json.Unmarshal($returns.body)}, null][0]
	// notJSON is set when the server answered a success with a body that is
	// not JSON, as a web page answers a baseURL that misses the API.
	notJSON: [if $returns.body != _|_ if status < 300 if $returns.body != "" {!json.Valid($returns.body)}, false][0]
	// reason is what the server said when it refused, or when its answer was
	// not JSON, cut to 300 characters; there only when it said something.
	_said: [if $returns.body != _|_ if status >= 300 || notJSON {strings.TrimSpace($returns.body)}, ""][0]
	if _said != "" {
		reason: [
			if len(strings.Runes(_said)) > 300 {strings.SliceRunes(_said, 0, 300) + "..."},
			_said,
		][0]
	}
	...
}

// #ReposCreateInOrg: Create an organization repository
// POST /orgs/{org}/repos
#ReposCreateInOrg: #Call & {
	client: _
	path: {
		// +usage=The organization name. The name is not case sensitive.
		org: string
	}
	body: {
		// +usage=Either `true` to allow auto-merge on pull requests, or `false` to disallow auto-merge. Defaults to false.
		allow_auto_merge?: bool
		// +usage=Either `true` to allow merging pull requests with a merge commit, or `false` to prevent merging pull requests with merge commits. Defaults to true.
		allow_merge_commit?: bool
		// +usage=Either `true` to allow rebase-merging pull requests, or `false` to prevent rebase-merging. Defaults to true.
		allow_rebase_merge?: bool
		// +usage=Either `true` to allow squash-merging pull requests, or `false` to prevent squash-merging. Defaults to true.
		allow_squash_merge?: bool
		// +usage=Pass `true` to create an initial commit with empty README. Defaults to false.
		auto_init?: bool
		// +usage=The custom properties for the new repository. The keys are the custom property names, and the values are the corresponding custom property values.
		custom_properties?: {...}
		// +usage=Either `true` to allow automatically deleting head branches when pull requests are merged, or `false` to prevent automatic deletion. **The authenticated user must be an organization owner to set this property to `true`.**. Defaults to false.
		delete_branch_on_merge?: bool
		// +usage=A short description of the repository.
		description?: string
		// +usage=Desired language or platform [.gitignore template](https://github.com/github/gitignore) to apply. Use the name of the template without the extension. For example, "Haskell".
		gitignore_template?: string
		// +usage=Whether downloads are enabled. Defaults to true.
		has_downloads?: bool
		// +usage=Either `true` to enable issues for this repository or `false` to disable them. Defaults to true.
		has_issues?: bool
		// +usage=Either `true` to enable projects for this repository or `false` to disable them. **Note:** If you're creating a repository in an organization that has disabled repository projects, the default is `false`, and if you pass `true`, the API... Defaults to true.
		has_projects?: bool
		// +usage=Either `true` to enable the wiki for this repository or `false` to disable it. Defaults to true.
		has_wiki?: bool
		// +usage=The hash algorithm to be used for this repository. This value cannot be changed after repository creation.
		hash_algorithm?: "sha1" | "sha256"
		// +usage=A URL with more information about the repository.
		homepage?: string
		// +usage=Either `true` to make this repo available as a template repository or `false` to prevent it. Defaults to false.
		is_template?: bool
		// +usage=Choose an [open source license template](https://choosealicense.com/) that best suits your needs, and then use the [license keyword](https://docs.github.com/articles/licensing-a-repository/#searching-github-by-license-type) as the...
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
		// +usage=The id of the team that will be granted access to this repository. This is only valid when creating a repository in an organization.
		team_id?: int
		// +usage=Either `true` to allow squash-merge commits to use pull request title, or `false` to use commit message. **This property is closing down. Please use `squash_merge_commit_title` instead.**. Defaults to false.
		use_squash_pr_title_as_default?: bool
		// +usage=The visibility of the repository.
		visibility?: "public" | "private"
	}
	$params: {
		method: "POST"
		url:    "\(client.base)/orgs/\(net.PathEscape("\(path.org)"))/repos"
		request: body: _encoded
	}
	// Encoded here: inside request, body names request.body itself.
	_encoded: [if body != _|_ {json.Marshal(body)}, ""][0]
}

// #ReposDelete: Delete a repository
// DELETE /repos/{owner}/{repo}
#ReposDelete: #Call & {
	client: _
	path: {
		// +usage=The account owner of the repository. The name is not case sensitive.
		owner: string
		// +usage=The name of the repository without the `.git` extension. The name is not case sensitive.
		repo: string
	}
	$params: {
		method: "DELETE"
		url:    "\(client.base)/repos/\(net.PathEscape("\(path.owner)"))/\(net.PathEscape("\(path.repo)"))"
	}
}

// #ReposGet: Get a repository
// GET /repos/{owner}/{repo}
#ReposGet: #Call & {
	client: _
	path: {
		// +usage=The account owner of the repository. The name is not case sensitive.
		owner: string
		// +usage=The name of the repository without the `.git` extension. The name is not case sensitive.
		repo: string
	}
	$params: {
		method: "GET"
		url:    "\(client.base)/repos/\(net.PathEscape("\(path.owner)"))/\(net.PathEscape("\(path.repo)"))"
	}
}

// #ReposUpdate: Update a repository
// PATCH /repos/{owner}/{repo}
#ReposUpdate: #Call & {
	client: _
	path: {
		// +usage=The account owner of the repository. The name is not case sensitive.
		owner: string
		// +usage=The name of the repository without the `.git` extension. The name is not case sensitive.
		repo: string
	}
	body?: {
		// +usage=Either `true` to allow auto-merge on pull requests, or `false` to disallow auto-merge. Defaults to false.
		allow_auto_merge?: bool
		// +usage=Either `true` to allow private forks, or `false` to prevent private forks. Defaults to false.
		allow_forking?: bool
		// +usage=Either `true` to allow merging pull requests with a merge commit, or `false` to prevent merging pull requests with merge commits. Defaults to true.
		allow_merge_commit?: bool
		// +usage=Either `true` to allow rebase-merging pull requests, or `false` to prevent rebase-merging. Defaults to true.
		allow_rebase_merge?: bool
		// +usage=Either `true` to allow squash-merging pull requests, or `false` to prevent squash-merging. Defaults to true.
		allow_squash_merge?: bool
		// +usage=Either `true` to always allow a pull request head branch that is behind its base branch to be updated even if it is not required to be up to date before merging, or false otherwise. Defaults to false.
		allow_update_branch?: bool
		// +usage=Whether to archive this repository. `false` will unarchive a previously archived repository. Defaults to false.
		archived?: bool
		// +usage=Updates the default branch for this repository.
		default_branch?: string
		// +usage=Either `true` to allow automatically deleting head branches when pull requests are merged, or `false` to prevent automatic deletion. Defaults to false.
		delete_branch_on_merge?: bool
		// +usage=A short description of the repository.
		description?: string
		// +usage=Either `true` to enable issues for this repository or `false` to disable them. Defaults to true.
		has_issues?: bool
		// +usage=Either `true` to enable projects for this repository or `false` to disable them. **Note:** If you're creating a repository in an organization that has disabled repository projects, the default is `false`, and if you pass `true`, the API... Defaults to true.
		has_projects?: bool
		// +usage=Either `true` to allow pull requests for this repository or `false` to prevent pull requests. Defaults to true.
		has_pull_requests?: bool
		// +usage=Either `true` to enable the wiki for this repository or `false` to disable it. Defaults to true.
		has_wiki?: bool
		// +usage=A URL with more information about the repository.
		homepage?: string
		// +usage=Either `true` to make this repo available as a template repository or `false` to prevent it. Defaults to false.
		is_template?: bool
		// +usage=The default value for a merge commit message.
		merge_commit_message?: "PR_BODY" | "PR_TITLE" | "BLANK"
		// +usage=Required when using `merge_commit_message`.
		merge_commit_title?: "PR_TITLE" | "MERGE_MESSAGE"
		// +usage=The name of the repository.
		name?: string
		// +usage=Either `true` to make the repository private or `false` to make it public. Default: `false`. **Note**: You will get a `422` error if the organization restricts [changing repository... Defaults to false.
		private?: bool
		// +usage=The policy that controls who can create pull requests for this repository: `all` or `collaborators_only`.
		pull_request_creation_policy?: "all" | "collaborators_only"
		// +usage=Specify which security and analysis features to enable or disable for the repository.
		security_and_analysis?: null | {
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
					mode?: _
					// +usage=The ID of the team or role selected as a bypass reviewer
					reviewer_id: _
					// +usage=The type of the bypass reviewer
					reviewer_type: _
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
		// +usage=The default value for a squash merge commit message:
		squash_merge_commit_message?: "PR_BODY" | "COMMIT_MESSAGES" | "BLANK"
		// +usage=Required when using `squash_merge_commit_message`.
		squash_merge_commit_title?: "PR_TITLE" | "COMMIT_OR_PR_TITLE"
		// +usage=Either `true` to allow squash-merge commits to use pull request title, or `false` to use commit message. **This property is closing down. Please use `squash_merge_commit_title` instead.**. Defaults to false.
		use_squash_pr_title_as_default?: bool
		// +usage=The visibility of the repository.
		visibility?: "public" | "private"
		// +usage=Either `true` to require contributors to sign off on web-based commits, or `false` to not require contributors to sign off on web-based commits. Defaults to false.
		web_commit_signoff_required?: bool
	}
	$params: {
		method: "PATCH"
		url:    "\(client.base)/repos/\(net.PathEscape("\(path.owner)"))/\(net.PathEscape("\(path.repo)"))"
		request: body: _encoded
	}
	// Encoded here: inside request, body names request.body itself.
	_encoded: [if body != _|_ {json.Marshal(body)}, ""][0]
}

// #ReposCreateWebhook: Create a repository webhook
// POST /repos/{owner}/{repo}/hooks
#ReposCreateWebhook: #Call & {
	client: _
	path: {
		// +usage=The account owner of the repository. The name is not case sensitive.
		owner: string
		// +usage=The name of the repository without the `.git` extension. The name is not case sensitive.
		repo: string
	}
	body?: null | {
		// +usage=Determines if notifications are sent when the webhook is triggered. Set to `true` to send notifications. Defaults to true.
		active?: bool
		// +usage=Key/value pairs to provide settings for this webhook.
		config?: {
			// +usage=The media type used to serialize the payloads. Supported values include `json` and `form`. The default is `form`.
			content_type?: string
			insecure_ssl?: string | number
			// +usage=If provided, the `secret` will be used as the `key` to generate the HMAC hex digest value for [delivery signature headers](https://docs.github.com/webhooks/event-payloads/#delivery-headers).
			secret?: string
			// +usage=The URL to which the payloads will be delivered.
			url?: string
		}
		// +usage=Determines what [events](https://docs.github.com/webhooks/event-payloads) the hook is triggered for. Defaults to ["push"].
		events?: [...string]
		// +usage=Use `web` to create a webhook. Default: `web`. This parameter only accepts the value `web`.
		name?: string
	}
	$params: {
		method: "POST"
		url:    "\(client.base)/repos/\(net.PathEscape("\(path.owner)"))/\(net.PathEscape("\(path.repo)"))/hooks"
		request: body: _encoded
	}
	// Encoded here: inside request, body names request.body itself.
	_encoded: [if body != _|_ {json.Marshal(body)}, ""][0]
}

// #ReposDeleteWebhook: Delete a repository webhook
// DELETE /repos/{owner}/{repo}/hooks/{hook_id}
#ReposDeleteWebhook: #Call & {
	client: _
	path: {
		// +usage=The account owner of the repository. The name is not case sensitive.
		owner: string
		// +usage=The name of the repository without the `.git` extension. The name is not case sensitive.
		repo: string
		// +usage=The unique identifier of the hook. You can find this value in the `X-GitHub-Hook-ID` header of a webhook delivery.
		hook_id: int
	}
	$params: {
		method: "DELETE"
		url:    "\(client.base)/repos/\(net.PathEscape("\(path.owner)"))/\(net.PathEscape("\(path.repo)"))/hooks/\(net.PathEscape("\(path.hook_id)"))"
	}
}

// #ReposGetWebhook: Get a repository webhook
// GET /repos/{owner}/{repo}/hooks/{hook_id}
#ReposGetWebhook: #Call & {
	client: _
	path: {
		// +usage=The account owner of the repository. The name is not case sensitive.
		owner: string
		// +usage=The name of the repository without the `.git` extension. The name is not case sensitive.
		repo: string
		// +usage=The unique identifier of the hook. You can find this value in the `X-GitHub-Hook-ID` header of a webhook delivery.
		hook_id: int
	}
	$params: {
		method: "GET"
		url:    "\(client.base)/repos/\(net.PathEscape("\(path.owner)"))/\(net.PathEscape("\(path.repo)"))/hooks/\(net.PathEscape("\(path.hook_id)"))"
	}
}

// #ReposUpdateWebhook: Update a repository webhook
// PATCH /repos/{owner}/{repo}/hooks/{hook_id}
#ReposUpdateWebhook: #Call & {
	client: _
	path: {
		// +usage=The account owner of the repository. The name is not case sensitive.
		owner: string
		// +usage=The name of the repository without the `.git` extension. The name is not case sensitive.
		repo: string
		// +usage=The unique identifier of the hook. You can find this value in the `X-GitHub-Hook-ID` header of a webhook delivery.
		hook_id: int
	}
	body: {
		// +usage=Determines if notifications are sent when the webhook is triggered. Set to `true` to send notifications. Defaults to true.
		active?: bool
		// +usage=Determines a list of events to be added to the list of events that the Hook triggers for.
		add_events?: [...string]
		// +usage=Configuration object of the webhook
		config?: {
			// +usage=The media type used to serialize the payloads. Supported values include `json` and `form`. The default is `form`.
			content_type?: string
			insecure_ssl?: string | number
			// +usage=If provided, the `secret` will be used as the `key` to generate the HMAC hex digest value for [delivery signature headers](https://docs.github.com/webhooks/event-payloads/#delivery-headers).
			secret?: string
			// +usage=The URL to which the payloads will be delivered.
			url?: string
		}
		// +usage=Determines what [events](https://docs.github.com/webhooks/event-payloads) the hook is triggered for. This replaces the entire array of events. Defaults to ["push"].
		events?: [...string]
		// +usage=Determines a list of events to be removed from the list of events that the Hook triggers for.
		remove_events?: [...string]
	}
	$params: {
		method: "PATCH"
		url:    "\(client.base)/repos/\(net.PathEscape("\(path.owner)"))/\(net.PathEscape("\(path.repo)"))/hooks/\(net.PathEscape("\(path.hook_id)"))"
		request: body: _encoded
	}
	// Encoded here: inside request, body names request.body itself.
	_encoded: [if body != _|_ {json.Marshal(body)}, ""][0]
}
