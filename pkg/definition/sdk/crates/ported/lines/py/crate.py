"""The lines crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_thing import v1_thing
from v10_thing import v10_thing
from v1alpha10_thing import v1alpha10_thing
from v2beta3_thing import v2beta3_thing
from v3_thing import v3_thing

c = Crate("lines", "2.0.0")
c.placement("hub")
c.resource({
    "apiVersion": "v1",
    "data": {
        "note": "takes the crate's placement",
    },
    "kind": "ConfigMap",
    "metadata": {
        "name": "lines-marker",
    },
})
(c.line("v1")
    .definition(v1_thing))
(c.line("v10")
    .definition(v10_thing))
(c.line("v1alpha10")
    .enabled(False)
    .definition(v1alpha10_thing))
(c.line("v2beta3")
    .enabled(False)
    .definition(v2beta3_thing))
(c.line("v3")
    .placement("runtime")
    .definition(v3_thing))

print(c.publish())
