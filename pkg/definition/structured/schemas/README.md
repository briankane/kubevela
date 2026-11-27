# Role schemas

Where a role's fields sit in a legacy X-Definition is marked on the fields in `../schema.cue`
(`+header`, `+render`, `+template`, `+written`), and read in both directions: writing a definition as
its X-Definition, and converting a legacy one (`FromLegacy`). What the conversion computes rather
than maps is here, as CUE reading `_def`: `<role>/header.cue`, `<role>/render.cue`.

`wire.cue` binds parameters to their values, for every role.
