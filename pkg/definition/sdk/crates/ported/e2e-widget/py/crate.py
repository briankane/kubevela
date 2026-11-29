"""The e2e-widget crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_e2e_widget import v1_e2e_widget

c = Crate("e2e-widget", "1.0.0")
(c.line("v1")
    .definition(v1_e2e_widget))

print(c.publish())
