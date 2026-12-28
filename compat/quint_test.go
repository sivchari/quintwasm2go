package compat_test

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	quint "github.com/sivchari/quintwasm2go"
)

type trace struct {
	Status string
	Vars   []string
	States []map[string]any
}

type response struct {
	Status string
	Stage  string
	Traces []trace
	Errors []json.RawMessage
}

func run(t *testing.T, source string) response {
	t.Helper()
	input, err := json.Marshal(map[string]any{
		"source": source, "seed": "42", "maxSteps": 3,
	})
	if err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	module := quint.NewWithWASI(quint.NewWASI(quint.WASIConfig{
		Stdin:  bytes.NewReader(input),
		Stdout: &stdout,
		Stderr: &stderr,
	}))
	defer module.ReleaseMemory()
	module.Start()

	var result response
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("decode output: %v, stderr: %s", err, stderr.String())
	}
	return result
}

func TestOfficialTraces(t *testing.T) {
	for _, name := range []string{"counter", "pick"} {
		t.Run(name, func(t *testing.T) {
			source, err := os.ReadFile("testdata/" + name + ".qnt")
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile("testdata/" + name + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var want trace
			if err := json.Unmarshal(data, &want); err != nil {
				t.Fatal(err)
			}
			got := run(t, string(source))
			if got.Status != want.Status || len(got.Errors) != 0 || len(got.Traces) != 1 {
				t.Fatalf("unexpected response: %+v", got)
			}
			if !reflect.DeepEqual(got.Traces[0], want) {
				t.Fatalf("got %+v, want %+v", got.Traces[0], want)
			}
		})
	}
}

func TestDiagnostics(t *testing.T) {
	for stage, source := range map[string]string{
		"parse":     "module bad {",
		"typecheck": "module bad { var n: int action init = n' = true }",
	} {
		t.Run(stage, func(t *testing.T) {
			got := run(t, source)
			if got.Status != "error" || got.Stage != stage || len(got.Errors) == 0 {
				t.Fatalf("unexpected response: %+v", got)
			}
		})
	}
}
