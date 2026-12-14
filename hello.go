package hello

import (
	"context"
	_ "embed"
	"encoding/binary"
	"fmt"
	"os"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// Built by lib/Makefile: cd lib && make
//
//go:embed lib/hello.wasm
var helloWasm []byte

// exports are the wasm functions Hello calls. Keep in sync with EXPORTS in lib/Makefile.
var exports = []string{
	"malloc", "free",
	"hello", "add", "fib", "divide", "counter", "sum", "reverse", "move",
}

// Hello wraps the functions exported by lib/hello.c.
type Hello struct {
	ctx   context.Context
	r     wazero.Runtime
	mod   api.Module
	funcs map[string]api.Function
}

// NewHello loads lib/hello.wasm.
func NewHello() (*Hello, error) {
	ctx := context.Background()
	r := wazero.NewRuntime(ctx)

	// printf in C ends up calling the WASI function fd_write, which the host
	// must provide, so register the WASI host functions first.
	wasi_snapshot_preview1.MustInstantiate(ctx, r)

	cfg := wazero.NewModuleConfig().
		WithStdout(os.Stdout).
		WithStderr(os.Stderr).
		// The module has no main (it's a "reactor"), so run _initialize instead
		// to set up libc before any exported function is called.
		WithStartFunctions("_initialize")

	mod, err := r.InstantiateWithConfig(ctx, helloWasm, cfg)
	if err != nil {
		r.Close(ctx)
		return nil, err
	}

	// ExportedFunction creates a new function with its own call stack every
	// time (about 12 KB), so look each one up once here and reuse it.
	funcs := make(map[string]api.Function, len(exports))
	for _, name := range exports {
		f := mod.ExportedFunction(name)
		if f == nil {
			r.Close(ctx)
			return nil, fmt.Errorf("function %q is not exported", name)
		}
		funcs[name] = f
	}
	return &Hello{ctx: ctx, r: r, mod: mod, funcs: funcs}, nil
}

// Close frees the module.
func (h *Hello) Close() error {
	return h.r.Close(h.ctx)
}

// Hello calls hello(name).
func (h *Hello) Hello(name string) error {
	// C expects a NUL-terminated string, but Go strings have no trailing '\0',
	// so append one.
	return h.withBytes(append([]byte(name), 0), func(ptr uint32) error {
		_, err := h.call("hello", uint64(ptr))
		return err
	})
}

// Add calls add(a, b).
func (h *Hello) Add(a, b int32) (int32, error) {
	// wazero passes every wasm value as a uint64. EncodeI32 keeps the sign
	// right (-1 stays -1 instead of becoming 4294967295), and DecodeI32 takes
	// the low 32 bits back out.
	res, err := h.call("add", api.EncodeI32(a), api.EncodeI32(b))
	if err != nil {
		return 0, err
	}
	return api.DecodeI32(res[0]), nil
}

// Fib calls fib(n).
func (h *Hello) Fib(n int64) (int64, error) {
	res, err := h.call("fib", api.EncodeI64(n))
	if err != nil {
		return 0, err
	}
	// An i64 already fills the uint64, so a plain conversion is enough.
	return int64(res[0]), nil
}

// Divide calls divide(a, b).
func (h *Hello) Divide(a, b int32) (int32, error) {
	// Dividing by zero traps in wasm; wazero turns the trap into this error.
	res, err := h.call("divide", api.EncodeI32(a), api.EncodeI32(b))
	if err != nil {
		return 0, err
	}
	return api.DecodeI32(res[0]), nil
}

// Counter calls counter().
func (h *Hello) Counter() (int32, error) {
	res, err := h.call("counter")
	if err != nil {
		return 0, err
	}
	return api.DecodeI32(res[0]), nil
}

// Sum calls sum(arr, len).
func (h *Hello) Sum(nums []int32) (int32, error) {
	// wasm can't see Go memory, so the slice must be copied into wasm memory
	// as raw bytes. Each int32 becomes 4 bytes, little-endian, because that's
	// the byte order wasm (and therefore the C code) uses.
	buf, err := binary.Append(nil, binary.LittleEndian, nums)
	if err != nil {
		return 0, err
	}
	var sum int32
	err = h.withBytes(buf, func(ptr uint32) error {
		// len is the number of elements, not bytes: in C it's an int32_t*.
		res, err := h.call("sum", uint64(ptr), uint64(len(nums)))
		if err != nil {
			return err
		}
		sum = api.DecodeI32(res[0])
		return nil
	})
	return sum, err
}

// Reverse calls reverse(arr, len) and writes the result back into nums.
func (h *Hello) Reverse(nums []int32) error {
	buf, err := binary.Append(nil, binary.LittleEndian, nums)
	if err != nil {
		return err
	}
	return h.withBytes(buf, func(ptr uint32) error {
		if _, err := h.call("reverse", uint64(ptr), uint64(len(nums))); err != nil {
			return err
		}
		// C changed the array in wasm memory, not our Go slice, so read the
		// bytes back. Read returns a view into wasm memory that is freed right
		// after this, so decode (copy) it into nums now.
		out, ok := h.mod.Memory().Read(ptr, uint32(len(buf)))
		if !ok {
			return fmt.Errorf("read %d bytes at %#x: out of range", len(buf), ptr)
		}
		_, err := binary.Decode(out, binary.LittleEndian, nums)
		return err
	})
}

// Point mirrors Point in hello.c. binary encodes the fields in order with no
// padding, which matches C here: x at offset 0, y at offset 4, 8 bytes in all.
type Point struct {
	X, Y int32
}

// Move calls move(p, dx, dy).
func (h *Hello) Move(p Point, dx, dy int32) (Point, error) {
	in, err := binary.Append(nil, binary.LittleEndian, p)
	if err != nil {
		return Point{}, err
	}
	var res Point
	err = h.withBytes(in, func(pPtr uint32) error {
		// A wasm function can't take or return a struct, so C passes both
		// through memory. In wasm, move(p, dx, dy) is really
		// move(retPtr, pPtr, dx, dy): the caller passes p by address, and
		// provides space at retPtr for C to write the returned Point into.
		return h.withBytes(make([]byte, len(in)), func(retPtr uint32) error {
			_, err := h.call("move", uint64(retPtr), uint64(pPtr), api.EncodeI32(dx), api.EncodeI32(dy))
			if err != nil {
				return err
			}
			out, ok := h.mod.Memory().Read(retPtr, uint32(len(in)))
			if !ok {
				return fmt.Errorf("read %d bytes at %#x: out of range", len(in), retPtr)
			}
			_, err = binary.Decode(out, binary.LittleEndian, &res)
			return err
		})
	})
	return res, err
}

// call calls an exported wasm function by name.
func (h *Hello) call(name string, params ...uint64) ([]uint64, error) {
	f, ok := h.funcs[name]
	if !ok {
		return nil, fmt.Errorf("function %q is not in exports", name)
	}
	return f.Call(h.ctx, params...)
}

// withBytes copies data into wasm memory, runs fn with its address, then frees it.
func (h *Hello) withBytes(data []byte, fn func(ptr uint32) error) error {
	// wasm functions only take numbers, so strings and arrays are passed as a
	// pointer into wasm memory. Ask the module's own malloc for space, so C
	// owns the memory and won't hand it out to anything else.
	res, err := h.call("malloc", uint64(len(data)))
	if err != nil {
		return err
	}
	ptr := uint32(res[0]) // wasm32 pointers are 32-bit
	defer h.call("free", uint64(ptr))

	if !h.mod.Memory().Write(ptr, data) {
		return fmt.Errorf("write %d bytes at %#x: out of range", len(data), ptr)
	}
	return fn(ptr)
}
