import (
	"list"
	"regexp"
	"strings"
	"vela/composition"
	"vela/config"
	v1 "dbaas/v1"
)

"dbaas-backup": {
	type:        "component"
	description: "Get a backup"
	annotations: {
		"composition.oam.dev/api":            "dbaas"
		"composition.oam.dev/generated-from": "DBaaS 1.0.0 (createBackup, getBackup, deleteBackup)"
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
		id:          string
		// +usage=A label for the backup.
		label?: string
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

	_recorded: [for r in context.records if r.kind == "dbaas-backup" {r.id}]
	// The server assigns the identity, so only a record finds it.
	_id: [for i in _recorded {i}, {...}][0]
	_known: len(_recorded) > 0

	_createBody: {
		if parameter.label != _|_ {label: parameter.label}
	}
	_desired: {}
	// A create answered 202 left its operation's Location as a record.
	_operation: [for r in context.records if r.kind == "dbaas-backup/operation" {r.id.url}, ""][0]
	_operationURL: [
		if strings.HasPrefix(_operation, "http") {_operation},
		regexp.Find(#"^https?://[^/]+"#, _client.base) + _operation,
	][0]

	#apply: composition.#Resource & {
		kind:    "dbaas-backup"
		known:   _known
		desired: _desired
		// Under a drift policy that only observes, nothing is created or updated.
		changes: !context.observeOnly
		#get: v1.#GetBackup & {client: _client, path: {id: _id.id, backupId: _id.backupId}}
		#create: v1.#CreateBackup & {client: _client, path: id: parameter.id, body: _createBody} & {$params: request: header: "Idempotency-Key": context.createKey}
		operation: _operation
		#poll: v1.#Call & {client: _client, $params: {method: "GET", url: _operationURL}}
		polled: _
		pollDone: [if polled.status != _|_ {list.Contains(["done"], polled.status)}, false][0]
		pollFailed: [if polled.status != _|_ {list.Contains(["failed"], polled.status)}, false][0]
		pollResult: [if polled.backup != _|_ {polled.backup}, {}][0]
		hasUpdate: false

		state: _
		id: {
			backupId: state.id
			id:       parameter.id
		}
		outputs: {
			if state.id != _|_ {id: state.id}
		}
	}

	#read: composition.#Observe & {
		known:   _known
		desired: _desired
		#get: v1.#GetBackup & {client: _client, path: {id: _id.id, backupId: _id.backupId}}
		live: _
		outputs: {
			if live.id != _|_ {id: live.id}
		}
	}

	#delete: composition.#Remove & {
		recorded: len(_recorded) > 0
		#remove: v1.#DeleteBackup & {client: _client, path: {id: _id.id, backupId: _id.backupId}}
	}
}
