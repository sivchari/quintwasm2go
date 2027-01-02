QUINT_WASM = 53308646138
WASM2GO = v0.9.1

.PHONY: generate verify
generate:
	sh scripts/generate.sh $(QUINT_WASM) $(WASM2GO)

verify:
	shasum -a 256 -c generated.sha256
