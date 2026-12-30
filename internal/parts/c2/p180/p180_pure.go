//go:build !arm64 && !amd64

package p180

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179"
	"unsafe"
)

func Fn272(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn305(m, a+9, l0, l1, l2)
	return b
}
func Fn313(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn314(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn417(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+771264)
	return b
}
func Fn459(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn492(m, a+100, l0, l1, l2)
	return b
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn492(m, a+102, l0, l1, l2)
	return b
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn492(m, a+104, l0, l1, l2)
	return b
}
func Fn505(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn506(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn589(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+773784)
	return b
}
func Fn614(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn615(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn616(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn713(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+775544)
	return b
}
func Fn740(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+775632)
	return b
}
func Fn772(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn809(m, a+277, l0, l1, l2)
	return b
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn809(m, a+279, l0, l1, l2)
	return b
}
func Fn817(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn818(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn890(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+777744)
	return b
}
func Fn914(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn915(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn916(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn965(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+778780)
	return b
}
func Fn1001(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1036(m, a+400, l0, l1, l2)
	return b
}
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1036(m, a+402, l0, l1, l2)
	return b
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1036(m, a+404, l0, l1, l2)
	return b
}
func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1036(m, a+406, l0, l1, l2)
	return b
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1036(m, a+408, l0, l1, l2)
	return b
}
func Fn1059(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1060(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1134(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+781360)
	return b
}
func Fn1156(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1157(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1158(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1188(m *base.Module) {
	a := m.M
	var c, b, d, e, f int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
a:
	e = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn1204(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+782336)
	return b
}
func Fn1233(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1234(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1235(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1284(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+783404)
	return b
}
func Fn1309(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1310(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1311(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1317(m *base.Module, l0 int32) int32 {
	Fn1311(m, l0)
	return 0
}
func Fn1349(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+784284)
	return b
}
func Fn1355(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+784368)
	return b
}
func Fn1362(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+784464)
	return b
}
func Fn1390(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1397(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1398(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1404(m *base.Module, l0 int32) int32 {
	Fn1398(m, l0)
	return 0
}
func Fn1456(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+786184)
	return b
}
func Fn1465(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+786272)
	return b
}
func Fn1494(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1501(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1502(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1508(m *base.Module, l0 int32) int32 {
	Fn1502(m, l0)
	return 0
}
func Fn1586(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+788208)
	return b
}
func Fn1621(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1656(m, a+748, l0, l1, l2)
	return b
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1656(m, a+750, l0, l1, l2)
	return b
}
func Fn1664(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1665(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1671(m *base.Module, l0 int32) int32 {
	Fn1665(m, l0)
	return 0
}
func Fn1747(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+790736)
	return b
}
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1770(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1771(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1777(m *base.Module, l0 int32) int32 {
	Fn1771(m, l0)
	return 0
}
func Fn1816(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+791688)
	return b
}
func Fn1843(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1850(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1851(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1857(m *base.Module, l0 int32) int32 {
	Fn1851(m, l0)
	return 0
}
func Fn1888(m *base.Module) {
	a := m.M
	var c, b, d, e, f int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
a:
	e = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn1893(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+792808)
	return b
}
func Fn1922(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1929(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1930(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1936(m *base.Module, l0 int32) int32 {
	Fn1930(m, l0)
	return 0
}
func Fn1971(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+793952)
	return b
}
func Fn2002(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2009(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2010(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2016(m *base.Module, l0 int32) int32 {
	Fn2010(m, l0)
	return 0
}
func Fn2056(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+795232)
	return b
}
func Fn2098(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2134(m, a+1023, l0, l1, l2)
	return b
}
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2134(m, a+1025, l0, l1, l2)
	return b
}
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2134(m, a+1027, l0, l1, l2)
	return b
}
func Fn2148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2134(m, a+1029, l0, l1, l2)
	return b
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2134(m, a+1031, l0, l1, l2)
	return b
}
func Fn2158(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2159(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2165(m *base.Module, l0 int32) int32 {
	Fn2159(m, l0)
	return 0
}
func Fn2229(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+798132)
	return b
}
func Fn2250(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn2251(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2252(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2258(m *base.Module, l0 int32) int32 {
	Fn2252(m, l0)
	return 0
}
func Fn2288(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+798976)
	return b
}
func Fn2319(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn2348(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2354(m, a+1159, l0, l1, l2)
	return b
}
func Fn2359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2354(m, a+1161, l0, l1, l2)
	return b
}
func Fn2362(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2363(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2369(m *base.Module, l0 int32) int32 {
	Fn2363(m, l0)
	return 0
}
func Fn2418(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+800704)
	return b
}
func Fn2454(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn2483(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2489(m, a+1222, l0, l1, l2)
	return b
}
func Fn2494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2489(m, a+1224, l0, l1, l2)
	return b
}
func Fn2497(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2498(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2504(m *base.Module, l0 int32) int32 {
	Fn2498(m, l0)
	return 0
}
func Fn2577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn2618(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+803568)
	return b
}
func Fn2644(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn2646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2651(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2652(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2658(m *base.Module, l0 int32) int32 {
	Fn2652(m, l0)
	return 0
}
func Fn2691(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+804680)
	return b
}
func Fn2724(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn2753(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2758(m, a+1381, l0, l1, l2)
	return b
}
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2758(m, a+1383, l0, l1, l2)
	return b
}
func Fn2769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2758(m, a+1385, l0, l1, l2)
	return b
}
func Fn2772(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2773(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2779(m *base.Module, l0 int32) int32 {
	Fn2773(m, l0)
	return 0
}
func Fn2829(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+806616)
	return b
}
func Fn2862(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn2895(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2911(m, a+1450, l0, l1, l2)
	return b
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2911(m, a+1452, l0, l1, l2)
	return b
}
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2911(m, a+1454, l0, l1, l2)
	return b
}
func Fn2925(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2926(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2932(m *base.Module, l0 int32) int32 {
	Fn2926(m, l0)
	return 0
}
func Fn2960(m *base.Module) {
	a := m.M
	var c, b, d, e, f int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
a:
	e = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn2975(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+808752)
	return b
}
func Fn2991(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn2992(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2993(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2999(m *base.Module, l0 int32) int32 {
	Fn2993(m, l0)
	return 0
}
func Fn3023(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+809564)
	return b
}
func Fn3042(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn3043(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3044(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3050(m *base.Module, l0 int32) int32 {
	Fn3044(m, l0)
	return 0
}
func Fn3083(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+810420)
	return b
}
func Fn3104(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn3105(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3106(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3112(m *base.Module, l0 int32) int32 {
	Fn3106(m, l0)
	return 0
}
func Fn3138(m *base.Module) {
	a := m.M
	var c, b, d, e, f int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
a:
	e = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn3145(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+811240)
	return b
}
func Fn3161(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+811328)
	return b
}
func Fn3200(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn3229(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3235(m, a+1632, l0, l1, l2)
	return b
}
func Fn3241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3235(m, a+1634, l0, l1, l2)
	return b
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3235(m, a+1636, l0, l1, l2)
	return b
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3235(m, a+1638, l0, l1, l2)
	return b
}
func Fn3258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3235(m, a+1640, l0, l1, l2)
	return b
}
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3235(m, a+1642, l0, l1, l2)
	return b
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3235(m, a+1644, l0, l1, l2)
	return b
}
func Fn3271(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3272(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3278(m *base.Module, l0 int32) int32 {
	Fn3272(m, l0)
	return 0
}
func Fn3424(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+815196)
	return b
}
func Fn3470(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn3500(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn3504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3506(m, a+1790, l0, l1, l2)
	return b
}
func Fn3511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3506(m, a+1792, l0, l1, l2)
	return b
}
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3506(m, a+1794, l0, l1, l2)
	return b
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3506(m, a+1796, l0, l1, l2)
	return b
}
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3506(m, a+1798, l0, l1, l2)
	return b
}
func Fn3532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3506(m, a+1800, l0, l1, l2)
	return b
}
func Fn3537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3506(m, a+1802, l0, l1, l2)
	return b
}
func Fn3540(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3541(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3547(m *base.Module, l0 int32) int32 {
	Fn3541(m, l0)
	return 0
}
func Fn3762(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+820624)
	return b
}
func Fn3791(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn3821(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3827(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3828(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3834(m *base.Module, l0 int32) int32 {
	Fn3828(m, l0)
	return 0
}
func Fn3902(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+822356)
	return b
}
func Fn3931(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn3961(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3966(m, a+2071, l0, l1, l2)
	return b
}
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3966(m, a+2073, l0, l1, l2)
	return b
}
func Fn3974(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3975(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3981(m *base.Module, l0 int32) int32 {
	Fn3975(m, l0)
	return 0
}
func Fn4078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn4089(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+825120)
	return b
}
func Fn4131(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn4161(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4167(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4168(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4174(m *base.Module, l0 int32) int32 {
	Fn4168(m, l0)
	return 0
}
func Fn4322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn4360(m *base.Module) {
	a := m.M
	var c, b, d, e, f int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
a:
	e = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn4417(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+829248)
	return b
}
func Fn4439(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn4440(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4441(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4447(m *base.Module, l0 int32) int32 {
	Fn4441(m, l0)
	return 0
}
func Fn4483(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+830088)
	return b
}
func Fn4511(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn4541(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4546(m, a+2394, l0, l1, l2)
	return b
}
func Fn4551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4546(m, a+2396, l0, l1, l2)
	return b
}
func Fn4554(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4555(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4561(m *base.Module, l0 int32) int32 {
	Fn4555(m, l0)
	return 0
}
func Fn4626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn4631(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+831992)
	return b
}
func Fn4659(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn4661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4666(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4667(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4673(m *base.Module, l0 int32) int32 {
	Fn4667(m, l0)
	return 0
}
func Fn4720(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+833120)
	return b
}
func Fn4743(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn4744(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4745(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4751(m *base.Module, l0 int32) int32 {
	Fn4745(m, l0)
	return 0
}
func Fn4779(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+833956)
	return b
}
func Fn4800(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn4801(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4802(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4808(m *base.Module, l0 int32) int32 {
	Fn4802(m, l0)
	return 0
}
func Fn4853(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+834932)
	return b
}
func Fn4883(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn4913(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4919(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4920(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4926(m *base.Module, l0 int32) int32 {
	Fn4920(m, l0)
	return 0
}
func Fn4978(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+836512)
	return b
}
func Fn5013(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn5043(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5048(m, a+2639, l0, l1, l2)
	return b
}
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5048(m, a+2641, l0, l1, l2)
	return b
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5048(m, a+2643, l0, l1, l2)
	return b
}
func Fn5065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5048(m, a+2645, l0, l1, l2)
	return b
}
func Fn5068(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5069(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5075(m *base.Module, l0 int32) int32 {
	Fn5069(m, l0)
	return 0
}
func Fn5162(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+839376)
	return b
}
func Fn5189(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn5190(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5191(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5197(m *base.Module, l0 int32) int32 {
	Fn5191(m, l0)
	return 0
}
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5279(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+840592)
	return b
}
func Fn5306(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn5307(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5308(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5314(m *base.Module, l0 int32) int32 {
	Fn5308(m, l0)
	return 0
}
func Fn5366(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+841604)
	return b
}
func Fn5400(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn5431(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5437(m, a+2832, l0, l1, l2)
	return b
}
func Fn5436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5437(m, a+2834, l0, l1, l2)
	return b
}
func Fn5448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5437(m, a+2836, l0, l1, l2)
	return b
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5437(m, a+2838, l0, l1, l2)
	return b
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5437(m, a+2840, l0, l1, l2)
	return b
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5437(m, a+2842, l0, l1, l2)
	return b
}
func Fn5467(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5468(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5474(m *base.Module, l0 int32) int32 {
	Fn5468(m, l0)
	return 0
}
func Fn5550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5561(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+844632)
	return b
}
func Fn5584(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn5585(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5586(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5592(m *base.Module, l0 int32) int32 {
	Fn5586(m, l0)
	return 0
}
func Fn5628(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+845492)
	return b
}
func Fn5691(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn5722(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2974, l0, l1, l2)
	return b
}
func Fn5727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2976, l0, l1, l2)
	return b
}
func Fn5740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2978, l0, l1, l2)
	return b
}
func Fn5746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2980, l0, l1, l2)
	return b
}
func Fn5752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2982, l0, l1, l2)
	return b
}
func Fn5756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2984, l0, l1, l2)
	return b
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2986, l0, l1, l2)
	return b
}
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2988, l0, l1, l2)
	return b
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2990, l0, l1, l2)
	return b
}
func Fn5779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2992, l0, l1, l2)
	return b
}
func Fn5784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2994, l0, l1, l2)
	return b
}
func Fn5788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2996, l0, l1, l2)
	return b
}
func Fn5795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+2998, l0, l1, l2)
	return b
}
func Fn5801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+3000, l0, l1, l2)
	return b
}
func Fn5806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+3002, l0, l1, l2)
	return b
}
func Fn5811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+3004, l0, l1, l2)
	return b
}
func Fn5816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+3006, l0, l1, l2)
	return b
}
func Fn5822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+3008, l0, l1, l2)
	return b
}
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+3010, l0, l1, l2)
	return b
}
func Fn5833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+3012, l0, l1, l2)
	return b
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+3014, l0, l1, l2)
	return b
}
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5728(m, a+3016, l0, l1, l2)
	return b
}
func Fn5846(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5847(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5853(m *base.Module, l0 int32) int32 {
	Fn5847(m, l0)
	return 0
}
func Fn6017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn6149(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+855608)
	return b
}
func Fn6169(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn6170(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6171(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6177(m *base.Module, l0 int32) int32 {
	Fn6171(m, l0)
	return 0
}
func Fn6202(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+856428)
	return b
}
func Fn6238(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn6267(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6272(m, a+3377, l0, l1, l2)
	return b
}
func Fn6278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6272(m, a+3379, l0, l1, l2)
	return b
}
func Fn6281(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6282(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6288(m *base.Module, l0 int32) int32 {
	Fn6282(m, l0)
	return 0
}
func Fn6312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn6352(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+858272)
	return b
}
func Fn6388(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn6390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6394(m, a+3447, l0, l1, l2)
	return b
}
func Fn6400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6394(m, a+3449, l0, l1, l2)
	return b
}
func Fn6404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6394(m, a+3451, l0, l1, l2)
	return b
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6394(m, a+3453, l0, l1, l2)
	return b
}
func Fn6418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6394(m, a+3455, l0, l1, l2)
	return b
}
func Fn6424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6394(m, a+3457, l0, l1, l2)
	return b
}
func Fn6427(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6428(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6434(m *base.Module, l0 int32) int32 {
	Fn6428(m, l0)
	return 0
}
func Fn6498(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+860952)
	return b
}
func Fn6533(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn6564(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6570(m, a+3543, l0, l1, l2)
	return b
}
func Fn6575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6570(m, a+3545, l0, l1, l2)
	return b
}
func Fn6580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6570(m, a+3547, l0, l1, l2)
	return b
}
func Fn6585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6570(m, a+3549, l0, l1, l2)
	return b
}
func Fn6589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6570(m, a+3551, l0, l1, l2)
	return b
}
func Fn6594(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6595(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6601(m *base.Module, l0 int32) int32 {
	Fn6595(m, l0)
	return 0
}
func Fn6670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn6707(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+864064)
	return b
}
func Fn6737(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn6767(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6773(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6774(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6780(m *base.Module, l0 int32) int32 {
	Fn6774(m, l0)
	return 0
}
func Fn6837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn6838(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+865736)
	return b
}
func Fn6873(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn6903(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6909(m, a+3716, l0, l1, l2)
	return b
}
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6909(m, a+3718, l0, l1, l2)
	return b
}
func Fn6919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6909(m, a+3720, l0, l1, l2)
	return b
}
func Fn6924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6909(m, a+3722, l0, l1, l2)
	return b
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6909(m, a+3724, l0, l1, l2)
	return b
}
func Fn6932(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6933(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6939(m *base.Module, l0 int32) int32 {
	Fn6933(m, l0)
	return 0
}
func Fn6995(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+868192)
	return b
}
func Fn7019(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7020(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7021(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7027(m *base.Module, l0 int32) int32 {
	Fn7021(m, l0)
	return 0
}
func Fn7060(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+869016)
	return b
}
func Fn7089(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7090(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7091(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7097(m *base.Module, l0 int32) int32 {
	Fn7091(m, l0)
	return 0
}
func Fn7141(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+870028)
	return b
}
func Fn7164(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7165(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7166(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7172(m *base.Module, l0 int32) int32 {
	Fn7166(m, l0)
	return 0
}
func Fn7221(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+871000)
	return b
}
func Fn7246(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7253(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7254(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7260(m *base.Module, l0 int32) int32 {
	Fn7254(m, l0)
	return 0
}
func Fn7305(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+872152)
	return b
}
func Fn7338(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7345(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7346(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7352(m *base.Module, l0 int32) int32 {
	Fn7346(m, l0)
	return 0
}
func Fn7414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn7443(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+874000)
	return b
}
func Fn7471(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7502(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7508(m, a+4031, l0, l1, l2)
	return b
}
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7508(m, a+4033, l0, l1, l2)
	return b
}
func Fn7519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7508(m, a+4035, l0, l1, l2)
	return b
}
func Fn7522(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7523(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7529(m *base.Module, l0 int32) int32 {
	Fn7523(m, l0)
	return 0
}
func Fn7633(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+876552)
	return b
}
func Fn7652(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7659(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7660(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7666(m *base.Module, l0 int32) int32 {
	Fn7660(m, l0)
	return 0
}
func Fn7709(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+877600)
	return b
}
func Fn7732(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7733(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7734(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7740(m *base.Module, l0 int32) int32 {
	Fn7734(m, l0)
	return 0
}
func Fn7789(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+878592)
	return b
}
func Fn7814(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7815(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7816(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7822(m *base.Module, l0 int32) int32 {
	Fn7816(m, l0)
	return 0
}
func Fn7859(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+879512)
	return b
}
func Fn7909(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn7940(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7944(m, a+4244, l0, l1, l2)
	return b
}
func Fn7949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7944(m, a+4246, l0, l1, l2)
	return b
}
func Fn7954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7944(m, a+4248, l0, l1, l2)
	return b
}
func Fn7958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7944(m, a+4250, l0, l1, l2)
	return b
}
func Fn7964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7944(m, a+4252, l0, l1, l2)
	return b
}
func Fn7969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7944(m, a+4254, l0, l1, l2)
	return b
}
func Fn7974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7944(m, a+4256, l0, l1, l2)
	return b
}
func Fn7979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7944(m, a+4258, l0, l1, l2)
	return b
}
func Fn7984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7944(m, a+4260, l0, l1, l2)
	return b
}
func Fn7987(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7988(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7994(m *base.Module, l0 int32) int32 {
	Fn7988(m, l0)
	return 0
}
func Fn8088(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+883312)
	return b
}
func Fn8119(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn8121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8126(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8127(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8133(m *base.Module, l0 int32) int32 {
	Fn8127(m, l0)
	return 0
}
func Fn8172(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+884408)
	return b
}
func Fn8204(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn8205(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8206(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8212(m *base.Module, l0 int32) int32 {
	Fn8206(m, l0)
	return 0
}
func Fn8252(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+885424)
	return b
}
func Fn8307(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn8338(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8344(m, a+4465, l0, l1, l2)
	return b
}
func Fn8343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8344(m, a+4467, l0, l1, l2)
	return b
}
func Fn8351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8344(m, a+4469, l0, l1, l2)
	return b
}
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8344(m, a+4471, l0, l1, l2)
	return b
}
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8344(m, a+4473, l0, l1, l2)
	return b
}
func Fn8369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8344(m, a+4475, l0, l1, l2)
	return b
}
func Fn8378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8344(m, a+4477, l0, l1, l2)
	return b
}
func Fn8382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8344(m, a+4479, l0, l1, l2)
	return b
}
func Fn8389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8344(m, a+4481, l0, l1, l2)
	return b
}
func Fn8392(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8393(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8399(m *base.Module, l0 int32) int32 {
	Fn8393(m, l0)
	return 0
}
func Fn8438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn8516(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+890744)
	return b
}
func Fn8556(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn8586(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8592(m, a+4616, l0, l1, l2)
	return b
}
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8592(m, a+4618, l0, l1, l2)
	return b
}
func Fn8603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8592(m, a+4620, l0, l1, l2)
	return b
}
func Fn8607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8592(m, a+4622, l0, l1, l2)
	return b
}
func Fn8613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8592(m, a+4624, l0, l1, l2)
	return b
}
func Fn8618(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8619(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8625(m *base.Module, l0 int32) int32 {
	Fn8619(m, l0)
	return 0
}
func Fn8702(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+893820)
	return b
}
func Fn8747(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn8778(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4736, l0, l1, l2)
	return b
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4738, l0, l1, l2)
	return b
}
func Fn8791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4740, l0, l1, l2)
	return b
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4742, l0, l1, l2)
	return b
}
func Fn8807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4744, l0, l1, l2)
	return b
}
func Fn8812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4746, l0, l1, l2)
	return b
}
func Fn8818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4748, l0, l1, l2)
	return b
}
func Fn8823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4750, l0, l1, l2)
	return b
}
func Fn8828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4752, l0, l1, l2)
	return b
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8784(m, a+4754, l0, l1, l2)
	return b
}
func Fn8836(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8837(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8843(m *base.Module, l0 int32) int32 {
	Fn8837(m, l0)
	return 0
}
func Fn8847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn8855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn8877(m *base.Module) {
	a := m.M
	var c, b, d, e, f int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
a:
	e = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn8998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn9101(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+900184)
	return b
}
func Fn9136(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn9138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9142(m, a+4992, l0, l1, l2)
	return b
}
func Fn9146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn9148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9142(m, a+4994, l0, l1, l2)
	return b
}
func Fn9151(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9152(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9158(m *base.Module, l0 int32) int32 {
	Fn9152(m, l0)
	return 0
}
func Fn9162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn9170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn9308(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+903064)
	return b
}
func Fn9336(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn9337(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9338(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9344(m *base.Module, l0 int32) int32 {
	Fn9338(m, l0)
	return 0
}
func Fn9348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn9356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn9382(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+904176)
	return b
}
func Fn9401(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn9402(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9403(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9409(m *base.Module, l0 int32) int32 {
	Fn9403(m, l0)
	return 0
}
func Fn9413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn9422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn9446(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+904988)
	return b
}
func Fn9479(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn9509(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9515(m, a+5190, l0, l1, l2)
	return b
}
func Fn9520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9515(m, a+5192, l0, l1, l2)
	return b
}
func Fn9525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9515(m, a+5194, l0, l1, l2)
	return b
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9515(m, a+5196, l0, l1, l2)
	return b
}
func Fn9535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9515(m, a+5198, l0, l1, l2)
	return b
}
func Fn9538(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9539(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9545(m *base.Module, l0 int32) int32 {
	Fn9539(m, l0)
	return 0
}
func Fn9549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn9557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn9596(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+907492)
	return b
}
func Fn9643(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn9673(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn9676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9678(m, a+5274, l0, l1, l2)
	return b
}
func Fn9682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn9684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9678(m, a+5276, l0, l1, l2)
	return b
}
func Fn9690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9678(m, a+5278, l0, l1, l2)
	return b
}
func Fn9696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9678(m, a+5280, l0, l1, l2)
	return b
}
func Fn9699(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9700(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9706(m *base.Module, l0 int32) int32 {
	Fn9700(m, l0)
	return 0
}
func Fn9710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn9718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn9885(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+912000)
	return b
}
func Fn9895(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+912096)
	return b
}
func Fn9917(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn9948(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9954(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9955(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9961(m *base.Module, l0 int32) int32 {
	Fn9955(m, l0)
	return 0
}
func Fn9965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn9973(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn10001(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+913592)
	return b
}
func Fn10038(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn10068(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10074(m, a+5512, l0, l1, l2)
	return b
}
func Fn10079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10074(m, a+5514, l0, l1, l2)
	return b
}
func Fn10085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10074(m, a+5516, l0, l1, l2)
	return b
}
func Fn10089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10074(m, a+5518, l0, l1, l2)
	return b
}
func Fn10096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10074(m, a+5520, l0, l1, l2)
	return b
}
func Fn10101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10074(m, a+5522, l0, l1, l2)
	return b
}
func Fn10105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10074(m, a+5524, l0, l1, l2)
	return b
}
func Fn10111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10074(m, a+5526, l0, l1, l2)
	return b
}
func Fn10116(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10117(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10123(m *base.Module, l0 int32) int32 {
	Fn10117(m, l0)
	return 0
}
func Fn10127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn10135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn10212(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+917376)
	return b
}
func Fn10262(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn10293(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5644, l0, l1, l2)
	return b
}
func Fn10302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5646, l0, l1, l2)
	return b
}
func Fn10307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5648, l0, l1, l2)
	return b
}
func Fn10311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5650, l0, l1, l2)
	return b
}
func Fn10317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5652, l0, l1, l2)
	return b
}
func Fn10321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5654, l0, l1, l2)
	return b
}
func Fn10327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5656, l0, l1, l2)
	return b
}
func Fn10332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5658, l0, l1, l2)
	return b
}
func Fn10337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5660, l0, l1, l2)
	return b
}
func Fn10342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10297(m, a+5662, l0, l1, l2)
	return b
}
func Fn10345(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10346(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10352(m *base.Module, l0 int32) int32 {
	Fn10346(m, l0)
	return 0
}
func Fn10356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn10364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn10446(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+921344)
	return b
}
func Fn10477(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn10478(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10479(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10485(m *base.Module, l0 int32) int32 {
	Fn10479(m, l0)
	return 0
}
func Fn10489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn10497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn10535(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+922360)
	return b
}
func Fn10580(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn10610(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10616(m, a+5813, l0, l1, l2)
	return b
}
func Fn10615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10616(m, a+5815, l0, l1, l2)
	return b
}
func Fn10627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10616(m, a+5817, l0, l1, l2)
	return b
}
func Fn10633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10616(m, a+5819, l0, l1, l2)
	return b
}
func Fn10637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10616(m, a+5821, l0, l1, l2)
	return b
}
func Fn10643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10616(m, a+5823, l0, l1, l2)
	return b
}
func Fn10646(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10647(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10653(m *base.Module, l0 int32) int32 {
	Fn10647(m, l0)
	return 0
}
func Fn10657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn10665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn10738(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+925732)
	return b
}
func Fn10765(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn10766(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10767(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10773(m *base.Module, l0 int32) int32 {
	Fn10767(m, l0)
	return 0
}
func Fn10777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn10785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn10849(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+926696)
	return b
}
func Fn10880(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn10882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10886(m, a+5965, l0, l1, l2)
	return b
}
func Fn10892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10886(m, a+5967, l0, l1, l2)
	return b
}
func Fn10898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10886(m, a+5969, l0, l1, l2)
	return b
}
func Fn10901(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10902(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10908(m *base.Module, l0 int32) int32 {
	Fn10902(m, l0)
	return 0
}
func Fn10912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn10920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn10968(m *base.Module) {
	a := m.M
	var c, b, d, e, f int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
a:
	e = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn10987(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+928500)
	return b
}
func Fn11026(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn11056(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn11060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11062(m, a+6031, l0, l1, l2)
	return b
}
func Fn11061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn11067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11062(m, a+6033, l0, l1, l2)
	return b
}
func Fn11072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11062(m, a+6035, l0, l1, l2)
	return b
}
func Fn11076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn11078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11062(m, a+6037, l0, l1, l2)
	return b
}
func Fn11083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11062(m, a+6039, l0, l1, l2)
	return b
}
func Fn11086(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11087(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11093(m *base.Module, l0 int32) int32 {
	Fn11087(m, l0)
	return 0
}
func Fn11097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn11105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn11157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn11176(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+931376)
	return b
}
func Fn11210(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn11242(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11247(m, a+6128, l0, l1, l2)
	return b
}
func Fn11252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11247(m, a+6130, l0, l1, l2)
	return b
}
func Fn11257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11247(m, a+6132, l0, l1, l2)
	return b
}
func Fn11262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11247(m, a+6134, l0, l1, l2)
	return b
}
func Fn11265(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11266(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11272(m *base.Module, l0 int32) int32 {
	Fn11266(m, l0)
	return 0
}
func Fn11276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn11284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn11334(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+933784)
	return b
}
func Fn11364(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn11393(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11398(m, a+6214, l0, l1, l2)
	return b
}
func Fn11403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11398(m, a+6216, l0, l1, l2)
	return b
}
func Fn11406(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11407(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11413(m *base.Module, l0 int32) int32 {
	Fn11407(m, l0)
	return 0
}
func Fn11417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn11425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
func Fn11474(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+936020)
	return b
}
func Fn11518(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115164)
	return b
}
func Fn11549(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn11553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11555(m, a+6305, l0, l1, l2)
	return b
}
func Fn11554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn11559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn11561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11555(m, a+6307, l0, l1, l2)
	return b
}
func Fn11566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11555(m, a+6309, l0, l1, l2)
	return b
}
func Fn11571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11555(m, a+6311, l0, l1, l2)
	return b
}
func Fn11576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11555(m, a+6313, l0, l1, l2)
	return b
}
func Fn11581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11555(m, a+6315, l0, l1, l2)
	return b
}
func Fn11586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11555(m, a+6317, l0, l1, l2)
	return b
}
func Fn11591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11555(m, a+6319, l0, l1, l2)
	return b
}
func Fn11594(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11595(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11601(m *base.Module, l0 int32) int32 {
	Fn11595(m, l0)
	return 0
}
func Fn11605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
func Fn11613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G5
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < a {
	} else {
		d = m.G5
		*(*int32)(unsafe.Add(b, uint32(d))) = a + 1
	}
	e = m.G5
	return e
}
