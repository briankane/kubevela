"""The flow-kit crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_flow_config import v1_flow_config
from v1_flow_note import v1_flow_note
from v1_flow_tag import v1_flow_tag

c = Crate("flow-kit", "1.0.0")
(c.line("v1")
    .definition(v1_flow_config)
    .definition(v1_flow_note)
    .definition(v1_flow_tag))

print(c.publish())
