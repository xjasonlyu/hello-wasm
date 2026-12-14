# hello-wasm

[![Test](https://github.com/xjasonlyu/hello-wasm/actions/workflows/test.yml/badge.svg)](https://github.com/xjasonlyu/hello-wasm/actions/workflows/test.yml)

Minimal examples of calling C, compiled to WebAssembly, from pure Go with [wazero](https://github.com/tetratelabs/wazero).

## What it shows

| Function | Shows |
|---|---|
| `hello(name)` | Passing a string; printing through WASI |
| `add(a, b)` | i32 in and out |
| `fib(n)` | i64 in and out |
| `divide(a, b)` | A wasm trap (divide by zero, or `MinInt32 / -1`) returned as a Go error |
| `counter()` | Module state kept between calls |
| `sum(arr, len)` | Passing a slice |
| `reverse(arr, len)` | Modifying a slice in wasm memory and reading it back |
| `move(p, dx, dy)` | Passing and returning a struct |

## Layout

```
lib/hello.c     C source
lib/Makefile    Builds lib/hello.wasm; lists the exported functions
lib/hello.wasm  Prebuilt module, embedded into the Go package
hello.go        Go wrappers around the wasm functions
```

## Usage

```sh
go test ./...                       # tests
go test -run '^$' -bench . ./...    # Go vs wasm benchmarks
```

To rebuild `lib/hello.wasm` after changing the C code (needs [Zig](https://ziglang.org)):

```sh
make -C lib
```
