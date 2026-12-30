# Form fixtures

The cases both copies of the form rules run: `pkg/schema/form` (Go, used by the vela CLI) and VelaUX's
`packages/velaux-ui/src/utils` (TypeScript). A change to either copy's behaviour starts with a case here.

Each file is one form:

```json
{
  "description": "what the cases show",
  "schema": [ /* UIParameter, as pkg/utils/schema defines it */ ],
  "cases": [
    {
      "name": "...",
      "parent": { "schema": [], "values": {} },   // optional: the enclosing form, for "../" conditions
      "input": {
        "values": {},        // the form's values
        "advanced": false,   // the Advanced switch
        "mode": "new",       // or "edit"
        "deployed": true,    // omitted: unknown
        "stored": {}         // the values the form opened with
      },
      "expect": {
        "fields": [ { "jsonKey": "", "shown": true, "tab": "General", "locked": true, "required": true, "errors": [] } ],
        "tabs": [ { "name": "General", "required": false } ],   // omitted: fewer than two, or a nested form
        "hasAdvanced": true,
        "values": {}         // what the form submits
      }
    }
  ]
}
```

`fields` lists every parameter that is not disabled, in schema order. `locked`, `required`, `errors`, `tabs` and
`hasAdvanced` are left out when false or empty. A runner compares `expect` with its result as parsed JSON.

Patterns are RE2. Use only patterns JavaScript compiles the same way, since VelaUX skips one it cannot compile.

## oneOf

`oneof/*.json` are the rules for a `+ui:oneOf` parameter (`ChosenOption`, `OptionParams`, `KeepForOption`; VelaUX's
`oneOf.ts`). Each file is one such parameter, its options in `subParameterGroupOption`:

```json
{
  "param": { /* UIParameter with subParameters and subParameterGroupOption */ },
  "cases": [
    {
      "name": "...",
      "value": {},              // the parameter's value
      "switchTo": "EmptyDir",   // optional: an option the user switches to
      "expect": {
        "chosen": "PVC",        // the label of the option the value was written for
        "fields": [ { "jsonKey": "", "required": true } ],   // that option's fields, in its order
        "kept": {}              // with switchTo: the value as that option takes it
      }
    }
  ]
}
```
