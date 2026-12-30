import (
	"vela/operation"
)

"upgrade-target": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Roll out the new version of what an Operation upgrades, and wait until that has finished. In an OperationTemplate with attach.hook.upgrade only."
}
template: {
	upgrade: operation.#UpgradeTarget & {
		$params: {}
	}

	parameter: {}
}
