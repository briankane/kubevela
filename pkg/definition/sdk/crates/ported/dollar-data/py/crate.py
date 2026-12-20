"""The dollar-data crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_note import v1_note

c = Crate("dollar-data", "1.0.0")
c.resource({
    "apiVersion": "v1",
    "data": {
        "json": "{\"$cue\": \"x\"}",
        "lower": "$home",
        "only": "$",
        "ref": "$(context.name)",
        "shell": "$HOME",
    },
    "kind": "ConfigMap",
    "metadata": {
        "name": "dollar-data-vars",
        "namespace": "vela-system",
    },
})
(c.line("v1")
    .definition(v1_note)
    .resource({
        "apiVersion": "v1",
        "data": {
            "args": "$(ARGS) $1",
        },
        "kind": "ConfigMap",
        "metadata": {
            "name": "dollar-data-args",
            "namespace": "vela-system",
        },
    }))

print(c.publish())
