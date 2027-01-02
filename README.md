# quintwasm2go

Go package generated from [quint-wasm 654eab4](https://github.com/sivchari/quint-wasm/tree/654eab47d79d558d0020e1208b9f2b2d11e23c8a)
using [wasm2go v0.9.1](https://github.com/goccy/wasm2go/releases/tag/v0.9.1).
The generated package and its embedded data are checked in. Running a specification
requires Go 1.27 or later and uses the Go standard library.

## Run one request

```go
package main

import (
    "os"
    "strings"

    quint "github.com/sivchari/quintwasm2go"
)

func main() {
    request := `{"operation":"typecheck","source":"module demo { pure val x = 1 }"}`
    module := quint.NewWithWASI(quint.NewWASI(quint.WASIConfig{
        Stdin: strings.NewReader(request),
        Stdout: os.Stdout,
        Stderr: os.Stderr,
    }))
    defer module.ReleaseMemory()
    module.Start()
}
```

Create a fresh module for each request. Inspect the JSON response's `status`
for errors or invariant violations. See the [request format](https://github.com/sivchari/quint-wasm/tree/654eab47d79d558d0020e1208b9f2b2d11e23c8a#run-a-specification)
for parsing, type checking and simulation options.

The `evaluator` subpackage contains the WASI build of Quint's Rust
evaluator. Use `evaluator.NewWithWASI(base.NewWASI(base.WASIConfig{...}))`
with the prepared command in `Args[1]` and call `evaluator.Start(module)`.
Release its memory with `base.ReleaseMemory(module)`. The root package
still provides the TypeScript evaluator.

## Update the generated package

1. Set the release versions in the Makefile and pin the SHA-256 of both Wasm assets
   in `quint.wasm.sha256` and `evaluator.wasm.sha256`.
2. Run `make generate` for a release tag or upstream CI run ID, or set `DIST` to a local
   quint-wasm dist directory. The current pin uses the upstream CI build. Check
   both digests when updating the compiler or changing build hosts.
3. Run `make verify` to check the generated files against `generated.sha256`.
4. Run `sh scripts/traces.sh` with Quint 0.35.1 and jq, then review the fixture
   diff. CI repeats this comparison and runs the compatibility tests.

The fixtures use Quint's TypeScript backend, seed 42, and three steps.
They cover large integers, nondeterministic choices and an invariant violation.
The Go tests also check parser and type checker diagnostics.
