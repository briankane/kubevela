"""The long-names-for-the-kubernetes-limits crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1alpha1_a_rather_long_definition_name import v1alpha1_a_rather_long_definition_name
from v1alpha1_stamp import v1alpha1_stamp

c = Crate("long-names-for-the-kubernetes-limits", "1.0.0")
(c.line("v1alpha1")
    .definition(v1alpha1_a_rather_long_definition_name)
    .definition(v1alpha1_stamp))

print(c.publish())
