"""The placement-store crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_note import v1_note
from v2_note import v2_note

c = Crate("placement-store", "1.0.0")
c.placement("runtime")
c.resource({
    "apiVersion": "v1",
    "data": {
        "role": "defaults",
    },
    "kind": "ConfigMap",
    "metadata": {
        "name": "placement-store-defaults",
    },
})
c.resource({
    "apiVersion": "v1",
    "data": {
        "role": "admission",
    },
    "kind": "ConfigMap",
    "metadata": {
        "annotations": {
            "resource.oam.dev/placement": "hub",
        },
        "name": "placement-store-admission",
    },
})
c.resource({
    "apiVersion": "v1",
    "data": {
        "role": "keep-runtime",
    },
    "kind": "ConfigMap",
    "metadata": {
        "annotations": {
            "resource.oam.dev/placement": "runtime",
        },
        "name": "placement-store-keep-runtime",
    },
})
(c.line("v1")
    .placement("runtime")
    .definition(v1_note)
    .resource({
        "apiVersion": "v1",
        "data": {
            "role": "v1-line",
        },
        "kind": "ConfigMap",
        "metadata": {
            "name": "placement-store-v1-line",
        },
    })
    .resource({
        "apiVersion": "v1",
        "data": {
            "role": "v1-controller",
        },
        "kind": "ConfigMap",
        "metadata": {
            "annotations": {
                "resource.oam.dev/placement": "hub",
            },
            "name": "placement-store-v1-controller",
        },
    }))
(c.line("v2")
    .placement("hub")
    .definition(v2_note)
    .resource({
        "apiVersion": "v1",
        "data": {
            "role": "v2-migration",
        },
        "kind": "ConfigMap",
        "metadata": {
            "name": "placement-store-v2-migration",
        },
    }))

print(c.publish())
