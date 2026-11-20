/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package sdk_test

import (
	. "github.com/oam-dev/kubevela/pkg/definition/structured/sdk"
)

func ptr[T any](v T) *T { return &v }

// expose is the shipped expose trait, written against the generated types.
func expose() (Trait, File) {
	ports := Expr(`[for v in params.ports.value {
		port:       v.port
		targetPort: v.port
		if v.name != _|_ {name: v.name}
		if v.name == _|_ {
			_name: "port-" + strconv.FormatInt(v.port, 10)
			name:  *_name | string
			if v.protocol != "TCP" {name: _name + "-" + strings.ToLower(v.protocol)}
		}
		if v.nodePort != _|_ if params.type.value == "NodePort" {nodePort: v.nodePort}
		if v.protocol != _|_ {protocol: v.protocol}
	}]`)
	legacyPorts := Expr(`[for p in params.port.value {
		name:       "port-" + strconv.FormatInt(p, 10)
		port:       p
		targetPort: p
	}]`)

	t := Trait{
		Description:   "Expose port to enable web traffic for your component.",
		PodDisruptive: ptr(false),
		Stage:         "PostDispatch",
		AppliesTo:     []string{"deployments.apps", "statefulsets.apps"},
		Params: map[string]Parameter{
			"port": {Type: Expr("[...int]"), Description: "Deprecated, the old way to specify the exposion ports"},
			"ports": {Description: "Specify portsyou want customer traffic sent to", Type: Expr(`[...{
				// +usage=Number of port to expose on the pod's IP address
				port: int
				// +usage=Name of the port
				name?: string
				// +usage=Protocol for port. Must be UDP, TCP, or SCTP
				protocol: *"TCP" | "UDP" | "SCTP"
				// +usage=exposed node port. Only Valid when exposeType is NodePort
				nodePort?: int
			}]`)},
			"annotations": {Type: Expr("[string]: string"), Required: true, Description: "Specify the annotations of the exposed service"},
			"matchLabels": {Type: Expr("[string]: string")},
			"type": {
				Type:        Expr(`"ClusterIP" | "NodePort" | "LoadBalancer" | "ExternalName"`),
				Default:     "ClusterIP",
				Description: `Specify what kind of Service you want. options: "ClusterIP","NodePort","LoadBalancer","ExternalName"`,
			},
		},
		Outputs: map[string]Output{"service": {Resource: Resource{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata":   Struct{Field{"name", Expr("context.name")}, Field{"annotations", Param("annotations")}},
			"spec": Struct{
				If(Param("matchLabels")+" == _|_", Field{"selector", Struct{Field{"app.oam.dev/component", Expr("context.name")}}}),
				If(Param("matchLabels")+" != _|_", Field{"selector", Param("matchLabels")}),
				If(Param("port")+" != _|_ if "+Param("ports")+" == _|_", Field{"ports", legacyPorts}),
				If(Param("ports")+" != _|_", Field{"ports", ports}),
				Field{"type", Param("type")},
			},
		}}},
		Status: Status{
			Healthy: Expr(`svc.spec.type != "LoadBalancer" || ip != ""`),
			Message: Expr(`[
				if svc.spec.type == "ClusterIP" {"ClusterIP: \(svc.spec.clusterIP)"},
				if svc.spec.type == "LoadBalancer" && ip != "" {"ExternalIP: \(ip)"},
				if svc.spec.type == "LoadBalancer" {"ExternalIP: Pending"},
				"",
			][0]`),
		},
	}
	return t, File{
		Imports: []string{"strconv", "strings"},
		StatusLets: []Let{
			{"svc", "context.outputs.service"},
			{"ip", `[if svc.status.loadBalancer.ingress[0].ip != _|_ {svc.status.loadBalancer.ingress[0].ip}, ""][0]`},
		},
	}
}
