# Design 05: Packages and Functions

**Companion to:** [KEP-2.32](../README.md), KEP-2.25 (CueX packages)

> **TL;DR**
> - A package member is a cuex `Package` the crate installs ahead of its definitions, imported by its Form 3 path.
> - A functions package is a package whose actions are typed signatures, answered by the crate's own image over today's external provider protocol. Any of the five SDKs can write the functions and serve them.
> - Members that call their crate's own packages get typed bindings for them in the same build.

## Package members

| Piece | Behaviour |
| --- | --- |
| Object | A cuex `Package`, `path: <crate>/<line>/<name>`, in the line's tier ahead of its definitions |
| Import | `import "acme-web/v1/naming"` (KEP open question 1, option a) |
| Checks | The crate's definitions are read with the crate's packages available |
| Versioning | By line only: no `@vN` for crate packages; a breaking change means a new line |

## Functions

```go
type GreetParams struct {
    Name string `json:"name" usage:"Who to greet"`
}
type GreetResult struct {
    Message string `json:"message"`
}

var greet = sdk.Func("greet", "Says hello", func(ctx context.Context, p GreetParams) (GreetResult, error) {
    return GreetResult{Message: "hello " + p.Name}, nil
})

crate.Line("v1").Functions("hello", sdk.Server{Image: "ghcr.io/acme/hello:1.0.0"}, greet)
```

Reading the crate generates the package's CUE from the signatures and adds the server's objects, all three on the hub (the controller calls from the hub):

```mermaid
flowchart LR
    F["Functions('hello', server, greet)"] --> CUE["functions.cue<br/>#Greet: {#do, #provider,<br/>$params: {name: string},<br/>$returns: {message: string}}"]
    F --> PKG["Package hello-kit-v1-hello<br/>spec.provider: http://svc.ns.svc:8080"]
    F --> DEP["Deployment<br/>env PORT, VELA_PACKAGE=v1/hello"]
    F --> SVC[Service]
```

The image is the crate program itself: run plainly it publishes the crate; run with `VELA_PACKAGE` and `PORT` set (as the Deployment sets them) it serves that package. One image, every SDK, no per-language flags.

```mermaid
sequenceDiagram
    actor Dev
    participant AC as Application controller
    participant CX as cuex compiler
    participant Pod as crate image (serving hello)

    Dev->>AC: Application, type: hello-kit/v1/greeter
    AC->>CX: render greeter
    CX->>CX: hello.#Greet & {$params: name: "web"}
    CX->>Pod: POST /greet {"name": "web"}
    Pod-->>CX: {"message": "hello web, from <pod>"}
    CX-->>AC: ConfigMap greeting: hello web, from <pod>
```

| Language | Serves with |
| --- | --- |
| Go | `sdk.Main(crate)`; `sdk.Func[P, R]` derives params and returns from the structs (json name, required unless omitempty or a pointer, `usage` and `default` tags) |
| TypeScript | `main(crate, handlers)` |
| Python | `main(crate, handlers)` |
| Kotlin | `crateMain(crate, handlers)` |
| Rust | `functions::main(crate, handlers)` |

None adds a dependency. TypeScript and Python refuse a function with no handler; Kotlin and Rust serve raw JSON, and an author brings serde or kotlinx for types.

Decisions: the author builds the image (a Dockerfile example per language); the crate renders the Deployment and Service, which map onto KEP-2.25's `Package.spec.server` later; HTTP, not gRPC; servers on the hub only.

## Package reload

vela-core loads cuex Packages at start unless the external package watch is on, and the chart ships it off. A crate bringing a package was unusable until a restart. Now a dispatch that applies a `cue.oam.dev` Package reloads the workload compiler and every compiler registered for reload (the workflow compiler registers itself), when external packages are on and the watch is off. It is called from the Application dispatch every component, policy and `kube.#Apply` goes through, so it covers any Application applying a Package, crates included.

## Calls held in lets

