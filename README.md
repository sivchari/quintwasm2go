# quintwasm2go

Go package generated from [quint-wasm v0.1.0](https://github.com/sivchari/quint-wasm/releases/tag/v0.1.0)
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
for errors or invariant violations. See the [request format](https://github.com/sivchari/quint-wasm/tree/v0.1.0#run-a-specification)
for parsing, type checking and simulation options.

## Update the generated package

1. Set the release versions in the Makefile and pin the SHA-256 of the Wasm asset
   in `quint.wasm.sha256`.
2. Run `make generate` with GitHub CLI access to the upstream release. The script
   verifies both the release checksum and the pinned digest before conversion.
3. Run `make verify` to check the generated files against `generated.sha256`.
4. Run `sh scripts/traces.sh` with Quint 0.35.1 and jq, then review the fixture
   diff. CI repeats this comparison and runs the compatibility tests.

The fixtures use Quint's TypeScript backend, seed 42, and three steps.
They cover large integers, nondeterministic choices and an invariant violation.
The Go tests also check parser and type checker diagnostics.
