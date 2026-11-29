"""The demo-store crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_archive import v1_archive
from v1_bucket import v1_bucket
from v1_labeler import v1_labeler
from v1alpha1_preview import v1alpha1_preview
from v2_bucket import v2_bucket
from v2_retention import v2_retention

c = Crate("demo-store", "1.1.0")
c.resource({
    "apiVersion": "v1",
    "data": {
        "owner": "demo-store",
        "tier": "crate",
    },
    "kind": "ConfigMap",
    "metadata": {
        "name": "demo-store-shared",
    },
})
c.resource({
    "apiVersion": "v1",
    "kind": "ServiceAccount",
    "metadata": {
        "name": "demo-store-runner",
    },
})
c.resource({
    "apiVersion": "v1",
    "kind": "Secret",
    "metadata": {
        "name": "demo-store-shared-token",
    },
    "stringData": {
        "token": "REPLACE_ME",
    },
    "type": "Opaque",
})
(c.line("v1")
    .definition(v1_archive)
    .definition(v1_bucket)
    .definition(v1_labeler)
    .resource({
        "apiVersion": "v1",
        "data": {
            "line": "v1",
            "tier": "line",
        },
        "kind": "ConfigMap",
        "metadata": {
            "name": "demo-store-v1-settings",
        },
    })
    .resource({
        "apiVersion": "rbac.authorization.k8s.io/v1",
        "kind": "Role",
        "metadata": {
            "name": "demo-store-v1-reader",
        },
        "rules": [
            {
                "apiGroups": [
                    "",
                ],
                "resources": [
                    "configmaps",
                ],
                "verbs": [
                    "get",
                    "list",
                    "watch",
                ],
            },
        ],
    })
    .resource({
        "apiVersion": "rbac.authorization.k8s.io/v1",
        "kind": "RoleBinding",
        "metadata": {
            "name": "demo-store-v1-reader",
        },
        "roleRef": {
            "apiGroup": "rbac.authorization.k8s.io",
            "kind": "Role",
            "name": "demo-store-v1-reader",
        },
        "subjects": [
            {
                "kind": "ServiceAccount",
                "name": "demo-store-runner",
            },
        ],
    }))
(c.line("v1alpha1")
    .definition(v1alpha1_preview))
(c.line("v2")
    .definition(v2_bucket)
    .definition(v2_retention)
    .resource({
        "apiVersion": "v1",
        "data": {
            "crateVersion": "1.1.0",
            "line": "v2",
            "tier": "line",
        },
        "kind": "ConfigMap",
        "metadata": {
            "name": "demo-store-v2-settings",
        },
    }))

print(c.publish())
