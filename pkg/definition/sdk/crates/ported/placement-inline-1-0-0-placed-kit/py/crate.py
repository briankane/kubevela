"""The placed-kit crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_note import v1_note

c = Crate("placed-kit", "0.1.0")
c.placement("runtime")
c.resource({
    "apiVersion": "v1",
    "data": {
        "placement": "runtime",
    },
    "kind": "ConfigMap",
    "metadata": {
        "name": "placed-kit-defaults",
        "namespace": "default",
    },
})
c.resource({
    "apiVersion": "v1",
    "data": {
        "placement": "hub",
    },
    "kind": "ConfigMap",
    "metadata": {
        "annotations": {
            "resource.oam.dev/placement": "hub",
        },
        "name": "placed-kit-admission",
        "namespace": "default",
    },
})
(c.line("v1")
    .definition(v1_note))

print(c.publish())
