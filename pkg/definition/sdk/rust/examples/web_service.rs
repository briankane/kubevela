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

//! web-service, fully typed: no CUE. The workload is a generated Deployment
//! and status reads it through DeploymentRef.
use vela_definitions::k8s::*;
use vela_definitions::schema::{HTTPGet, HTTP_GET_TYPE, Status};
use vela_definitions::*;

params! {
    pub struct WebParams {
        image: String = t::string().describe("Image to run"),
        port: i64 = t::int().min(1).max(65535).default(8080).describe("Port to serve on"),
        probe: HTTPGet = t::of(HTTP_GET_TYPE).optional().describe("Readiness probe"),
        replicas: i64 = t::int().default(1).optional().describe("Pods to run"),
    }
}

fn web_service(name: &str) -> String {
    component(name, "A web app.", |p: &WebParams, ctx| {
        let labels = || map([("app.oam.dev/component", ctx.name().into())]);
        Deployment {
            api_version: "apps/v1".into(),
            kind: "Deployment".into(),
            spec: DeploymentSpec {
                replicas: p.replicas().into(),
                selector: LabelSelector { match_labels: labels(), ..Default::default() }.into(),
                template: PodTemplateSpec {
                    metadata: ObjectMeta { labels: labels(), ..Default::default() }.into(),
                    spec: PodSpec {
                        containers: list([Container {
                            name: ctx.name().into(),
                            image: p.image().into(),
                            ports: list([ContainerPort { container_port: p.port().into(), ..Default::default() }.into()]),
                            // The built-in HTTPGet placed where Kubernetes takes its own.
                            readiness_probe: when(p.probe().is_set(), Probe { http_get: as_val(p.probe()), ..Default::default() }),
                            ..Default::default()
                        }
                        .into()]),
                        ..Default::default()
                    }
                    .into(),
                    ..Default::default()
                }
                .into(),
                ..Default::default()
            }
            .into(),
            ..Default::default()
        }
    })
    .status(DeploymentRef, |out, _| {
        let ready = out.status().ready_replicas().default(0);
        Status { healthy: ready.gt(0).into(), message: fmt!("Ready: {}", &ready).into(), ..Default::default() }
    })
    .publish()
}

fn main() {
    let name = std::env::args().nth(1).unwrap_or_else(|| "web-service".to_string());
    println!("{}", web_service(&name));
}
