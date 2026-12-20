"""The keywords crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_class import v1_class
from v1_default import v1_default
from v1_fn import v1_fn
from v1_match import v1_match
from v1_object import v1_object
from v1_type import v1_type
from v1_when import v1_when

c = Crate("keywords", "1.0.0")
(c.line("v1")
    .definition(v1_class)
    .definition(v1_default)
    .definition(v1_fn)
    .definition(v1_match)
    .definition(v1_object)
    .definition(v1_type)
    .definition(v1_when))

print(c.publish())
