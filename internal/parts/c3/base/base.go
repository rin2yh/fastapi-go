package base

import (
	"math"
	"math/bits"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"unsafe"
)

type EnvImports interface {
	PyModuleDef_Init(m *Module, l0 int32) int32
	PyThreadState_Get(m *Module) int32
	PyInterpreterState_GetID(m *Module, l0 int32) int64
	PyErr_SetString(m *Module, l0 int32, l1 int32)
	PyObject_GetAttrString(m *Module, l0 int32, l1 int32) int32
	PyModule_NewObject(m *Module, l0 int32) int32
	X_Py_Dealloc(m *Module, l0 int32)
	PyModule_GetDict(m *Module, l0 int32) int32
	PyDict_SetItemString(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyErr_ExceptionMatches(m *Module, l0 int32) int32
	PyErr_Clear(m *Module)
	PyImport_AddModuleRef(m *Module, l0 int32) int32
	PyObject_SetAttrString(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyOS_snprintf(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyErr_WarnEx(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyTuple_New(m *Module, l0 int32) int32
	PyBytes_FromStringAndSize(m *Module, l0 int32, l1 int32) int32
	PyUnicode_FromStringAndSize(m *Module, l0 int32, l1 int32) int32
	PyUnicode_DecodeUTF8(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyUnicode_InternInPlace(m *Module, l0 int32)
	PyObject_Hash(m *Module, l0 int32) int32
	PyLong_FromLong(m *Module, l0 int32) int32
	PyErr_Occurred(m *Module) int32
	PyTuple_Pack(m *Module, l0 int32, l1 int32) int32
	PyObject_SetAttr(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyImport_GetModuleDict(m *Module) int32
	PyDict_GetItemString(m *Module, l0 int32, l1 int32) int32
	PyDict_SetItem(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyDict_New(m *Module) int32
	PyUnstable_Object_EnableDeferredRefcount(m *Module, l0 int32) int32
	X_PyDict_NewPresized(m *Module, l0 int32) int32
	PyObject_GetAttr(m *Module, l0 int32, l1 int32) int32
	PySlice_New(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyTuple_FromArray(m *Module, l0 int32, l1 int32) int32
	PyImport_GetModule(m *Module, l0 int32) int32
	PyObject_HasAttrWithError(m *Module, l0 int32, l1 int32) int32
	PyUnicode_FindChar(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
	PyUnicode_Substring(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyFrozenDict_New(m *Module, l0 int32) int32
	PyList_New(m *Module, l0 int32) int32
	PyImport_ImportModuleLevelObject(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
	PyModule_GetName(m *Module, l0 int32) int32
	PyUnicode_FromString(m *Module, l0 int32) int32
	PyUnicode_Concat(m *Module, l0 int32, l1 int32) int32
	PyErr_Format(m *Module, l0 int32, l1 int32, l2 int32) int32
	X_PyObject_GC_New(m *Module, l0 int32) int32
	PyObject_GC_Track(m *Module, l0 int32)
	X_PyDict_GetItem_KnownHash(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyErr_GivenExceptionMatches(m *Module, l0 int32, l1 int32) int32
	PyThreadState_GetUnchecked(m *Module) int32
	PyCode_NewEmpty(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyException_SetTraceback(m *Module, l0 int32, l1 int32) int32
	PyMem_Malloc(m *Module, l0 int32) int32
	PyMem_Realloc(m *Module, l0 int32, l1 int32) int32
	PyFrame_New(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyTraceBack_Here(m *Module, l0 int32) int32
	Strrchr(m *Module, l0 int32, l1 int32) int32
	PyDict_GetItemRef(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyType_FromMetaclass(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyDict_SetDefaultRef(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyDict_SetDefault(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyBytes_AsString(m *Module, l0 int32) int32
	PyUnstable_Code_NewWithPosOnlyArgs(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32
	PyObject_GC_UnTrack(m *Module, l0 int32)
	PyObject_ClearWeakRefs(m *Module, l0 int32)
	PyObject_GC_Del(m *Module, l0 int32)
	PyUnicode_FromFormat(m *Module, l0 int32, l1 int32) int32
	PyTuple_GetSlice(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyTuple_GetItem(m *Module, l0 int32, l1 int32) int32
	PyObject_VisitManagedDict(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyMethod_New(m *Module, l0 int32, l1 int32) int32
	PyObject_ClearManagedDict(m *Module, l0 int32)
	PyDict_Size(m *Module, l0 int32) int32
	PyMem_Free(m *Module, l0 int32)
	PyDict_Next(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyErr_NoMemory(m *Module) int32
	Py_EnterRecursiveCall(m *Module, l0 int32) int32
	Py_LeaveRecursiveCall(m *Module)
	X_PyObject_GetDictPtr(m *Module, l0 int32) int32
	PyObject_Call(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyObject_VectorcallDict(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyUnicode_InternFromString(m *Module, l0 int32) int32
	PyCMethod_New(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyCallable_Check(m *Module, l0 int32) int32
	PyObject_GenericGetDict(m *Module, l0 int32, l1 int32) int32
	PyDict_Pop(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyObject_VectorcallMethod(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyArg_ValidateKeywordArguments(m *Module, l0 int32) int32
	Memcmp(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyObject_RichCompareBool(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyObject_RichCompare(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyObject_IsTrue(m *Module, l0 int32) int32
	PyNumber_Long(m *Module, l0 int32) int32
	PyUnicode_AsUTF8AndSize(m *Module, l0 int32, l1 int32) int32
	PyNumber_Float(m *Module, l0 int32) int32
	PyLong_AsDouble(m *Module, l0 int32) float64
	PyFloat_FromDouble(m *Module, l0 float64) int32
	PyOS_string_to_double(m *Module, l0 int32, l1 int32, l2 int32) float64
	X_PyUnicode_IsWhitespace(m *Module, l0 int32) int32
	PyFloat_FromString(m *Module, l0 int32) int32
	PyNumber_Check(m *Module, l0 int32) int32
	PyObject_GetOptionalAttr(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyObject_IsInstance(m *Module, l0 int32, l1 int32) int32
	PyObject_GetIter(m *Module, l0 int32) int32
	PyObject_Format(m *Module, l0 int32, l1 int32) int32
	PyException_GetTraceback(m *Module, l0 int32) int32
	PyUnicode_New(m *Module, l0 int32, l1 int32) int32
	PyUnicode_CopyCharacters(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
	PyErr_SetObject(m *Module, l0 int32, l1 int32)
	PyLong_AsSsize_t(m *Module, l0 int32) int32
	PyNumber_Index(m *Module, l0 int32) int32
	PyLong_FromSsize_t(m *Module, l0 int32) int32
	Py_GenericAlias(m *Module, l0 int32, l1 int32) int32
	PyObject_GetItem(m *Module, l0 int32, l1 int32) int32
	PyNumber_Divmod(m *Module, l0 int32, l1 int32) int32
	PyNumber_Absolute(m *Module, l0 int32) int32
	PyLong_FromSize_t(m *Module, l0 int32) int32
	X_PyLong_Copy(m *Module, l0 int32) int32
	PyObject_Vectorcall(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyNumber_Add(m *Module, l0 int32, l1 int32) int32
	PyList_Append(m *Module, l0 int32, l1 int32) int32
	PyObject_SetItem(m *Module, l0 int32, l1 int32, l2 int32) int32
	PySet_New(m *Module, l0 int32) int32
	PyObject_CallObject(m *Module, l0 int32, l1 int32) int32
	PyList_SetSlice(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyList_AsTuple(m *Module, l0 int32) int32
	PyType_IsSubtype(m *Module, l0 int32, l1 int32) int32
	PyStaticMethod_New(m *Module, l0 int32) int32
	PyDescr_NewClassMethod(m *Module, l0 int32, l1 int32) int32
	PyClassMethod_New(m *Module, l0 int32) int32
	PyObject_CallFinalizerFromDealloc(m *Module, l0 int32) int32
	PyErr_WriteUnraisable(m *Module, l0 int32)
	PyIter_Check(m *Module, l0 int32) int32
	PyErr_SetNone(m *Module, l0 int32)
	PyThreadState_GetFrame(m *Module, l0 int32) int32
	PyErr_NormalizeException(m *Module, l0 int32, l1 int32, l2 int32)
	PyObject_IsSubclass(m *Module, l0 int32, l1 int32) int32
	PyException_SetCause(m *Module, l0 int32, l1 int32)
	PyType_Ready(m *Module, l0 int32) int32
	PyGC_Disable(m *Module) int32
	PyGC_Enable(m *Module) int32
	PyObject_GC_IsFinalized(m *Module, l0 int32) int32
	PyObject_Init(m *Module, l0 int32, l1 int32) int32
	PyObject_Size(m *Module, l0 int32) int32
	PyDict_Update(m *Module, l0 int32, l1 int32) int32
	PyDict_Contains(m *Module, l0 int32, l1 int32) int32
	PyUnicode_Resize(m *Module, l0 int32, l1 int32) int32
	PySequence_Tuple(m *Module, l0 int32) int32
	PySet_Add(m *Module, l0 int32, l1 int32) int32
	PyObject_Dir(m *Module, l0 int32) int32
	PyNumber_And(m *Module, l0 int32, l1 int32) int32
	PyDict_Copy(m *Module, l0 int32) int32
	PySequence_Contains(m *Module, l0 int32, l1 int32) int32
	PyNumber_Or(m *Module, l0 int32, l1 int32) int32
	PyUnicode_Equal(m *Module, l0 int32, l1 int32) int32
	PyNumber_InPlaceAdd(m *Module, l0 int32, l1 int32) int32
	PyIter_Next(m *Module, l0 int32) int32
	PySet_Contains(m *Module, l0 int32, l1 int32) int32
	PyObject_CallFunction(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyFrozenSet_New(m *Module, l0 int32) int32
	PyLong_FromLongLong(m *Module, l0 int64) int32
	PyNumber_InPlaceAnd(m *Module, l0 int32, l1 int32) int32
	PyNumber_InPlaceSubtract(m *Module, l0 int32, l1 int32) int32
	PyNumber_Subtract(m *Module, l0 int32, l1 int32) int32
	PyNumber_InPlaceOr(m *Module, l0 int32, l1 int32) int32
	PySequence_List(m *Module, l0 int32) int32
	PyList_Sort(m *Module, l0 int32) int32
	PyList_Extend(m *Module, l0 int32, l1 int32) int32
	PyEval_GetBuiltins(m *Module) int32
	PyDict_DelItem(m *Module, l0 int32, l1 int32) int32
	PyUnicode_Join(m *Module, l0 int32, l1 int32) int32
	PyObject_Repr(m *Module, l0 int32) int32
	PyUnicode_Replace(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyObject_Str(m *Module, l0 int32) int32
	PyUnstable_Object_IsUniquelyReferenced(m *Module, l0 int32) int32
	PyNumber_Negative(m *Module, l0 int32) int32
	PyObject_DelItem(m *Module, l0 int32, l1 int32) int32
	PyUnicode_Compare(m *Module, l0 int32, l1 int32) int32
	PyNumber_Multiply(m *Module, l0 int32, l1 int32) int32
	PyNumber_Remainder(m *Module, l0 int32, l1 int32) int32
	PyNumber_InPlaceMultiply(m *Module, l0 int32, l1 int32) int32
	PyNumber_InPlaceTrueDivide(m *Module, l0 int32, l1 int32) int32
	PyFloat_AsDouble(m *Module, l0 int32) float64
	PyNumber_TrueDivide(m *Module, l0 int32, l1 int32) int32
	PyDict_GetItemWithError(m *Module, l0 int32, l1 int32) int32
	PySet_Pop(m *Module, l0 int32) int32
	PyUnicode_AsEncodedString(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyUnicode_Format(m *Module, l0 int32, l1 int32) int32
	PyBytes_Join(m *Module, l0 int32, l1 int32) int32
	PyUnicode_FromKindAndData(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyErr_WarnFormat(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	PyUnicode_FromOrdinal(m *Module, l0 int32) int32
	PyNumber_Invert(m *Module, l0 int32) int32
	X_PyType_Lookup(m *Module, l0 int32, l1 int32) int32
	PyNumber_FloorDivide(m *Module, l0 int32, l1 int32) int32
	PyLong_FromString(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyNumber_Lshift(m *Module, l0 int32, l1 int32) int32
	PyLong_FromUnsignedLongLong(m *Module, l0 int64) int32
	PyNumber_Power(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyNumber_InPlaceXor(m *Module, l0 int32, l1 int32) int32
	PyNumber_Xor(m *Module, l0 int32, l1 int32) int32
	PyNumber_Rshift(m *Module, l0 int32, l1 int32) int32
	PySet_Discard(m *Module, l0 int32, l1 int32) int32
	PyUnicode_Contains(m *Module, l0 int32, l1 int32) int32
	PyMemoryView_FromObject(m *Module, l0 int32) int32
	PyErr_Restore(m *Module, l0 int32, l1 int32, l2 int32)
	PyList_Insert(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyMapping_Keys(m *Module, l0 int32) int32
	PySequence_GetItem(m *Module, l0 int32, l1 int32) int32
	PyDict_Items(m *Module, l0 int32) int32
	PyUnicode_FromObject(m *Module, l0 int32) int32
	PyUnicode_GetLength(m *Module, l0 int32) int32
	PySequence_GetSlice(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyGen_GetCode(m *Module, l0 int32) int32
	PyErr_GetRaisedException(m *Module) int32
	PyObject_HasAttr(m *Module, l0 int32, l1 int32) int32
	PyErr_SetRaisedException(m *Module, l0 int32)
	PyException_SetContext(m *Module, l0 int32, l1 int32)
	X_Py_NewReference(m *Module, l0 int32)
	PyArg_UnpackTuple(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
	PyUnicode_AsLatin1String(m *Module, l0 int32) int32
	PyObject_ASCII(m *Module, l0 int32) int32
	PyNumber_ToBase(m *Module, l0 int32, l1 int32) int32
	PyEval_EvalCode(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyUnicode_AsUTF8String(m *Module, l0 int32) int32
	PyEval_MergeCompilerFlags(m *Module, l0 int32) int32
	PyRun_StringFlags(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
	PyBytes_AsStringAndSize(m *Module, l0 int32, l1 int32, l2 int32) int32
	PyByteArray_Resize(m *Module, l0 int32, l1 int32) int32
	PyLong_AsLong(m *Module, l0 int32) int32
	PyNumber_InPlaceRshift(m *Module, l0 int32, l1 int32) int32
}
type GOT_x2ememImports interface {
}
type GOT_x2efuncImports interface {
}
type Module struct {
	Memory      []byte
	MaxMem      uint64
	M           unsafe.Pointer
	T0          []any
	G0          int32
	G1          int32
	G2          int32
	G3          int32
	G4          int32
	G5          int32
	G6          int32
	G7          int32
	G8          int32
	G9          int32
	G10         int32
	G11         int32
	G12         int32
	G13         int32
	G14         int32
	G15         int32
	G16         int32
	G17         int32
	G18         int32
	G19         int32
	G20         int32
	G21         int32
	G22         int32
	G23         int32
	G24         int32
	G25         int32
	G26         int32
	G27         int32
	G28         int32
	G29         int32
	G30         int32
	G31         int32
	G32         int32
	G33         int32
	G34         int32
	G35         int32
	G36         int32
	G37         int32
	G38         int32
	G39         int32
	G40         int32
	G41         int32
	G42         int32
	G43         int32
	G44         int32
	G45         int32
	G46         int32
	G47         int32
	G48         int32
	G49         int32
	G50         int32
	G51         int32
	G52         int32
	G53         int32
	G54         int32
	G55         int32
	G56         int32
	G57         int32
	G58         int32
	G59         int32
	G60         int32
	G61         int32
	G62         int32
	G63         int32
	G64         int32
	G65         int32
	G66         int32
	G67         int32
	G68         int32
	G69         int32
	G70         int32
	G71         int32
	G72         int32
	G73         int32
	G74         int32
	G75         int32
	G76         int32
	G77         int32
	G78         int32
	G79         int32
	G80         int32
	G81         int32
	G82         int32
	G83         int32
	G84         int32
	G85         int32
	G86         int32
	G87         int32
	Env         EnvImports
	GOT_x2emem  GOT_x2ememImports
	GOT_x2efunc GOT_x2efuncImports
	MemMu       *sync.Mutex
	MemSize     *atomic.Uint64
	DataEnd     uint32
	MemShared   bool
	Threads     *ThreadPool
	ThreadStart func(*Module, int32, int32)
	MemReserve  []byte
}

func I32(x int32) int32 { return x }

func I64(x int64) int64 { return x }

// ui32 / ui64 reinterpret a signed integer as its unsigned bit
// equivalent at runtime. Used for the operands of wasm unsigned
// comparisons and shifts (i32.lt_u, i32.shr_u etc.) that may be
// constant expressions — emitting `uint32(int32(-N))` directly fails
// Go's compile-time constant rule because the negative typed constant
// isn't representable in uint32; routing through these function-call
// boundaries forces runtime conversion. An operand that is never
// constant is converted with plain uint32 / uint64 instead.
func Ui32(x int32) uint32 { return uint32(x) }

// b2i32 materialises a wasm comparison result — an i32 that is 0 or 1 — from
// the Go bool the comparison expression evaluates to.
//
// It exists as a named helper rather than an inline `func() int32 { ... }()`
// because the gcasm backend requires every direct call left in the compiled
// output to be either a package-local FnN or something the Go inliner removed.
// A func literal is normally inlined at its call site, but the inliner gives up
// once the ENCLOSING function grows past its budget — and a single wasm function
// can translate to tens of thousands of lines of Go, as an interpreter's
// bytecode dispatch loop does. The literal is then outlined into a real closure
// symbol (FnN.funcA.funcB), which reaches the assembler as a direct call gcasm
// cannot marshal. A named helper this small is always inlined, and if it ever
// were not, it would fail loudly at its own symbol rather than as a nested
// closure.
func B2i32(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

func F32(x float32) float32 { runtime.KeepAlive(&x); return x }

func F64(x float64) float64 { runtime.KeepAlive(&x); return x }

//go:noinline
func Wasm_trap_div_zero() { panic("wasm: integer divide by zero") }

//go:noinline
func Wasm_trap_int_overflow() { panic("wasm: integer overflow") }

//go:noinline
func Wasm_trap_invalid_conv() { panic("wasm: invalid conversion to integer") }

//go:noinline
func Wasm_trap_unreachable() { panic("wasm: unreachable") }

//go:noinline
func Wasm_trap_memfill_oob() { panic(memoryOutOfBounds{}) }

//go:noinline
func Wasm_trap_memcopy_oob() { panic(memoryOutOfBounds{}) }

// wasm_trap_memory_oob panics with memoryOutOfBounds: the target of the
// memory64 access checks, in generated code and in asm (directly, or
// through the asm bundle's gcasmTrapMemoryOOB).
//
//go:noinline
func Wasm_trap_memory_oob() { panic(memoryOutOfBounds{}) }

func I32_div_s(x, y int32) int32 {
	if y == -1 && x == math.MinInt32 {
		Wasm_trap_int_overflow()
	}
	if y == 0 {
		Wasm_trap_div_zero()
	}
	return x / y
}

func I64_div_s(x, y int64) int64 {
	if y == -1 && x == math.MinInt64 {
		Wasm_trap_int_overflow()
	}
	if y == 0 {
		Wasm_trap_div_zero()
	}
	return x / y
}

func I32_rem_s(x, y int32) int32 {
	if y == 0 {
		Wasm_trap_div_zero()
	}
	if y == -1 {

		return 0
	}
	return x % y
}

func I64_rem_s(x, y int64) int64 {
	if y == 0 {
		Wasm_trap_div_zero()
	}
	if y == -1 {
		return 0
	}
	return x % y
}

func I64_rotl(x, y int64) int64 { return int64(bits.RotateLeft64(uint64(x), int(y&63))) }

func F64_abs(x float64) float64 {
	return math.Float64frombits(math.Float64bits(x) &^ (1 << 63))
}

func F64_copysign(x, y float64) float64 { return math.Copysign(x, y) }

// wasmMemHardCap is the implementation limit on linear-memory size:
// 65534 pages, two short of wasm32's architectural 65536. Growth past
// it fails with -1 like any resource limit (the JS API allows an
// engine to refuse any grow). Keeping memSize strictly below 2^32
// minus a 128 KiB margin is what makes the coalesced SIMD bounds check
// (simd_v128_load_rng) exact: a group whose unwrapped address range
// reaches past memSize can then never be a group whose members all
// individually landed in bounds via u32 wraparound.
//
// A function rather than a const because the helper extractor carries
// only function declarations into the output (it must stay in sync
// with codegen's wasmMemHardCapBytes).
func WasmMemHardCap() uint64 { return (1 << 32) - (1 << 17) }

// initLinearMemory returns m's linear memory, minBytes long (see
// adoptLinearMemory). It panics when the host refuses the reservation:
// running without one would leave guest accesses unconfined.
func InitLinearMemory(m *Module, minBytes, capBytes uint64) []byte {
	mem, err := AdoptLinearMemory(m, minBytes, capBytes)
	if err != nil {
		panic("wasm2go: " + err.Error())
	}
	return mem
}

// reservationLimit is how far m's memory may grow in the reservation the
// runtime makes for it: linearMemoryLimit, or where each instance has a
// limit of its own (linearMemoryInstanceLimit), m's limit, maxMem, which
// the generated code compares m's memory64 accesses with. The constructor
// sets maxMem before it allocates the memory.
func ReservationLimit(m *Module) uint64 {
	if linearMemoryInstanceLimit {
		return min(m.MaxMem, linearMemoryLimit)
	}
	return linearMemoryLimit
}

// adoptLinearMemory allocates a linear memory for m: in a guarded reservation
// where the host supports one (see newLinearMemory), recorded in m.memReserve,
// and otherwise on the heap with capBytes capacity. The reservation is not Go
// heap. Its release is tied to m.threads, which m and every wasi-threads agent
// copy of it share (and which, holding pointers, is never a tiny allocation
// whose cleanup could be held back by its neighbours), so it is released once
// none of them is reachable — and a slice of it is valid only while one is.
func AdoptLinearMemory(m *Module, minBytes, capBytes uint64) ([]byte, error) {
	mem, reserve, err := newLinearMemory(minBytes, capBytes, ReservationLimit(m))
	if err != nil {
		return nil, err
	}
	if reserve != nil {
		m.MemReserve = reserve
		c := runtime.AddCleanup(m.Threads, releaseLinearMemory, reserve)
		m.Threads.memCleanup = &c
	}
	return mem, nil
}

// releaseMemory gives back now the reservation the runtime made for m's
// memory, instead of when the garbage collector finds the instance
// unreachable: a reservation is address space, which a process that makes
// instances faster than it collects them runs out of. The caller vouches
// that nothing runs the instance's code or touches its memory any more;
// the instance is left without a memory. A memory the constructor was
// handed stays its caller's to release, and heap memory the collector's.
// Once the runtime has made a reservation for m, the memory never moves
// again, so the reservation is m.memReserve.
func ReleaseMemory(m *Module) {
	c := m.Threads.memCleanup

	if c == nil || m.MemReserve == nil {
		return
	}
	c.Stop()
	m.Threads.memCleanup = nil
	reserve := m.MemReserve
	m.Memory, m.MemReserve, m.M = nil, nil, nil
	m.MemSize.Store(0)
	releaseLinearMemory(reserve)
}

// adoptCallerMemory returns the memory a constructor was handed, memSize
// bytes of which are the guest's, as the instance's memory; shared tells a
// shared memory, whose slice spans the whole memory handed in.
//
// Where memory is not guarded it is taken as it is. A mapping of
// linearmem's (SharedImage.Memory, MapMemory, ForkMemory) is taken in
// place: the pages past it fault, and those past memory.size are closed
// too, so that an access there traps; memory.grow opens them again as far
// as the mapping reaches (m.memReserve) and moves the memory into a
// reservation of the instance's own past that, as it moves a Go
// allocation: a mapping of a file has no file under its reservation's
// tail. The mapping stays its caller's to release. A shared
// memory's pages stay open as far as the mapping: other agents use them as
// memSize grows. Any other memory (a Go allocation) has nothing past it to
// fault on, so its first memSize bytes are copied into a reservation of the
// instance's own, which grows as far as the memory handed in; that memory
// is then no longer the guest's.
func AdoptCallerMemory(m *Module, memory []byte, memSize uint64, shared bool) []byte {
	if !guardedLinearMemory {
		return memory
	}
	if reserve, ok := linearMappingReservation(memory); ok {
		if linearMemoryInstanceLimit {

			m.MaxMem = min(m.MaxMem, uint64(len(reserve))-linearMemoryGuard)
		}
		if shared {
			return memory
		}
		if err := decommitLinearMemory(reserve, memSize, uint64(len(memory))); err != nil {
			panic("wasm2go: " + err.Error())
		}
		m.MemReserve = reserve[:len(memory)]
		return reserve[:memSize:memSize]
	}
	if memSize > linearMemoryLimit {
		panic("wasm2go: memory size exceeds the memory's limit")
	}
	open := memSize
	if shared {
		open = min(uint64(len(memory)), linearMemoryLimit)
	}
	mem, err := AdoptLinearMemory(m, open, uint64(len(memory)))
	if err != nil {
		panic("wasm2go: " + err.Error())
	}
	copy(mem, memory[:memSize])
	return mem
}

// memoryAccessTrap maps a value recovered at an export entry point: a memory
// fault inside m's guarded linear-memory reservation is a guest out-of-bounds
// access and becomes the wasm trap, any other fault is a host bug and is
// re-raised, and every other value passes through unchanged.
func MemoryAccessTrap(m *Module, r any) any {
	f, ok := r.(interface{ Addr() uintptr })
	if !ok {
		return r
	}
	if guardedLinearMemory && uint64(f.Addr()-uintptr(m.M)) < ReservationLimit(m)+linearMemoryGuard {
		return memoryOutOfBounds{}
	}
	panic(r)
}

// setPanicOnFault is debug.SetPanicOnFault for the generated entry points,
// which call it without importing runtime/debug next to parameters named
// after the module's imports.
func SetPanicOnFault(enabled bool) bool { return debug.SetPanicOnFault(enabled) }

// memoryGrow grows m.memory by n wasm pages (64 KiB each). Returns the
// previous page count, or -1 if the new size would exceed maxMem or
// wasmMemHardCap. n may be 0, which simply returns the current size.
//
// len(m.memory) must always equal the exact wasm memory size (memory.size
// and every bounds check depend on it), but the backing array is grown
// GEOMETRICALLY: a sequence of small memory.grow calls — which a C++ heap
// does constantly during start-up — would otherwise reallocate and recopy
// the whole linear memory on every page, i.e. O(n^2) total copying. Spare
// capacity makes the common grow a zero-copy reslice and amortizes the
// reallocations to O(n).
func MemoryGrow(m *Module, n int32) int32 {

	m.MemMu.Lock()
	defer m.MemMu.Unlock()
	cur := m.MemSize.Load()
	prev := int32(cur >> 16)
	if n == 0 {
		return prev
	}
	if n < 0 {
		return -1
	}
	want := cur + uint64(n)*65536
	if m.MaxMem != 0 && want > m.MaxMem {
		return -1
	}
	if want > WasmMemHardCap() {
		return -1
	}
	if m.MemShared {

		if want > uint64(len(m.Memory)) {
			return -1
		}
		m.MemSize.Store(want)
		return prev
	}
	if m.MemReserve != nil && want <= uint64(len(m.MemReserve)) {

		if err := commitLinearMemory(m.MemReserve, cur, want); err != nil {

			println("wasm2go: memory.grow:", err.Error())
			return -1
		}
		m.Memory = m.MemReserve[:want:want]
		m.MemSize.Store(want)
		return prev
	}
	if want <= uint64(cap(m.Memory)) {

		m.Memory = m.Memory[:want]
		m.MemSize.Store(want)
		return prev
	}

	newCap := uint64(cap(m.Memory)) * 2
	if newCap < want {
		newCap = want
	}
	if m.MaxMem != 0 && newCap > m.MaxMem {
		newCap = m.MaxMem
	}
	if newCap > WasmMemHardCap() {
		newCap = WasmMemHardCap()
	}

	grown, err := AdoptLinearMemory(m, want, newCap)
	if err != nil {

		println("wasm2go: memory.grow:", err.Error())
		return -1
	}
	copy(grown, m.Memory)
	m.Memory = grown
	m.MemSize.Store(want)

	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	return prev
}

// accessMemory runs f with the module's current linear memory while
// holding the same lock memoryGrow takes to mutate the memory slice
// header or relocate its backing array. It is the ONE safe way to
// touch linear memory from OUTSIDE the module's execution goroutine —
// e.g. a watchdog goroutine raising CPython's eval-breaker bit while
// an evaluation is running. For the duration of f the memory can
// neither be resliced nor relocated, so f's writes land in the array
// the guest observes; a grow that raced in just before blocks until f
// returns and then copies f's writes forward with the rest of the
// contents. Determinism notes for callers:
//
//   - f MUST NOT call back into the module or into memoryGrow — that
//     would self-deadlock.
//   - f should be short: a running guest blocks inside memory.grow
//     until f returns (ordinary guest loads/stores do not block).
//   - Bytes the guest reads or writes concurrently with f (that is
//     the point of an eval-breaker-style flag) are exchanged with
//     plain single-word accesses; keep such shared words
//     word-aligned and word-sized.
func AccessMemory(m *Module, f func(mem []byte)) {
	m.MemMu.Lock()
	defer m.MemMu.Unlock()
	f(m.Memory)
}

func F64_add(x, y float64) float64 { return float64(x + y) }
func F64_sub(x, y float64) float64 { return float64(x - y) }
func F64_mul(x, y float64) float64 { return float64(x * y) }
func F64_div(x, y float64) float64 { return float64(x / y) }

func F64_trunc(x float64) float64 { return math.Trunc(x) }

func F64_eq(x, y float64) int32 {
	if x == y {
		return 1
	}
	return 0
}
func F64_ne(x, y float64) int32 {
	if x != y {
		return 1
	}
	return 0
}
func F64_lt(x, y float64) int32 {
	if x < y {
		return 1
	}
	return 0
}
func F64_gt(x, y float64) int32 {
	if x > y {
		return 1
	}
	return 0
}
func F64_le(x, y float64) int32 {
	if x <= y {
		return 1
	}
	return 0
}
func F64_ge(x, y float64) int32 {
	if x >= y {
		return 1
	}
	return 0
}

func I64_extend_i32_s(x int32) int64 { return int64(x) }
func I64_extend_i32_u(x int32) int64 { return int64(uint32(x)) }

func F64_convert_i32_s(x int32) float64 { return float64(x) }
func F64_convert_i32_u(x int32) float64 { return float64(uint32(x)) }

func I64_reinterpret_f64(x float64) int64 { return int64(math.Float64bits(x)) }

func I32_extend8_s(x int32) int32 { return int32(int8(x)) }

// freshPagesMin is the least zero fill that fillZero hands back to the OS
// instead of writing: below it, the system call and the page faults that
// bring the pages back cost more than the writes they save. A function, as
// the helpers a module uses are taken with the functions they call.
func FreshPagesMin() int { return 1 << 20 }

// fillZero writes zeros over b, a part of m's memory. Writing a zero still
// gives the page memory of its own, so a large fill over a reservation the
// runtime made for m (private, anonymous memory) replaces its whole pages
// with fresh ones instead (zeroLinearPages): they read as zero and hold no
// memory until the guest touches them again. A start function that zeroes
// a large bss, for instance, then costs nothing. A shared memory is always
// written: the other agents use its pages while they would be replaced.
func FillZero(m *Module, b []byte) {
	if len(b) >= FreshPagesMin() && !m.MemShared && m.Threads != nil &&
		m.Threads.memCleanup != nil && zeroLinearPages(b) {
		return
	}
	clear(b)
}

func MemoryFill(m *Module, dst int32, val int32, n int32) {
	if n == 0 {
		return
	}
	end := uint64(uint32(dst)) + uint64(uint32(n))
	if end > m.MemSize.Load() {
		Wasm_trap_memfill_oob()
	}
	b := m.Memory[uint32(dst):uint32(end)]
	v := byte(val)

	if v == 0 {
		FillZero(m, b)
		return
	}
	b[0] = v
	for filled := 1; filled < len(b); filled *= 2 {
		copy(b[filled:], b[:filled])
	}
}

func MemoryCopy(m *Module, dst int32, src int32, n int32) {
	if n == 0 {
		return
	}
	srcEnd := uint64(uint32(src)) + uint64(uint32(n))
	dstEnd := uint64(uint32(dst)) + uint64(uint32(n))
	if size := m.MemSize.Load(); srcEnd > size || dstEnd > size {
		Wasm_trap_memcopy_oob()
	}
	copy(m.Memory[uint32(dst):uint32(dstEnd)], m.Memory[uint32(src):uint32(srcEnd)])
}

// stopAgents ends the waits of m's agents on its memory with end, the end of
// the instance (threadPool.stop). The WASI host calls it when the instance
// ends.
func StopAgents(m *Module, end any) { m.Threads.stop(end) }

// onAgentEnd has ended told of each agent of m's instance whose goroutine has
// returned, with the agent's module, once it has: the WASI host forgets the
// thread then. The last call's ended is the one.
func OnAgentEnd(m *Module, ended func(agent *Module)) {
	m.Threads.parkMu.Lock()
	defer m.Threads.parkMu.Unlock()
	m.Threads.ended = ended
}

var spinAgents int32
var spinOversubscribed uint32

type ThreadPool struct {
	nextTID atomic.Int32
	wg      sync.WaitGroup

	parkMu sync.Mutex
	parked map[uint64][]chan struct{}
	// end is what the instance ended with once it has (stop): the waits on
	// its memory end with it. Guarded by parkMu.
	end any
	// ended is told of each agent whose goroutine has returned
	// (onAgentEnd). Guarded by parkMu.
	ended func(agent *Module)
	// parkedHook, when not nil, is told the address of each wait once it is
	// parked: a test's notice that a waiter is there to be released.
	parkedHook chan<- uint64
	// memCleanup releases the reservation the runtime made for the
	// instance's memory once neither the Module nor an agent copy of it is
	// reachable (adoptLinearMemory); releaseMemory stops it when it gives
	// the reservation back first, so that it cannot unmap a later mapping
	// at the same address. Nil when the runtime made no reservation, or
	// once it has been given back.
	memCleanup *runtime.Cleanup
}

// stop ends the waits of the agents on the memory once the instance has
// ended with end, the panic value its threads unwind with: every parked
// waiter is released, and a wait that is released or begins from then on
// panics with end. The first end is the one.
func (p *ThreadPool) stop(end any) {
	p.parkMu.Lock()
	defer p.parkMu.Unlock()
	if p.end != nil {
		return
	}
	p.end = end
	for _, waiters := range p.parked {
		for _, ch := range waiters {
			close(ch)
		}
	}
	p.parked = nil
}

// endIfStopped panics with the end of the instance once it has ended (stop).
func (p *ThreadPool) endIfStopped() {
	p.parkMu.Lock()
	end := p.end
	p.parkMu.Unlock()
	if end != nil {
		panic(end)
	}
}

// agentEnded tells the ended of onAgentEnd, if any, of agent, whose goroutine
// is returning.
func (p *ThreadPool) agentEnded(agent *Module) {
	p.parkMu.Lock()
	ended := p.ended
	p.parkMu.Unlock()
	if ended != nil {
		ended(agent)
	}
}

// wake releases up to count waiters on ea and reports how many it woke.
func (p *ThreadPool) wake(ea uint64, count int32) int32 {
	p.parkMu.Lock()
	defer p.parkMu.Unlock()
	waiters := p.parked[ea]
	n := int32(len(waiters))
	if count >= 0 && count < n {
		n = count
	}
	for _, ch := range waiters[:n] {
		close(ch)
	}
	if int(n) == len(waiters) {
		delete(p.parked, ea)
	} else {
		p.parked[ea] = waiters[n:]
	}
	return n
}
// memoryOutOfBounds is the trap value of every out-of-bounds linear-memory
// access: a wasm32 access faulting in its guard reservation, a memory64
// access past its memory, and the range checks of the bulk, atomic and SIMD
// helpers. It is an error: Inv_* entry points wrap it (%w) into the error
// they return, and direct exports and constructors panic with it. The type
// is unexported, so only code inside the generated package can name it;
// there all its values are equal and compare with == or errors.Is.
type memoryOutOfBounds struct{}
type MemoryOutOfBounds = memoryOutOfBounds

func (memoryOutOfBounds) Error() string { return "wasm: memory access out of bounds" }

// SaveGlobals returns the module's mutable globals, in a form that can be handed back
// to RestoreGlobals. It is how a snapshot of an instance captures the state that does not
// live in linear memory.
func SaveGlobals(m *Module) []uint64 {
	g := make([]uint64, 0)
	return g
}

// RestoreGlobals puts a snapshot's globals back. A snapshot from a different module (or a
// different build of the same one) has a different global count; rather than
// index out of bounds, take what fits and leave the rest at their declared
// initializers.
func RestoreGlobals(m *Module, g []uint64) {
	if len(g) != 0 {
		return
	}
}
