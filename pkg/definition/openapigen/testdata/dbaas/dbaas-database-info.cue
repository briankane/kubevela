import (
	"vela/velaconfig"
	v1 "dbaas/v1"
)

"dbaas-database-info": {
	type:        "source"
	description: "A database's connection details."
	annotations: {
		"composition.oam.dev/api":            "dbaas"
		"composition.oam.dev/generated-from": "DBaaS 1.0.0 (getDatabase)"
	}
}

template: {
	schema: {
		host?:   null | string
		status?: "creating" | "available" | "failed"
	}

	storage: {
		storageTTL:     "1m"
		onStaleFailure: "use-stale"
	}

	parameter: {
		// +usage=Name of the Config in this namespace holding the API credential, and optionally a baseURL: the whole server address, with the API's path (such as https://git.example.com/api/v1)
		credentials: string
		id:          string
	}

	// Entries are kept apart by every context field the template reads;
	// these are read for that alone.
	_cacheBy: {
		cluster:           context.cluster
		"appLabels[team]": *context.appLabels["team"] | ""
	}

	_cred: velaconfig.#Read & {$params: {name: parameter.credentials, namespace: context.appNamespace}}
	_client: v1.#Client & {
		header: Authorization: "Bearer \(_cred.$returns.properties["token"])"
		if _cred.$returns.properties.baseURL != _|_ {
			base: _cred.$returns.properties.baseURL
		}
	}

	_get: v1.#GetDatabase & {client: _client, path: id: parameter.id}
	errs: [
		if _get.notJSON {"\(_get.$params.method) \(_get.$params.url) returned \(_get.status), not JSON: \(_get.reason)"},
		if _get.status != 200 if _get.reason != _|_ {"\(_get.$params.method) \(_get.$params.url) returned \(_get.status): \(_get.reason)"},
		if _get.status != 200 if _get.reason == _|_ {"\(_get.$params.method) \(_get.$params.url) returned \(_get.status)"},
	]

	output: {
		if _get.response.host != _|_ {host: _get.response.host}
		if _get.response.status != _|_ {status: _get.response.status}
	}
}
