import "vela/test"

_creds: {apiVersion: "v1", kind: "Secret", metadata: {name: *"db-creds" | string, namespace: "shop"}, data: password: *"c3RhcnQ=" | string}
_release: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "release", namespace: "shop"}, data: release: *"v1" | string}

"rotating the password restarts": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "on-rotate"
	event: update: {old: _creds, new: _creds & {data: password: "bmV3"}}
	expect: {
		fires: true
		// The filter never sees a Secret's value, only its hash.
		context: changed: data: password: =~"^sha256:"
		action: type: "restart-workflow"
	}
}

"a label change does not restart": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "on-rotate"
	event: update: {old: _creds, new: _creds & {metadata: labels: touched: "yes"}}
	expect: {fires: false, action?: _|_}
}

"another Secret is left out": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "on-rotate"
	event: update: {old: _creds & {metadata: name: "other"}, new: _creds & {metadata: name: "other", data: password: "bmV3"}}
	expect: {fires: false, skipped: =~"name, labels or events"}
}

"a release sets publishVersion from the ConfigMap": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "on-release"
	event: update: {old: _release, new: _release & {data: release: "v2"}}
	expect: action: {type: "update-revision", publishVersion: "v2", newRevision: true}
}

"no publishVersion change, no revision": test.#Trigger & {
	app: {
		apiVersion: "core.oam.dev/v1beta1"
		kind:       "Application"
		metadata: {name: "pinned", namespace: "shop", annotations: "app.oam.dev/publishVersion": "v1"}
		spec: {
			components: [{name: "api", type: "webservice", properties: image: "api"}]
			triggers: [{
				name: "on-release"
				source: {type: "resource-watcher", properties: {apiVersion: "v1", kind: "ConfigMap", name: "release"}}
				action: {type: "update-revision", properties: version: "$(context.data.data.release)"}
			}]
		}
	}
	trigger: "on-release"
	event: update: {old: _release & {metadata: labels: a: "b"}, new: _release}
	expect: action: {publishVersion: "v1", newRevision: false}
}

"an integer publishVersion goes up by one": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "bump"
	event: create: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "bump", namespace: "shop"}}
	expect: action: publishVersion: "8"
}

"approval resumes the step": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "approved"
	event: update: {
		old: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "approval", namespace: "shop"}, data: approved: "no"}
		new: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "approval", namespace: "shop"}, data: approved: "yes"}
	}
	expect: action: {type: "resume", properties: step: "approve"}
}

"suspending rolls back": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "undo-on-hold"
	event: update: {
		old: _shop & {status: status: "runningWorkflow"}
		new: _shop & {status: status: "workflowSuspending"}
	}
	expect: {fires: true, action: type: "rollback"}
}

"a suspended trigger never fires": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "nightly"
	event: schedule: true
	expect: {fires: false, skipped: "the trigger is suspended"}
}

"a new chart fires and is what triggers.new-chart reads": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "new-chart"
	event: poll: {previous: {chart: "redis", version: "1.0.0"}, current: {chart: "redis", version: "1.1.0"}}
	expect: {
		fires: true
		context: previous: version: "1.0.0"
		reads: {chart: "redis", version: "1.1.0", registry: "charts"}
	}
}

"the first poll is a baseline": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "new-chart"
	event: poll: current: {chart: "redis", version: "1.0.0"}
	expect: {fires: false, reads: version: "1.0.0"}
}

"a Deployment is refused by default": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "on-deploy"
	event: create: {apiVersion: "apps/v1", kind: "Deployment", metadata: {name: "api", namespace: "shop"}}
	expect: error: =~"may watch v1/Secret, v1/ConfigMap, config.oam.dev/v1alpha1/Config, core.oam.dev/v1beta1/Application only"
}

"and allowed where the namespace's kinds name it": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "on-deploy"
	kinds: ["apps/v1/Deployment"]
	event: create: {apiVersion: "apps/v1", kind: "Deployment", metadata: {name: "api", namespace: "shop"}}
	expect: fires: true
}

"an ActionDefinition gets its properties from the event": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "tell-team"
	event: update: {
		old: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "release", namespace: "shop"}, data: release: "v1"}
		new: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "release", namespace: "shop"}, data: release: "v2"}
	}
	expect: {fires: true, action: {type: "notify", properties: text: "released v2"}}
}

_shop: {apiVersion: "core.oam.dev/v1beta1", kind: "Application", metadata: {name: "shop", namespace: "shop"}}
