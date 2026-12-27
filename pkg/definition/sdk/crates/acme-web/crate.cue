// The acme-web crate written in CUE: crate.json's fields, with each member
// named by its file in this tree.
crate:       "acme-web"
version:     "0.1.0"
description: "Web services for Acme, named by team."
install:     "cue/install.cue"
lines: [{
	apiVersion: "v1"
	packages: [{name: "naming", files: ["naming.cue"]}]
	definitions: ["cue/v1/web-service.cue", "cue/v1/scaler.cue"]
	resources: [{
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: "acme-web-v1-info"
		data: line:     "v1"
	}]
	operationTemplates: [{name: "pause", spec: {
		attach: scope: "Application"
		workflow: steps: [{name: "hold", type: "suspend"}]
	}}]
	applicationTemplates: [{name: "web", spec: {
		title: "Web service"
		requires: definitions: [{kind: "component", name: "acme-web/v1/web-service"}]
		files: "application.yaml": "kind: Application\n"
	}}]
}, {
	apiVersion: "v2"
	condition:  "cue/v2/enabled.cue"
	definitions: ["cue/v2/web-service.cue"]
}]
