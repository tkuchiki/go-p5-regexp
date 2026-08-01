package wasm2go

import (
	_ "embed"
	"fmt"
	base "github.com/tkuchiki/go-p5-regexp/internal/p5runtime/wasm2go/base"
	_ "github.com/tkuchiki/go-p5-regexp/internal/p5runtime/wasm2go/p1"
	"unsafe"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Env: env}
	__memcap := reserveBytes
	if __memcap < 10485760 {
		__memcap = 10485760
	}
	m.Memory = make([]byte, 10485760, __memcap)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.MaxMem = 4294967296
	m.T0 = make([]any, 1379)
	m.G0 = int32(8388608)
	InitElemSeg_0_0(m)
	InitElemSeg_1_0(m)
	InitElemSeg_1_1(m)
	InitElemSeg_1_2(m)
	InitElemSeg_1_3(m)
	InitElemSeg_1_4(m)
	InitElemSeg_1_5(m)
	initData_0(m)
	return m
}

// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, env, 13107200)
}

// New constructs a *Module using DefaultWASI() for the
// wasi_snapshot_preview1 import. Use NewWithWASI to plug in a
// custom implementation (sandboxed FS, captured stdout, ...).
func New(env base.EnvImports) *base.Module {
	return NewWithWASI(base.DefaultWASI(), env)
}
func initData_0(m *base.Module) {
	copy(m.Memory[8388608:], wasm2goData_data_bin[0:1896779])
	copy(m.Memory[10286624:], wasm2goData_data_bin[1896779:1899914])
	copy(m.Memory[10290972:], wasm2goData_data_bin[1899914:1915853])
	copy(m.Memory[10308044:], wasm2goData_data_bin[1915853:1919812])
	copy(m.Memory[10313280:], wasm2goData_data_bin[1919812:1938035])
	copy(m.Memory[10332576:], wasm2goData_data_bin[1938035:1948026])
	copy(m.Memory[10343736:], wasm2goData_data_bin[1948026:1950093])
	copy(m.Memory[10347536:], wasm2goData_data_bin[1950093:1955548])
	copy(m.Memory[10354124:], wasm2goData_data_bin[1955548:1959507])
	copy(m.Memory[10359360:], wasm2goData_data_bin[1959507:2004874])
	copy(m.Memory[10405908:], wasm2goData_data_bin[2004874:2006877])
	copy(m.Memory[10408936:], wasm2goData_data_bin[2006877:2008288])
	copy(m.Memory[10411452:], wasm2goData_data_bin[2008288:2012267])
	copy(m.Memory[10416684:], wasm2goData_data_bin[2012267:2017842])
}
func Initialize(m *base.Module) {
	Fn128(m)
}
func WasmAlloc(m *base.Module, l0 int32) int32 {
	return Fn129(m, l0)
}
func WasmFree(m *base.Module, l0 int32) {
	Fn130(m, l0)
}
func WasmifyGetTypeName(m *base.Module, l0 int32, l1 int32) int64 {
	return Fn155(m, l0, l1)
}
func WasmInit(m *base.Module) int32 {
	return Fn157(m)
}
func WasmShutdown(m *base.Module) {
	Fn158(m)
}
func Inv_0_0(m *base.Module, l0, l1 int32) (packed int64, err error) {
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			m.G0 = savedG0
			err = fmt.Errorf("wasm trap: %v", r)
		}
	}()
	packed = Fn131(m, l0, l1)
	return
}
func Inv_0_1(m *base.Module, l0, l1 int32) (packed int64, err error) {
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			m.G0 = savedG0
			err = fmt.Errorf("wasm trap: %v", r)
		}
	}()
	packed = Fn138(m, l0, l1)
	return
}
func Inv_0_2(m *base.Module, l0, l1 int32) (packed int64, err error) {
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			m.G0 = savedG0
			err = fmt.Errorf("wasm trap: %v", r)
		}
	}()
	packed = Fn147(m, l0, l1)
	return
}
func Inv_0_3(m *base.Module, l0, l1 int32) (packed int64, err error) {
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			m.G0 = savedG0
			err = fmt.Errorf("wasm trap: %v", r)
		}
	}()
	packed = Fn149(m, l0, l1)
	return
}
func Inv_0_4(m *base.Module, l0, l1 int32) (packed int64, err error) {
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			m.G0 = savedG0
			err = fmt.Errorf("wasm trap: %v", r)
		}
	}()
	packed = Fn151(m, l0, l1)
	return
}
func Inv_0_5(m *base.Module, l0, l1 int32) (packed int64, err error) {
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			m.G0 = savedG0
			err = fmt.Errorf("wasm trap: %v", r)
		}
	}()
	packed = Fn152(m, l0, l1)
	return
}
func Inv_0_6(m *base.Module, l0, l1 int32) (packed int64, err error) {
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			m.G0 = savedG0
			err = fmt.Errorf("wasm trap: %v", r)
		}
	}()
	packed = Fn153(m, l0, l1)
	return
}
func Inv_0_7(m *base.Module, l0, l1 int32) (packed int64, err error) {
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			m.G0 = savedG0
			err = fmt.Errorf("wasm trap: %v", r)
		}
	}()
	packed = Fn154(m, l0, l1)
	return
}
func Memory(m *base.Module) []byte {
	return m.Memory
}

//go:embed data.bin
var wasm2goData_data_bin []byte
