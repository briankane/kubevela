"""The widget-kit crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_widget import v1_widget

c = Crate("widget-kit", "1.0.0")
(c.line("v1")
    .definition(v1_widget))

print(c.publish())
