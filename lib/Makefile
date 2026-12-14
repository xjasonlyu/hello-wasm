# Build hello.c into a WASI reactor module (no main, exported functions only) using zig cc.
CC      := zig cc
CFLAGS  := -target wasm32-wasi -O2 -s -msimd128 -fwrapv -mexec-model=reactor

# Functions exported from the wasm module.
EXPORTS := malloc free hello add fib divide counter sum reverse move

comma   := ,
LDFLAGS := -Wl,-z,stack-size=65536 $(addprefix -Wl$(comma)--export=,$(EXPORTS))

hello.wasm: hello.c Makefile
	$(CC) $(CFLAGS) $(LDFLAGS) -o $@ $<

clean:
	rm -f hello.wasm

.PHONY: clean
