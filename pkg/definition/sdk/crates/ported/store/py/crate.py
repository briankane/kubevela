"""The store crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_bucket import v1_bucket
from v1_note import v1_note

c = Crate("store", "1.0.0")
c.placement("runtime")
c.resource({
    "apiVersion": "v1",
    "data": {
        "role": "defaults",
    },
    "kind": "ConfigMap",
    "metadata": {
        "name": "store-defaults",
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
        "name": "store-admission",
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
        "name": "store-keep-runtime",
    },
})
(c.line("v1")
    .placement("runtime")
    .definition(v1_bucket)
    .definition(v1_note)
    .resource({
        "apiVersion": "v1",
        "data": {
            "role": "line",
        },
        "kind": "ConfigMap",
        "metadata": {
            "name": "store-v1-line",
        },
    }))

print(c.publish())
