"""The mod-kit crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate


c = Crate("mod-kit", "1.0.0")
(c.line("v1")
    .source({
        "name": "mod-defs",
        "version": "1.0.0",
    }))
(c.line("v2")
    .source({
        "name": "mod-defs",
        "version": "2.0.0",
    }))

print(c.publish())
