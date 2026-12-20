"""The null-defaults crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_nullable import v1_nullable

c = Crate("null-defaults", "1.0.0")
(c.line("v1")
    .definition(v1_nullable))

print(c.publish())
