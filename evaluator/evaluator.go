package evaluator

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/sivchari/quintwasm2go/evaluator/p18"
	_ "embed"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	__memcap := reserveBytes
	if __memcap < 1179648 {
		__memcap = 1179648
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 4294967296
	m.Memory = base.InitLinearMemory(m, uint64(1179648), uint64(__memcap))
	m.MemSize.Store(1179648)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 599)
	m.G0 = int32(1048576)
	m.G1 = int32(0)
	InitElemSeg_1_0(m)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_18_1(m)
	m.DataEnd = 1136400
	initData_0(m)
	return m
}
// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, 1474560)
}
// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New() *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}))
}

const InitialMemoryBytes = 1179648

func NewWithMemory(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 599)
	m.G0 = int32(1048576)
	m.G1 = int32(0)
	InitElemSeg_1_0(m)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_18_1(m)
	m.DataEnd = 1136400
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 599)
	m.G0 = int32(1048576)
	m.G1 = int32(0)
	InitElemSeg_1_0(m)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_18_1(m)
	m.DataEnd = 1136400
	base.RestoreGlobals(m, globals)
	return m
}
func initData_0(m *base.Module) {
	copy(m.Memory[1048576:], wasm2goData_data_bin[0:87824])
}
// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &base.Module{}
	m.Memory = memory
	initData_0(m)
}
func Start(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn22(m)
}
func MainVoid(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1495(m)
}
// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func Memory(m *base.Module) []byte {
	return m.Memory
}
// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func GrowMemory(m *base.Module, pages int32) int32 {
	return base.MemoryGrow(m, pages)
}
// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func ReleaseMemory(m *base.Module) {
	base.ReleaseMemory(m)
}
//go:embed data.bin
var wasm2goData_data_bin []byte
