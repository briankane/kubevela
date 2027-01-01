import (
	"vela/composition"
	"vela/config"
	v1 "dbaas/v1"
)

"dbaas-database": {
	type:        "component"
	description: "Get a database"
	annotations: {
		"composition.oam.dev/api":            "dbaas"
		"composition.oam.dev/generated-from": "DBaaS 1.0.0 (createDatabase, getDatabase, updateDatabase, deleteDatabase)"
		// The server assigns the identity and the create takes no idempotency key.
		"composition.oam.dev/create-may-repeat": "true"
	}
	attributes: {
		type: "composition"
		workload: type: "autodetects.core.oam.dev"
		// Judged from what #read last kept, never by calling out.
		status: {
			healthPolicy: #"""
				_health: *context.observed.keep.health | ""
				isHealth: context.observed.exists && len([for s in ["available"] if s == _health {s}]) > 0
				failed: len([for s in ["failed"] if s == _health {s}]) > 0
				"""#
			customStatus: #"""
				message: [
					if !context.observed.exists {"Not found"},
					if len(context.observed.drift) == 1 {"1 field drifted"},
					if len(context.observed.drift) > 1 {"\(len(context.observed.drift)) fields drifted"},
					if context.observed.keep.health != _|_ {"\(context.observed.keep.health)"},
					"Ready",
				][0]
				"""#
		}
	}
}

template: {
	parameter: {
		// +usage=Name of the Config in this namespace holding the API credential, and optionally a baseURL: the whole server address, with the API's path (such as https://git.example.com/api/v1)
		credentials: string
		// +usage=The database name. Only used when the resource is created.
		name: string
		// +usage=The instance size. Defaults to "small".
		size?: "small" | "medium" | "large"
		// +usage=Networks allowed to connect; order does not matter. Set by an update after the resource is created.
		allowedCIDRs?: [...string]
		// +usage=When upgrades may run; never returned. Set by an update after the resource is created.
		maintenanceWindow?: string
	}

	_cred: config.#ReadConfig & {$params: {name: parameter.credentials, namespace: context.appNamespace}}
	_client: v1.#Client & {
		header: Authorization: "Bearer \(_cred.$returns.config["token"])"
		// A baseURL in the Config points at another server, such as a
		// self-hosted install of the same API.
		if _cred.$returns.config.baseURL != _|_ {
			base: _cred.$returns.config.baseURL
		}
	}

	_recorded: [for r in context.records if r.kind == "dbaas-database" {r.id}]
	// The server assigns the identity, so only a record finds it.
	_id: [for i in _recorded {i}, {...}][0]
	_known: len(_recorded) > 0

	_createBody: {
		if parameter.name != _|_ {name: parameter.name}
		if parameter.size != _|_ {size: parameter.size}
	}
	_desired: {
		if parameter.size != _|_ {size: parameter.size}
	}
	// The update takes these and the read never returns them, so they are
	// sent when they change, never compared.
	_unread: {
		if parameter.allowedCIDRs != _|_ {allowedCIDRs: parameter.allowedCIDRs}
		if parameter.maintenanceWindow != _|_ {maintenanceWindow: parameter.maintenanceWindow}
	}
	_updateBody: _desired & _unread
	_sent: [for r in context.records if r.kind == "dbaas-database" if r.sent != _|_ {r.sent}, ""][0]

	#apply: composition.#Resource & {
		kind:    "dbaas-database"
		known:   _known
		desired: _desired
		// Under a drift policy that only observes, nothing is created or updated.
		changes: !context.observeOnly
		sets: ["allowedCIDRs"]
		unread: _unread
		sent:   _sent
		followCreate: len([if parameter.allowedCIDRs != _|_ {true}, if parameter.maintenanceWindow != _|_ {true}]) > 0
		#get: v1.#GetDatabase & {client: _client, path: id: _id.id}
		#create: v1.#CreateDatabase & {client: _client, body: _createBody}

		// An update addresses the object by its record, or before it has
		// one by what the server returned for it.
		live: _
		_target: [for i in _recorded {i}, {
			id: live.id
		}][0]
		#update: v1.#UpdateDatabase & {client: _client, path: id: _target.id, body: _updateBody}

		state: _
		id: id: state.id
		outputs: {
			if state.host != _|_ {host: state.host}
			if state.id != _|_ {id: state.id}
		}
	}

	#read: composition.#Observe & {
		known:   _known
		desired: _desired
		sets: ["allowedCIDRs"]
		#get: v1.#GetDatabase & {client: _client, path: id: _id.id}
		interval: "10m"
		live:     _
		keep: {if live.status != _|_ {health: live.status}}
		outputs: {
			if live.host != _|_ {host: live.host}
			if live.id != _|_ {id: live.id}
		}
	}

	#delete: composition.#Remove & {
		recorded: len(_recorded) > 0
		#remove: v1.#DeleteDatabase & {client: _client, path: id: _id.id}
	}
}
