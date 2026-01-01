import "vela/test"

_of: {
	definition: "operation-access"
	context: {name: "payments-oncall", namespace: string | *"vela-system"}
	parameter: {namespace: "payments", ...}
}
_oncall: {kind: "Group", name: "oncall"}
_reads: [
	{apiGroups: ["core.oam.dev"], resources: ["operations/status"], verbs: ["patch", "update"]},
	{apiGroups: ["vela.oam.dev"], resources: ["operationtemplates", "destinations"], verbs: ["get", "list"]},
]

"they may run those templates, there": test.#ComponentRender & _of & {
	parameter: {
		subjects: [_oncall, {kind: "ServiceAccount", name: "pager", namespace: "alerts"}]
		templates: [{names: ["backup", "restart"]}, {namespace: "payments", names: ["drain"]}]
	}
	expect: {
		output: {
			apiVersion: "rbac.authorization.k8s.io/v1"
			kind:       "Role"
			metadata: {name: "operations-payments-oncall", namespace: "payments"}
			rules: [
				{apiGroups: ["core.oam.dev"], resources: ["operations"], verbs: ["get", "list", "watch", "create", "delete"]},
				_reads[0],
				_reads[1],
				{apiGroups: ["core.oam.dev"], resources: ["operationtemplates"], resourceNames: ["vela-system.backup", "vela-system.restart", "payments.drain"], verbs: ["invoke"]},
				{apiGroups: ["core.oam.dev"], resources: ["applications"], verbs: ["get", "operate"], resourceNames?: _|_},
				{apiGroups: ["cluster.core.oam.dev"], resources: ["virtualclusters"], verbs: ["operate"], resourceNames?: _|_},
			]
		}
		outputs: {
			binding: {
				apiVersion: "rbac.authorization.k8s.io/v1"
				kind:       "RoleBinding"
				metadata: {name: "operations-payments-oncall", namespace: "payments"}
				roleRef: {apiGroup: "rbac.authorization.k8s.io", kind: "Role", name: "operations-payments-oncall"}
				subjects: [
					{kind: "Group", name: "oncall", apiGroup: "rbac.authorization.k8s.io", namespace?: _|_},
					{kind: "ServiceAccount", name: "pager", namespace: "alerts", apiGroup?: _|_},
				]
			}
		} @exact()
	}
}

"against some Applications, in some clusters, for good": test.#ComponentRender & _of & {
	parameter: {
		subjects: [_oncall]
		templates: [{names: ["failover"]}]
		applications: ["payments"]
		clusters: ["eu-west"]
		allowIrreversible: true
	}
	expect: output: rules: [
		{verbs: ["get", "list", "watch", "create", "delete"]},
		_reads[0],
		_reads[1],
		{verbs: ["invoke"]},
		{resources: ["applications"], resourceNames: ["payments"], verbs: ["get", "operate", "operate-irreversible"]},
		{resources: ["virtualclusters"], resourceNames: ["eu-west"], verbs: ["operate"]},
	]
}

"or only approve them": test.#ComponentRender & _of & {
	parameter: {subjects: [_oncall], approves: [{names: ["failover"]}, {namespace: "payments", names: ["drain"]}]}
	expect: output: rules: [
		{resources: ["operations"], verbs: ["get", "list", "watch"]},
		_reads[0],
		_reads[1],
		{resources: ["operationtemplates"], resourceNames: ["vela-system.failover", "payments.drain"], verbs: ["approve"]},
	]
}

"no templates named is none, not every one": test.#ComponentRender & _of & {
	parameter: {subjects: [_oncall], templates: [{names: []}]}
	expect: output: rules: [{resources: ["operations"], verbs: ["get", "list", "watch"]}, _reads[0], _reads[1]]
}

"nor is an empty list of Applications or clusters every one": test.#ComponentRender & _of & {
	parameter: {subjects: [_oncall], templates: [{names: ["backup"]}], applications: [], clusters: []}
	expect: output: rules: [
		{resources: ["operations"], verbs: ["get", "list", "watch", "create", "delete"]},
		_reads[0],
		_reads[1],
		{resources: ["operationtemplates"], resourceNames: ["vela-system.backup"], verbs: ["invoke"]},
	]
}

"only from vela-system": test.#ComponentRender & _of & {
	context: {name: "payments-oncall", namespace: "payments"}
	parameter: {subjects: [_oncall], templates: [{names: ["backup"]}]}
	expect: error: user: [=~"access to Operations is granted from vela-system, not from namespace payments"]
}

"something to run or approve is needed": test.#ComponentRender & _of & {
	parameter: subjects: [_oncall]
	expect: error: user: [=~"templates or approves is needed"]
}

"a ServiceAccount needs its namespace": test.#ComponentRender & _of & {
	parameter: {subjects: [{kind: "ServiceAccount", name: "pager"}], templates: [{names: ["backup"]}]}
	expect: error: user: [=~"subjects: ServiceAccount pager needs its namespace"]
}
