import (
	"strings"
	"vela/composition"
	"vela/config"
	v1 "dbaas/v1"
)

"dbaas-user": {
	type:        "component"
	description: "Get a database user"
	annotations: {
		"composition.oam.dev/api":            "dbaas"
		"composition.oam.dev/generated-from": "DBaaS 1.0.0 (createUser, getUser, deleteUser)"
	}
	attributes: {
		type: "composition"
		workload: type: "autodetects.core.oam.dev"
		// Judged from what #read last kept, never by calling out.
		status: {
			healthPolicy: #"""
				isHealth: context.observed.exists
				failed: false
				"""#
			customStatus: #"""
				message: [
					if !context.observed.exists {"Not found"},
					if len(context.observed.drift) == 1 {"1 field drifted"},
					if len(context.observed.drift) > 1 {"\(len(context.observed.drift)) fields drifted"},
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
		// +usage=Name of the Secret the sensitive fields (password) are written to; <app>-<component> by default
		secretName?: string
		id:          string
		name:        string
	}

	// Sensitive fields go to this Secret, never to outputs or the record.
	_secretName: [
		if parameter.secretName != _|_ {parameter.secretName},
		strings.Replace("\(context.appName)-\(context.path)", "/", "-", -1),
	][0]

	_cred: config.#ReadConfig & {$params: {name: parameter.credentials, namespace: context.appNamespace}}
	_client: v1.#Client & {
		header: Authorization: "Bearer \(_cred.$returns.config["token"])"
		// A baseURL in the Config points at another server, such as a
		// self-hosted install of the same API.
		if _cred.$returns.config.baseURL != _|_ {
			base: _cred.$returns.config.baseURL
		}
	}

	_recorded: [for r in context.records if r.kind == "dbaas-user" {r.id}]
	// Found through its record once it has one, by name before.
	_lookup: {
		id:   parameter.id
		name: parameter.name
	}
	_id: [for i in _recorded {i}, _lookup][0]
	_known: true

	_createBody: {
		if parameter.name != _|_ {name: parameter.name}
	}
	_desired: {}

	#apply: composition.#Resource & {
		kind:    "dbaas-user"
		known:   _known
		desired: _desired
		// Under a drift policy that only observes, nothing is created or updated.
		changes: !context.observeOnly
		#get: v1.#GetUser & {client: _client, path: {id: _id.id, name: _id.name}}
		#create: v1.#CreateUser & {client: _client, path: id: parameter.id, body: _createBody}
		hasUpdate: false

		state: _
		id: {
			id:   parameter.id
			name: state.name
		}
		outputs: {
			if state.name != _|_ {name: state.name}
			secretName: _secretName
		}
		secret: {
			name: _secretName
			data: {
				if state.password != _|_ {
					password: "\(state.password)"
				}
			}
		}
	}

	#read: composition.#Observe & {
		known:   _known
		desired: _desired
		#get: v1.#GetUser & {client: _client, path: {id: _id.id, name: _id.name}}
		live: _
		outputs: {
			if live.name != _|_ {name: live.name}
			secretName: _secretName
		}
		secret: {
			name: _secretName
			data: {
				if live.password != _|_ {
					password: "\(live.password)"
				}
			}
		}
	}

	#delete: composition.#Remove & {
		recorded: len(_recorded) > 0
		#remove: v1.#DeleteUser & {client: _client, path: {id: _id.id, name: _id.name}}
	}
}
