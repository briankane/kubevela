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

// web-service, fully typed: no CUE. The workload is a generated Deployment
// and status reads it through DeploymentRef.
package examples

import io.kubevela.definitions.*
import io.kubevela.definitions.k8s.*
import io.kubevela.definitions.schema.HTTPGetType
import io.kubevela.definitions.schema.Status

object WebParams : Params() {
    val image by t.string().describe("Image to run")
    val port by t.int().min(1).max(65535).default(8080).describe("Port to serve on")
    val probe by t.of(HTTPGetType).optional().describe("Readiness probe")
    val replicas by t.int().default(1).optional().describe("Pods to run")
}

fun webService(name: String = "web-service"): String = component(
    name = name,
    description = "A web app.",
    params = WebParams,
    workload = { p, ctx ->
        val labels = v(mapOf("app.oam.dev/component" to ctx.name))
        Deployment(
            apiVersion = v("apps/v1"),
            kind = v("Deployment"),
            spec = DeploymentSpec(
                replicas = p.replicas,
                selector = LabelSelector(matchLabels = labels),
                template = PodTemplateSpec(
                    metadata = ObjectMeta(labels = labels),
                    spec = PodSpec(containers = v(listOf(Container(
                        name = ctx.name,
                        image = p.image,
                        ports = v(listOf(ContainerPort(containerPort = p.port))),
                        // The built-in HTTPGet placed where Kubernetes takes its own.
                        readinessProbe = onlyWhen(p.probe.isSet(), Probe(httpGet = As(p.probe))),
                    )))),
                ),
            ),
        )
    },
    read = ::DeploymentRef,
    status = { out, _ ->
        val ready = out.status.readyReplicas.default(0)
        Status(healthy = ready.gt(0), message = fmt("Ready: {}", ready))
    },
)

fun main(args: Array<String>) = println(webService(args.firstOrNull() ?: "web-service"))
