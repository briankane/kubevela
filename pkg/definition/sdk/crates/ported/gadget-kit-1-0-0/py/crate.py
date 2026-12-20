"""The gadget-kit crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_gadget import v1_gadget
from v1_labeler import v1_labeler

c = Crate("gadget-kit", "1.0.0")
c.resource({
    "apiVersion": "apiextensions.k8s.io/v1",
    "kind": "CustomResourceDefinition",
    "metadata": {
        "name": "gadgets.kit.example.com",
    },
    "spec": {
        "group": "kit.example.com",
        "names": {
            "kind": "Gadget",
            "listKind": "GadgetList",
            "plural": "gadgets",
            "singular": "gadget",
        },
        "scope": "Namespaced",
        "versions": [
            {
                "name": "v1alpha1",
                "schema": {
                    "openAPIV3Schema": {
                        "properties": {
                            "spec": {
                                "type": "object",
                                "x-kubernetes-preserve-unknown-fields": True,
                            },
                        },
                        "type": "object",
                    },
                },
                "served": True,
                "storage": True,
            },
        ],
    },
})
c.resource({
    "apiVersion": "rbac.authorization.k8s.io/v1",
    "kind": "ClusterRole",
    "metadata": {
        "labels": {
            "kit.example.com/tier": "crate",
        },
        "name": "gadget-kit-editor",
    },
    "rules": [
        {
            "apiGroups": [
                "kit.example.com",
            ],
            "resources": [
                "gadgets",
            ],
            "verbs": [
                "get",
                "list",
                "watch",
                "create",
                "update",
                "patch",
                "delete",
            ],
        },
    ],
})
(c.line("v1")
    .definition(v1_gadget)
    .definition(v1_labeler)
    .resource({
        "apiVersion": "v1",
        "data": {
            "defaultMode": "eco",
            "line": "v1",
        },
        "kind": "ConfigMap",
        "metadata": {
            "labels": {
                "kit.example.com/line": "v1",
                "kit.example.com/tier": "line",
            },
            "name": "gadget-kit-v1-defaults",
        },
    })
    .resource({
        "apiVersion": "v1",
        "data": {
            "profiles": "eco,turbo",
        },
        "kind": "ConfigMap",
        "metadata": {
            "labels": {
                "kit.example.com/line": "v1",
                "kit.example.com/tier": "line",
            },
            "name": "gadget-kit-v1-profile",
        },
    }))

print(c.publish())