Every SDK writes a call as a `let` and reads its result (`let call = hello.#Greet & {...}`, then `call.$returns.message`). cuex resolves provider calls in fields, never in lets, so such a call never ran. The prototype holds each struct-level `let` that reads an imported package as a hidden field (`_vela_let_X`) at render, cached per template; references are unchanged, and CUE-authored definitions with a call in a let work too. Only package-reading lets are held, since holding every let broke a patch applied as syntax. The real fix belongs in cuex (resolve let-bound calls).

The reader checks each let the same way at publish, since CUE doesn't report a conflict in a let read only through one field.

## Typed local bindings

A member calling its own crate's package gets a binding generated beside it, in each language:

| Language | File | Member imports |
| --- | --- | --- |
| Go | `go/<mod>_gen.go`, package main | none, `HelloGreet` |
| TypeScript | `ts/<mod>.ts` | `import { hello } from "./<mod>"` |
| Python | `py/<mod>.py` | `from <mod> import HelloGreet` |
| Kotlin | `kt/<Mod>.kt` | none |
| Rust | `rs/<mod>.rs`, `#[path] mod` | `use crate::<mod>::*;` |

`<mod>` is the whole import path snake-cased (`acme_web_v1_hello`), since two lines may each have a package of one name. Open: bind names are the package's last segment plus the function, so two same-named packages in one Go program would clash.

<!-- code-links:begin -->
## Code

Pinned to the prototype at [`578105e45`](https://github.com/briankane/kubevela/commit/578105e450994717f55682a9b4a767451116b7fe) ([Design 08](08-code-map.md) maps the whole change).

### Functions

| What | Where |
| --- | --- |
| `sdk.Func` | [`Func[`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/functions.go#L36) in [functions.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/functions.go) |
| `sdk.Main` | [`Main`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/functions.go#L138) in [functions.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/functions.go) |
| Serving a package | [`Crate.Serve`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/functions.go#L160) in [functions.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/functions.go) |
| `Server`, `Function` | [`Server`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/crate.go#L42) in [crate.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/crate.go) |
| CUE from signatures | [`FunctionsCUE`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/functions.go#L46) in [functions.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/functions.go) |
| Package path and name | [`PackagePath`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/document.go#L276) in [document.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/document.go) |
| TypeScript `main` | [`main`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/ts/functions.ts#L53) in [functions.ts](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/ts/functions.ts) |
| Python `main` | [`main`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/python/vela_definitions/functions.py#L65) in [functions.py](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/python/vela_definitions/functions.py) |
| Kotlin `crateMain` | [`crateMain`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/kotlin/src/io/kubevela/definitions/Functions.kt#L57) in [Functions.kt](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/kotlin/src/io/kubevela/definitions/Functions.kt) |
| Rust `functions::main` | [`main`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/rust/src/functions.rs#L66) in [functions.rs](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/rust/src/functions.rs) |
| The worked example crate | [`pkg/definition/sdk/crates/acme-web/`](https://github.com/briankane/kubevela/tree/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/crates/acme-web) |

### Reload and lets

| What | Where |
| --- | --- |
| Reloaders register | [`RegisterPackageReloader`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/cuex/packages_applied.go#L40) in [packages_applied.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/cuex/packages_applied.go) |
| Reload on a dispatched Package | [`PackagesApplied`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/cuex/packages_applied.go#L49) in [packages_applied.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/cuex/packages_applied.go) |
| Called from the dispatch | [`apply.go`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/controller/core.oam.dev/v1beta1/application/apply.go#L242) in [apply.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/controller/core.oam.dev/v1beta1/application/apply.go) |
| Lets reading a package held as fields | [`callableLets`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/definition/lets.go#L42) in [lets.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/definition/lets.go) |
| Applied at render | [`template.go`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/definition/template.go#L217) in [template.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/definition/template.go) |

### Typed local bindings

| What | Where |
| --- | --- |
| Bindings for the crate's own packages | [`Bindings.WithLocal`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/sdklocal.go#L32) in [sdklocal.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/sdklocal.go) |
| Package SDK generation | [`GeneratePackageSDK`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/pkgsdk.go#L167) in [pkgsdk.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/pkgsdk.go) |

<!-- code-links:end -->
