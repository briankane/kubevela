"""The placement-flat crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_note import v1_note

c = Crate("placement-flat", "1.0.0")
c.resource({
    "apiVersion": "v1",
    "data": {
        "role": "config",
    },
    "kind": "ConfigMap",
    "metadata": {
        "name": "placement-flat-config",
    },
})
(c.line("v1")
    .definition(v1_note))

print(c.publish())
