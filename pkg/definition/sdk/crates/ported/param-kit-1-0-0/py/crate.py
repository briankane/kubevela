"""The param-kit crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_meter import v1_meter
from v2_dial import v2_dial

c = Crate("param-kit", "1.0.0")
c.parameter("{\n\ttier: *\"standard\" | \"premium\"\n\ttags?: [string]: string\n}")
(c.line("v1")
    .definition(v1_meter))
(c.line("v2")
    .definition(v2_dial)
    .resource({
        "apiVersion": "v1",
        "data": {
            "line": "v2",
        },
        "kind": "ConfigMap",
        "metadata": {
            "name": "param-kit-v2-config",
        },
    }))

print(c.publish())
