"""The probe-kit crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_probe import v1_probe

c = Crate("probe-kit", "1.0.0")
c.resource({
    "apiVersion": "v1",
    "data": {
        "build": "b",
    },
    "kind": "ConfigMap",
    "metadata": {
        "name": "probe-kit-build",
    },
})
(c.line("v1")
    .definition(v1_probe)
    .resource({
        "apiVersion": "v1",
        "data": {
            "build": "b",
        },
        "kind": "ConfigMap",
        "metadata": {
            "name": "probe-kit-v1-line",
        },
    }))

print(c.publish())
