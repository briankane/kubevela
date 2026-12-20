"""The inline-kit crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_bucket import v1_bucket

c = Crate("inline-kit", "0.1.0")
c.resource({
    "apiVersion": "v1",
    "data": {
        "crateVersion": "0.1.0",
    },
    "kind": "ConfigMap",
    "metadata": {
        "name": "inline-kit-crate-info",
    },
})
(c.line("v1")
    .definition(v1_bucket))

print(c.publish())
