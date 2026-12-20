"""The readiness-gate crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_gated import v1_gated
from v2_gated import v2_gated

c = Crate("readiness-gate", "1.0.0")
(c.line("v1")
    .definition(v1_gated)
    .resource({
        "apiVersion": "apps/v1",
        "kind": "Deployment",
        "metadata": {
            "name": "readiness-gate-v1-stuck",
        },
        "spec": {
            "progressDeadlineSeconds": 30,
            "replicas": 1,
            "selector": {
                "matchLabels": {
                    "app": "readiness-gate-v1-stuck",
                },
            },
            "template": {
                "metadata": {
                    "labels": {
                        "app": "readiness-gate-v1-stuck",
                    },
                },
                "spec": {
                    "containers": [
                        {
                            "image": "registry.invalid/readiness-gate/never:0",
                            "name": "stuck",
                        },
                    ],
                },
            },
        },
    }))
(c.line("v2")
    .definition(v2_gated)
    .resource({
        "apiVersion": "apps/v1",
        "kind": "Deployment",
        "metadata": {
            "name": "readiness-gate-v2-stuck",
        },
        "spec": {
            "progressDeadlineSeconds": 30,
            "replicas": 1,
            "selector": {
                "matchLabels": {
                    "app": "readiness-gate-v2-stuck",
                },
            },
            "template": {
                "metadata": {
                    "labels": {
                        "app": "readiness-gate-v2-stuck",
                    },
                },
                "spec": {
                    "containers": [
                        {
                            "image": "registry.invalid/readiness-gate/never:0",
                            "name": "stuck",
                        },
                    ],
                },
            },
        },
    }))

print(c.publish())
