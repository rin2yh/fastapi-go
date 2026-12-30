//go:build !arm64 && !amd64

package p151

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p150"
	"unsafe"
)

func Fn243(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+632480)
	return b
}
func Fn271(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn278(m *base.Module, l0 int32) {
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
	Fn279(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn285(m *base.Module, l0 int32) int32 {
	Fn279(m, l0)
	return 0
}
func Fn324(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+633712)
	return b
}
func Fn355(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn385(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn391(m, a+53, l0, l1, l2)
	return b
}
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn391(m, a+55, l0, l1, l2)
	return b
}
func Fn399(m *base.Module, l0 int32) {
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
	Fn400(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn406(m *base.Module, l0 int32) int32 {
	Fn400(m, l0)
	return 0
}
func Fn463(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+635524)
	return b
}
func Fn490(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn520(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn525(m, a+120, l0, l1, l2)
	return b
}
func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn525(m, a+122, l0, l1, l2)
	return b
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn525(m, a+124, l0, l1, l2)
	return b
}
func Fn538(m *base.Module, l0 int32) {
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
	Fn539(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn545(m *base.Module, l0 int32) int32 {
	Fn539(m, l0)
	return 0
}
func Fn624(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+637944)
	return b
}
func Fn630(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+638032)
	return b
}
func Fn660(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn694(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn699(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn700(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn701(m, b)
	a = m.M
	return c
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn667(m, b, l1, l2)
	a = m.M
	return c
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn710(m, a+210, l0, l1, l2)
	return b
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn710(m, a+212, l0, l1, l2)
	return b
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn710(m, a+214, l0, l1, l2)
	return b
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn710(m, a+216, l0, l1, l2)
	return b
}
func Fn728(m *base.Module, l0 int32) {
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
	Fn729(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn735(m *base.Module, l0 int32) int32 {
	Fn729(m, l0)
	return 0
}
func Fn788(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+640912)
	return b
}
func Fn794(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+641008)
	return b
}
func Fn825(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn854(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn859(m, a+303, l0, l1, l2)
	return b
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn859(m, a+305, l0, l1, l2)
	return b
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn859(m, a+307, l0, l1, l2)
	return b
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn859(m, a+309, l0, l1, l2)
	return b
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn859(m, a+311, l0, l1, l2)
	return b
}
func Fn882(m *base.Module, l0 int32) {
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
	Fn883(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn889(m *base.Module, l0 int32) int32 {
	Fn883(m, l0)
	return 0
}
func Fn944(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+643560)
	return b
}
func Fn980(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn1010(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1016(m, a+395, l0, l1, l2)
	return b
}
func Fn1020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1016(m, a+397, l0, l1, l2)
	return b
}
func Fn1027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1016(m, a+399, l0, l1, l2)
	return b
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1016(m, a+401, l0, l1, l2)
	return b
}
func Fn1035(m *base.Module, l0 int32) {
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
	Fn1036(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1042(m *base.Module, l0 int32) int32 {
	Fn1036(m, l0)
	return 0
}
func Fn1123(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+646500)
	return b
}
func Fn1147(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn1148(m *base.Module, l0 int32) {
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
	Fn1149(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1155(m *base.Module, l0 int32) int32 {
	Fn1149(m, l0)
	return 0
}
func Fn1183(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+647320)
	return b
}
func Fn1211(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn1242(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1247(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn1218(m, b, l1, l2)
	a = m.M
	return c
}
func Fn1258(m *base.Module, l0 int32) {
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
	Fn1259(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1265(m *base.Module, l0 int32) int32 {
	Fn1259(m, l0)
	return 0
}
func Fn1299(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+648976)
	return b
}
func Fn1326(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn1365(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn1370(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn1372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn1333(m, b, l1, l2)
	a = m.M
	return c
}
func Fn1383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn1391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1394(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn1395(m, l0, a, 1)
	return b
}
func Fn1399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1401(m, a+595, l0, l1, l2)
	return b
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1401(m, a+597, l0, l1, l2)
	return b
}
func Fn1411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1401(m, a+599, l0, l1, l2)
	return b
}
func Fn1414(m *base.Module, l0 int32) {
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
	Fn1415(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1421(m *base.Module, l0 int32) int32 {
	Fn1415(m, l0)
	return 0
}
func Fn1469(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+651892)
	return b
}
func Fn1501(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn1533(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn1538(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn1508(m, b, l1, l2)
	a = m.M
	return c
}
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1548(m, a+697, l0, l1, l2)
	return b
}
func Fn1553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1548(m, a+699, l0, l1, l2)
	return b
}
func Fn1558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1548(m, a+701, l0, l1, l2)
	return b
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1548(m, a+703, l0, l1, l2)
	return b
}
func Fn1566(m *base.Module, l0 int32) {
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
	Fn1567(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1573(m *base.Module, l0 int32) int32 {
	Fn1567(m, l0)
	return 0
}
func Fn1625(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+654432)
	return b
}
func Fn1656(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn1686(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1692(m, a+789, l0, l1, l2)
	return b
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1692(m, a+791, l0, l1, l2)
	return b
}
func Fn1700(m *base.Module, l0 int32) {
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
	Fn1701(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1707(m *base.Module, l0 int32) int32 {
	Fn1701(m, l0)
	return 0
}
func Fn1761(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+656416)
	return b
}
func Fn1815(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn1855(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn1860(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn1861(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn1862(m, b)
	a = m.M
	return c
}
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn1822(m, b, l1, l2)
	a = m.M
	return c
}
func Fn1874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn1878(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn1879(m, l0, a, 1)
	return b
}
func Fn1880(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn1879(m, l0, l1, 0)
	return a
}
func Fn1882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1885(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn1886(m, l0, a, 1)
	return b
}
func Fn1887(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn1886(m, l0, l1, 0)
	return a
}
func Fn1889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+866, l0, l1, l2)
	return b
}
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+868, l0, l1, l2)
	return b
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+870, l0, l1, l2)
	return b
}
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+872, l0, l1, l2)
	return b
}
func Fn1913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+874, l0, l1, l2)
	return b
}
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+876, l0, l1, l2)
	return b
}
func Fn1923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+878, l0, l1, l2)
	return b
}
func Fn1927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+880, l0, l1, l2)
	return b
}
func Fn1934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+882, l0, l1, l2)
	return b
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+884, l0, l1, l2)
	return b
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+886, l0, l1, l2)
	return b
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+888, l0, l1, l2)
	return b
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+890, l0, l1, l2)
	return b
}
func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+892, l0, l1, l2)
	return b
}
func Fn1966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+894, l0, l1, l2)
	return b
}
func Fn1971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+896, l0, l1, l2)
	return b
}
func Fn1976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+898, l0, l1, l2)
	return b
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+900, l0, l1, l2)
	return b
}
func Fn1986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+902, l0, l1, l2)
	return b
}
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+904, l0, l1, l2)
	return b
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+906, l0, l1, l2)
	return b
}
func Fn2001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+908, l0, l1, l2)
	return b
}
func Fn2006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+910, l0, l1, l2)
	return b
}
func Fn2011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+912, l0, l1, l2)
	return b
}
func Fn2016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+914, l0, l1, l2)
	return b
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+916, l0, l1, l2)
	return b
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+918, l0, l1, l2)
	return b
}
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1893(m, a+920, l0, l1, l2)
	return b
}
func Fn2034(m *base.Module, l0 int32) {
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
	Fn2035(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2041(m *base.Module, l0 int32) int32 {
	Fn2035(m, l0)
	return 0
}
func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn2204(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+666228)
	return b
}
func Fn2234(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn2235(m *base.Module, l0 int32) {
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
	Fn2236(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2242(m *base.Module, l0 int32) int32 {
	Fn2236(m, l0)
	return 0
}
func Fn2304(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+667272)
	return b
}
func Fn2326(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn2358(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn2364(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn2333(m, b, l1, l2)
	a = m.M
	return c
}
func Fn2372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2374(m, a+1204, l0, l1, l2)
	return b
}
func Fn2379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2374(m, a+1206, l0, l1, l2)
	return b
}
func Fn2384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2374(m, a+1208, l0, l1, l2)
	return b
}
func Fn2387(m *base.Module, l0 int32) {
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
	Fn2388(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2394(m *base.Module, l0 int32) int32 {
	Fn2388(m, l0)
	return 0
}
func Fn2432(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+669348)
	return b
}
func Fn2460(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn2461(m *base.Module, l0 int32) {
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
	Fn2462(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2468(m *base.Module, l0 int32) int32 {
	Fn2462(m, l0)
	return 0
}
func Fn2510(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+670404)
	return b
}
func Fn2517(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+670496)
	return b
}
func Fn2522(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+670592)
	return b
}
func Fn2543(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn2575(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn2581(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn2550(m, b, l1, l2)
	a = m.M
	return c
}
func Fn2592(m *base.Module, l0 int32) {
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
	Fn2593(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2599(m *base.Module, l0 int32) int32 {
	Fn2593(m, l0)
	return 0
}
func Fn2633(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+672276)
	return b
}
func Fn2638(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+672368)
	return b
}
func Fn2643(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+672464)
	return b
}
func Fn2648(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+672560)
	return b
}
func Fn2653(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+672656)
	return b
}
func Fn2657(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+672752)
	return b
}
func Fn2675(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn2676(m *base.Module, l0 int32) {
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
	Fn2677(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2683(m *base.Module, l0 int32) int32 {
	Fn2677(m, l0)
	return 0
}
func Fn2725(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+673704)
	return b
}
func Fn2763(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn2791(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2797(m *base.Module, l0 int32) {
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
	Fn2798(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2804(m *base.Module, l0 int32) int32 {
	Fn2798(m, l0)
	return 0
}
func Fn2842(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+675264)
	return b
}
func Fn2872(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn2903(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2909(m, a+1494, l0, l1, l2)
	return b
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2909(m, a+1496, l0, l1, l2)
	return b
}
func Fn2918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2909(m, a+1498, l0, l1, l2)
	return b
}
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2909(m, a+1500, l0, l1, l2)
	return b
}
func Fn2928(m *base.Module, l0 int32) {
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
	Fn2929(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2935(m *base.Module, l0 int32) int32 {
	Fn2929(m, l0)
	return 0
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn3003(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+677708)
	return b
}
func Fn3033(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3039(m, a+1584, l0, l1, l2)
	return b
}
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3039(m, a+1586, l0, l1, l2)
	return b
}
func Fn3048(m *base.Module, l0 int32) {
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
	Fn3049(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3055(m *base.Module, l0 int32) int32 {
	Fn3049(m, l0)
	return 0
}
func Fn3092(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+679680)
	return b
}
func Fn3134(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn3138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3140(m, a+1645, l0, l1, l2)
	return b
}
func Fn3146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3140(m, a+1647, l0, l1, l2)
	return b
}
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3149(m *base.Module, l0 int32) {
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
	Fn3150(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3156(m *base.Module, l0 int32) int32 {
	Fn3150(m, l0)
	return 0
}
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn3221(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+681688)
	return b
}
func Fn3227(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+681776)
	return b
}
func Fn3258(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn3259(m *base.Module, l0 int32) {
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
	Fn3260(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3266(m *base.Module, l0 int32) int32 {
	Fn3260(m, l0)
	return 0
}
func Fn3300(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+682684)
	return b
}
func Fn3306(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+682768)
	return b
}
func Fn3337(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn3368(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn3373(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn3375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3344(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3383(m, a+1741, l0, l1, l2)
	return b
}
func Fn3388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3383(m, a+1743, l0, l1, l2)
	return b
}
func Fn3393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3383(m, a+1745, l0, l1, l2)
	return b
}
func Fn3396(m *base.Module, l0 int32) {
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
	Fn3397(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3403(m *base.Module, l0 int32) int32 {
	Fn3397(m, l0)
	return 0
}
func Fn3446(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+685028)
	return b
}
func Fn3453(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+685120)
	return b
}
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn3514(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn3519(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3490(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3529(m, a+1827, l0, l1, l2)
	return b
}
func Fn3534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3529(m, a+1829, l0, l1, l2)
	return b
}
func Fn3539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3529(m, a+1831, l0, l1, l2)
	return b
}
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3529(m, a+1833, l0, l1, l2)
	return b
}
func Fn3547(m *base.Module, l0 int32) {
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
	Fn3548(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3554(m *base.Module, l0 int32) int32 {
	Fn3548(m, l0)
	return 0
}
func Fn3605(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+687664)
	return b
}
func Fn3638(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn3669(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn3674(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3645(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3685(m, a+1920, l0, l1, l2)
	return b
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3685(m, a+1922, l0, l1, l2)
	return b
}
func Fn3695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3685(m, a+1924, l0, l1, l2)
	return b
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3685(m, a+1926, l0, l1, l2)
	return b
}
func Fn3703(m *base.Module, l0 int32) {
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
	Fn3704(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3710(m *base.Module, l0 int32) int32 {
	Fn3704(m, l0)
	return 0
}
func Fn3756(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+690300)
	return b
}
func Fn3782(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn3813(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn3818(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn3820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3789(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3829(m *base.Module, l0 int32) {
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
	Fn3830(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3836(m *base.Module, l0 int32) int32 {
	Fn3830(m, l0)
	return 0
}
func Fn3868(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+691980)
	return b
}
func Fn3882(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn3883(m *base.Module, l0 int32) {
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
	Fn3884(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3890(m *base.Module, l0 int32) int32 {
	Fn3884(m, l0)
	return 0
}
func Fn3923(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+692792)
	return b
}
func Fn3948(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn3949(m *base.Module, l0 int32) {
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
	Fn3950(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3956(m *base.Module, l0 int32) int32 {
	Fn3950(m, l0)
	return 0
}
func Fn3994(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+693736)
	return b
}
func Fn4000(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+693824)
	return b
}
func Fn4026(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn4057(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4063(m *base.Module, l0 int32) {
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
	Fn4064(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4070(m *base.Module, l0 int32) int32 {
	Fn4064(m, l0)
	return 0
}
func Fn4118(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+695496)
	return b
}
func Fn4155(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn4189(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn4194(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4195(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4196(m, b)
	a = m.M
	return c
}
func Fn4197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4162(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4206(m, a+2211, l0, l1, l2)
	return b
}
func Fn4211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4206(m, a+2213, l0, l1, l2)
	return b
}
func Fn4216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4206(m, a+2215, l0, l1, l2)
	return b
}
func Fn4221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4206(m, a+2217, l0, l1, l2)
	return b
}
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4206(m, a+2219, l0, l1, l2)
	return b
}
func Fn4231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4206(m, a+2221, l0, l1, l2)
	return b
}
func Fn4236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4206(m, a+2223, l0, l1, l2)
	return b
}
func Fn4239(m *base.Module, l0 int32) {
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
	Fn4240(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4246(m *base.Module, l0 int32) int32 {
	Fn4240(m, l0)
	return 0
}
func Fn4325(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+699216)
	return b
}
func Fn4341(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+699320)
	return b
}
func Fn4363(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn4365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4370(m *base.Module, l0 int32) {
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
	Fn4371(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4377(m *base.Module, l0 int32) int32 {
	Fn4371(m, l0)
	return 0
}
func Fn4432(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+700528)
	return b
}
func Fn4438(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+700624)
	return b
}
func Fn4479(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn4512(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn4517(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4518(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4519(m, b)
	a = m.M
	return c
}
func Fn4520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4486(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2375, l0, l1, l2)
	return b
}
func Fn4533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2377, l0, l1, l2)
	return b
}
func Fn4538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2379, l0, l1, l2)
	return b
}
func Fn4543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2381, l0, l1, l2)
	return b
}
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2383, l0, l1, l2)
	return b
}
func Fn4553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2385, l0, l1, l2)
	return b
}
func Fn4558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2387, l0, l1, l2)
	return b
}
func Fn4562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2389, l0, l1, l2)
	return b
}
func Fn4568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2391, l0, l1, l2)
	return b
}
func Fn4573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2393, l0, l1, l2)
	return b
}
func Fn4578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2395, l0, l1, l2)
	return b
}
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2397, l0, l1, l2)
	return b
}
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4528(m, a+2399, l0, l1, l2)
	return b
}
func Fn4592(m *base.Module, l0 int32) {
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
	Fn4593(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4599(m *base.Module, l0 int32) int32 {
	Fn4593(m, l0)
	return 0
}
func Fn4707(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+705864)
	return b
}
func Fn4729(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn4759(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4765(m *base.Module, l0 int32) {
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
	Fn4766(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4772(m *base.Module, l0 int32) int32 {
	Fn4766(m, l0)
	return 0
}
func Fn4828(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+707452)
	return b
}
func Fn4868(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn4897(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4903(m, a+2602, l0, l1, l2)
	return b
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4903(m, a+2604, l0, l1, l2)
	return b
}
func Fn4914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4903(m, a+2606, l0, l1, l2)
	return b
}
func Fn4919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4903(m, a+2608, l0, l1, l2)
	return b
}
func Fn4925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4903(m, a+2610, l0, l1, l2)
	return b
}
func Fn4928(m *base.Module, l0 int32) {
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
	Fn4929(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4935(m *base.Module, l0 int32) int32 {
	Fn4929(m, l0)
	return 0
}
func Fn5035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5091(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+710796)
	return b
}
func Fn5145(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn5173(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2733, l0, l1, l2)
	return b
}
func Fn5178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2735, l0, l1, l2)
	return b
}
func Fn5186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2737, l0, l1, l2)
	return b
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2739, l0, l1, l2)
	return b
}
func Fn5202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2741, l0, l1, l2)
	return b
}
func Fn5206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2743, l0, l1, l2)
	return b
}
func Fn5214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2745, l0, l1, l2)
	return b
}
func Fn5220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2747, l0, l1, l2)
	return b
}
func Fn5224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2749, l0, l1, l2)
	return b
}
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2751, l0, l1, l2)
	return b
}
func Fn5237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2753, l0, l1, l2)
	return b
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2755, l0, l1, l2)
	return b
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2757, l0, l1, l2)
	return b
}
func Fn5254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2759, l0, l1, l2)
	return b
}
func Fn5258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5179(m, a+2761, l0, l1, l2)
	return b
}
func Fn5263(m *base.Module, l0 int32) {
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
	Fn5264(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5270(m *base.Module, l0 int32) int32 {
	Fn5264(m, l0)
	return 0
}
func Fn5443(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+716920)
	return b
}
func Fn5486(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn5519(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2950, l0, l1, l2)
	return b
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2952, l0, l1, l2)
	return b
}
func Fn5534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2954, l0, l1, l2)
	return b
}
func Fn5539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2956, l0, l1, l2)
	return b
}
func Fn5544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2958, l0, l1, l2)
	return b
}
func Fn5550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2960, l0, l1, l2)
	return b
}
func Fn5556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2962, l0, l1, l2)
	return b
}
func Fn5562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2964, l0, l1, l2)
	return b
}
func Fn5567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2966, l0, l1, l2)
	return b
}
func Fn5573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2968, l0, l1, l2)
	return b
}
func Fn5578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2970, l0, l1, l2)
	return b
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2972, l0, l1, l2)
	return b
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2974, l0, l1, l2)
	return b
}
func Fn5593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5524(m, a+2976, l0, l1, l2)
	return b
}
func Fn5596(m *base.Module, l0 int32) {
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
	Fn5597(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5603(m *base.Module, l0 int32) int32 {
	Fn5597(m, l0)
	return 0
}
func Fn5692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5711(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+722152)
	return b
}
func Fn5746(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn5747(m *base.Module, l0 int32) {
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
	Fn5748(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5754(m *base.Module, l0 int32) int32 {
	Fn5748(m, l0)
	return 0
}
func Fn5796(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+723040)
	return b
}
func Fn5827(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn5857(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5863(m *base.Module, l0 int32) {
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
	Fn5864(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5870(m *base.Module, l0 int32) int32 {
	Fn5864(m, l0)
	return 0
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5955(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+724832)
	return b
}
func Fn5994(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn6023(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6027(m, a+3228, l0, l1, l2)
	return b
}
func Fn6031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6027(m, a+3230, l0, l1, l2)
	return b
}
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6027(m, a+3232, l0, l1, l2)
	return b
}
func Fn6040(m *base.Module, l0 int32) {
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
	Fn6041(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6047(m *base.Module, l0 int32) int32 {
	Fn6041(m, l0)
	return 0
}
func Fn6100(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+727088)
	return b
}
func Fn6122(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn6123(m *base.Module, l0 int32) {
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
	Fn6124(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6130(m *base.Module, l0 int32) int32 {
	Fn6124(m, l0)
	return 0
}
func Fn6172(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+727952)
	return b
}
func Fn6190(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+728048)
	return b
}
func Fn6215(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn6216(m *base.Module, l0 int32) {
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
	Fn6217(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6223(m *base.Module, l0 int32) int32 {
	Fn6217(m, l0)
	return 0
}
func Fn6263(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+729032)
	return b
}
func Fn6313(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn6342(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6348(m, a+3390, l0, l1, l2)
	return b
}
func Fn6347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6348(m, a+3392, l0, l1, l2)
	return b
}
func Fn6358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6348(m, a+3394, l0, l1, l2)
	return b
}
func Fn6363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6348(m, a+3396, l0, l1, l2)
	return b
}
func Fn6366(m *base.Module, l0 int32) {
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
	Fn6367(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6373(m *base.Module, l0 int32) int32 {
	Fn6367(m, l0)
	return 0
}
func Fn6550(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+732832)
	return b
}
func Fn6588(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn6615(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6621(m, a+3533, l0, l1, l2)
	return b
}
func Fn6620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6621(m, a+3535, l0, l1, l2)
	return b
}
func Fn6628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6621(m, a+3537, l0, l1, l2)
	return b
}
func Fn6635(m *base.Module, l0 int32) {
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
	Fn6636(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6642(m *base.Module, l0 int32) int32 {
	Fn6636(m, l0)
	return 0
}
func Fn6733(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+735564)
	return b
}
func Fn6762(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn6763(m *base.Module, l0 int32) {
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
	Fn6764(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6770(m *base.Module, l0 int32) int32 {
	Fn6764(m, l0)
	return 0
}
func Fn6816(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+736416)
	return b
}
func Fn6836(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn6837(m *base.Module, l0 int32) {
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
	Fn6838(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6844(m *base.Module, l0 int32) int32 {
	Fn6838(m, l0)
	return 0
}
func Fn6873(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+737240)
	return b
}
func Fn6909(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn6910(m *base.Module, l0 int32) {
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
	Fn6911(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6917(m *base.Module, l0 int32) int32 {
	Fn6911(m, l0)
	return 0
}
func Fn6963(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+738368)
	return b
}
func Fn7017(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn7049(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3751, l0, l1, l2)
	return b
}
func Fn7054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3753, l0, l1, l2)
	return b
}
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3755, l0, l1, l2)
	return b
}
func Fn7069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3757, l0, l1, l2)
	return b
}
func Fn7076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3759, l0, l1, l2)
	return b
}
func Fn7080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3761, l0, l1, l2)
	return b
}
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3763, l0, l1, l2)
	return b
}
func Fn7091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3765, l0, l1, l2)
	return b
}
func Fn7098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3767, l0, l1, l2)
	return b
}
func Fn7103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3769, l0, l1, l2)
	return b
}
func Fn7107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3771, l0, l1, l2)
	return b
}
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3773, l0, l1, l2)
	return b
}
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3775, l0, l1, l2)
	return b
}
func Fn7125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3777, l0, l1, l2)
	return b
}
func Fn7131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3779, l0, l1, l2)
	return b
}
func Fn7136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3781, l0, l1, l2)
	return b
}
func Fn7141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3783, l0, l1, l2)
	return b
}
func Fn7146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3785, l0, l1, l2)
	return b
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3787, l0, l1, l2)
	return b
}
func Fn7157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3789, l0, l1, l2)
	return b
}
func Fn7162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7055(m, a+3791, l0, l1, l2)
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
func Fn7224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn7353(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+746232)
	return b
}
func Fn7383(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn7385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7390(m *base.Module, l0 int32) {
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
	Fn7391(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7397(m *base.Module, l0 int32) int32 {
	Fn7391(m, l0)
	return 0
}
func Fn7448(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+747480)
	return b
}
func Fn7476(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn7478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7483(m *base.Module, l0 int32) {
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
	Fn7484(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7490(m *base.Module, l0 int32) int32 {
	Fn7484(m, l0)
	return 0
}
func Fn7522(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+748580)
	return b
}
func Fn7548(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn7551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7555(m, a+4120, l0, l1, l2)
	return b
}
func Fn7554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7555(m, a+4122, l0, l1, l2)
	return b
}
func Fn7564(m *base.Module, l0 int32) {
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
	Fn7565(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7571(m *base.Module, l0 int32) int32 {
	Fn7565(m, l0)
	return 0
}
func Fn7616(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+750012)
	return b
}
func Fn7640(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn7644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7646(m, a+4174, l0, l1, l2)
	return b
}
func Fn7650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7646(m, a+4176, l0, l1, l2)
	return b
}
func Fn7656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7646(m, a+4178, l0, l1, l2)
	return b
}
func Fn7661(m *base.Module, l0 int32) {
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
	Fn7662(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7668(m *base.Module, l0 int32) int32 {
	Fn7662(m, l0)
	return 0
}
func Fn7705(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+751608)
	return b
}
func Fn7730(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn7762(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7768(m, a+4233, l0, l1, l2)
	return b
}
func Fn7767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7768(m, a+4235, l0, l1, l2)
	return b
}
func Fn7778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7768(m, a+4237, l0, l1, l2)
	return b
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7768(m, a+4239, l0, l1, l2)
	return b
}
func Fn7786(m *base.Module, l0 int32) {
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
	Fn7787(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7793(m *base.Module, l0 int32) int32 {
	Fn7787(m, l0)
	return 0
}
func Fn7846(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+753860)
	return b
}
func Fn7871(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn7872(m *base.Module, l0 int32) {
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
	Fn7873(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7879(m *base.Module, l0 int32) int32 {
	Fn7873(m, l0)
	return 0
}
func Fn7922(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+754976)
	return b
}
func Fn7949(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn7950(m *base.Module, l0 int32) {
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
	Fn7951(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7957(m *base.Module, l0 int32) int32 {
	Fn7951(m, l0)
	return 0
}
func Fn8011(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+755984)
	return b
}
func Fn8020(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+756080)
	return b
}
func Fn8072(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn8103(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4403, l0, l1, l2)
	return b
}
func Fn8113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4405, l0, l1, l2)
	return b
}
func Fn8118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4407, l0, l1, l2)
	return b
}
func Fn8123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4409, l0, l1, l2)
	return b
}
func Fn8128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4411, l0, l1, l2)
	return b
}
func Fn8133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4413, l0, l1, l2)
	return b
}
func Fn8138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4415, l0, l1, l2)
	return b
}
func Fn8142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4417, l0, l1, l2)
	return b
}
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4419, l0, l1, l2)
	return b
}
func Fn8154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4421, l0, l1, l2)
	return b
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4423, l0, l1, l2)
	return b
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4425, l0, l1, l2)
	return b
}
func Fn8170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4427, l0, l1, l2)
	return b
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4429, l0, l1, l2)
	return b
}
func Fn8180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4431, l0, l1, l2)
	return b
}
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4433, l0, l1, l2)
	return b
}
func Fn8191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4435, l0, l1, l2)
	return b
}
func Fn8198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4437, l0, l1, l2)
	return b
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4439, l0, l1, l2)
	return b
}
func Fn8207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4441, l0, l1, l2)
	return b
}
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8108(m, a+4443, l0, l1, l2)
	return b
}
func Fn8217(m *base.Module, l0 int32) {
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
	Fn8218(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8224(m *base.Module, l0 int32) int32 {
	Fn8218(m, l0)
	return 0
}
func Fn8321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = m.Env.PyModuleDef_Init(m, a+764384)
	return b
}
func Fn8538(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn8539(m *base.Module, l0 int32) {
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
	Fn8540(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8546(m *base.Module, l0 int32) int32 {
	Fn8540(m, l0)
	return 0
}
func Fn8595(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+765488)
	return b
}
func Fn8640(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn8642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8646(m, a+4764, l0, l1, l2)
	return b
}
func Fn8645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8646(m, a+4766, l0, l1, l2)
	return b
}
func Fn8653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8655(m *base.Module, l0 int32) {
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
	Fn8656(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8662(m *base.Module, l0 int32) int32 {
	Fn8656(m, l0)
	return 0
}
func Fn8721(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+767104)
	return b
}
func Fn8749(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn8756(m *base.Module, l0 int32) {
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
	Fn8757(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8763(m *base.Module, l0 int32) int32 {
	Fn8757(m, l0)
	return 0
}
func Fn8813(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+768180)
	return b
}
func Fn8820(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+768272)
	return b
}
func Fn8862(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn8889(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8895(m, a+4861, l0, l1, l2)
	return b
}
func Fn8894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8895(m, a+4863, l0, l1, l2)
	return b
}
func Fn8903(m *base.Module, l0 int32) {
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
	Fn8904(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8910(m *base.Module, l0 int32) int32 {
	Fn8904(m, l0)
	return 0
}
func Fn9007(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+770736)
	return b
}
func Fn9049(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn9076(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9082(m, a+4954, l0, l1, l2)
	return b
}
func Fn9087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9082(m, a+4956, l0, l1, l2)
	return b
}
func Fn9092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9082(m, a+4958, l0, l1, l2)
	return b
}
func Fn9095(m *base.Module, l0 int32) {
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
	Fn9096(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9102(m *base.Module, l0 int32) int32 {
	Fn9096(m, l0)
	return 0
}
func Fn9179(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+773256)
	return b
}
func Fn9204(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn9205(m *base.Module, l0 int32) {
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
	Fn9206(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9212(m *base.Module, l0 int32) int32 {
	Fn9206(m, l0)
	return 0
}
func Fn9303(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+775016)
	return b
}
func Fn9330(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+775104)
	return b
}
func Fn9362(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn9393(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9399(m, a+5131, l0, l1, l2)
	return b
}
func Fn9404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9399(m, a+5133, l0, l1, l2)
	return b
}
func Fn9407(m *base.Module, l0 int32) {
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
	Fn9408(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9414(m *base.Module, l0 int32) int32 {
	Fn9408(m, l0)
	return 0
}
func Fn9480(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+777216)
	return b
}
func Fn9504(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn9505(m *base.Module, l0 int32) {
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
	Fn9506(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9512(m *base.Module, l0 int32) int32 {
	Fn9506(m, l0)
	return 0
}
func Fn9555(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+778252)
	return b
}
func Fn9591(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn9620(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9626(m, a+5254, l0, l1, l2)
	return b
}
func Fn9625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn9631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9626(m, a+5256, l0, l1, l2)
	return b
}
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9626(m, a+5258, l0, l1, l2)
	return b
}
func Fn9641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9626(m, a+5260, l0, l1, l2)
	return b
}
func Fn9646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9626(m, a+5262, l0, l1, l2)
	return b
}
func Fn9649(m *base.Module, l0 int32) {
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
	Fn9650(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9656(m *base.Module, l0 int32) int32 {
	Fn9650(m, l0)
	return 0
}
func Fn9724(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+780832)
	return b
}
func Fn9746(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn9747(m *base.Module, l0 int32) {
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
	Fn9748(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9754(m *base.Module, l0 int32) int32 {
	Fn9748(m, l0)
	return 0
}
func Fn9794(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+781808)
	return b
}
func Fn9823(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn9824(m *base.Module, l0 int32) {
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
	Fn9825(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9831(m *base.Module, l0 int32) int32 {
	Fn9825(m, l0)
	return 0
}
func Fn9874(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+782876)
	return b
}
func Fn9899(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn9900(m *base.Module, l0 int32) {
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
	Fn9901(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9907(m *base.Module, l0 int32) int32 {
	Fn9901(m, l0)
	return 0
}
func Fn9939(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+783756)
	return b
}
func Fn9945(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+783840)
	return b
}
func Fn9952(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+783936)
	return b
}
func Fn9980(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn9982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9987(m *base.Module, l0 int32) {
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
	Fn9988(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9994(m *base.Module, l0 int32) int32 {
	Fn9988(m, l0)
	return 0
}
func Fn10046(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+785656)
	return b
}
func Fn10055(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+785744)
	return b
}
func Fn10084(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn10086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10091(m *base.Module, l0 int32) {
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
	Fn10092(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10098(m *base.Module, l0 int32) int32 {
	Fn10092(m, l0)
	return 0
}
func Fn10176(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+787680)
	return b
}
func Fn10211(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn10241(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10246(m, a+5602, l0, l1, l2)
	return b
}
func Fn10251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10246(m, a+5604, l0, l1, l2)
	return b
}
func Fn10254(m *base.Module, l0 int32) {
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
	Fn10255(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10261(m *base.Module, l0 int32) int32 {
	Fn10255(m, l0)
	return 0
}
func Fn10337(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+790208)
	return b
}
func Fn10358(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn10360(m *base.Module, l0 int32) {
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
	Fn10361(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10367(m *base.Module, l0 int32) int32 {
	Fn10361(m, l0)
	return 0
}
func Fn10406(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+791160)
	return b
}
func Fn10433(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn10435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10440(m *base.Module, l0 int32) {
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
	Fn10441(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10447(m *base.Module, l0 int32) int32 {
	Fn10441(m, l0)
	return 0
}
func Fn10478(m *base.Module) {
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
func Fn10483(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+792280)
	return b
}
func Fn10512(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn10514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10519(m *base.Module, l0 int32) {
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
	Fn10520(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10526(m *base.Module, l0 int32) int32 {
	Fn10520(m, l0)
	return 0
}
func Fn10561(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+793424)
	return b
}
func Fn10592(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn10594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10599(m *base.Module, l0 int32) {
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
	Fn10600(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10606(m *base.Module, l0 int32) int32 {
	Fn10600(m, l0)
	return 0
}
func Fn10646(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+794704)
	return b
}
func Fn10688(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn10718(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10724(m, a+5877, l0, l1, l2)
	return b
}
func Fn10723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10724(m, a+5879, l0, l1, l2)
	return b
}
func Fn10734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10724(m, a+5881, l0, l1, l2)
	return b
}
func Fn10738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10724(m, a+5883, l0, l1, l2)
	return b
}
func Fn10745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10724(m, a+5885, l0, l1, l2)
	return b
}
func Fn10748(m *base.Module, l0 int32) {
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
	Fn10749(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10755(m *base.Module, l0 int32) int32 {
	Fn10749(m, l0)
	return 0
}
func Fn10819(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+797604)
	return b
}
func Fn10840(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn10841(m *base.Module, l0 int32) {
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
	Fn10842(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10848(m *base.Module, l0 int32) int32 {
	Fn10842(m, l0)
	return 0
}
func Fn10878(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+798448)
	return b
}
func Fn10909(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn10938(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10944(m, a+6013, l0, l1, l2)
	return b
}
func Fn10943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10944(m, a+6015, l0, l1, l2)
	return b
}
func Fn10952(m *base.Module, l0 int32) {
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
	Fn10953(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10959(m *base.Module, l0 int32) int32 {
	Fn10953(m, l0)
	return 0
}
func Fn11008(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+800176)
	return b
}
func Fn11044(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn11073(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11079(m, a+6076, l0, l1, l2)
	return b
}
func Fn11078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn11084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11079(m, a+6078, l0, l1, l2)
	return b
}
func Fn11087(m *base.Module, l0 int32) {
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
	Fn11088(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11094(m *base.Module, l0 int32) int32 {
	Fn11088(m, l0)
	return 0
}
func Fn11167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn11208(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+803040)
	return b
}
func Fn11234(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn11236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11241(m *base.Module, l0 int32) {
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
	Fn11242(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11248(m *base.Module, l0 int32) int32 {
	Fn11242(m, l0)
	return 0
}
func Fn11281(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+804152)
	return b
}
func Fn11314(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn11343(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11348(m, a+6235, l0, l1, l2)
	return b
}
func Fn11352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11348(m, a+6237, l0, l1, l2)
	return b
}
func Fn11359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11348(m, a+6239, l0, l1, l2)
	return b
}
func Fn11362(m *base.Module, l0 int32) {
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
	Fn11363(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11369(m *base.Module, l0 int32) int32 {
	Fn11363(m, l0)
	return 0
}
func Fn11419(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+806088)
	return b
}
func Fn11452(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn11485(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn11490(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn11492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn11459(m, b, l1, l2)
	a = m.M
	return c
}
func Fn11499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11501(m, a+6304, l0, l1, l2)
	return b
}
func Fn11506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11501(m, a+6306, l0, l1, l2)
	return b
}
func Fn11510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11501(m, a+6308, l0, l1, l2)
	return b
}
func Fn11515(m *base.Module, l0 int32) {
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
	Fn11516(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11522(m *base.Module, l0 int32) int32 {
	Fn11516(m, l0)
	return 0
}
func Fn11550(m *base.Module) {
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
func Fn11565(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+808224)
	return b
}
func Fn11581(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn11582(m *base.Module, l0 int32) {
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
	Fn11583(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11589(m *base.Module, l0 int32) int32 {
	Fn11583(m, l0)
	return 0
}
func Fn11613(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+809036)
	return b
}
func Fn11632(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn11633(m *base.Module, l0 int32) {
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
	Fn11634(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11640(m *base.Module, l0 int32) int32 {
	Fn11634(m, l0)
	return 0
}
func Fn11673(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+809892)
	return b
}
func Fn11694(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn11695(m *base.Module, l0 int32) {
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
	Fn11696(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11702(m *base.Module, l0 int32) int32 {
	Fn11696(m, l0)
	return 0
}
func Fn11728(m *base.Module) {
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
func Fn11735(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+810712)
	return b
}
func Fn11751(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+810800)
	return b
}
func Fn11790(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+85369)
	return b
}
func Fn11819(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11825(m, a+6486, l0, l1, l2)
	return b
}
func Fn11831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11825(m, a+6488, l0, l1, l2)
	return b
}
func Fn11836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11825(m, a+6490, l0, l1, l2)
	return b
}
func Fn11842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11825(m, a+6492, l0, l1, l2)
	return b
}
func Fn11848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11825(m, a+6494, l0, l1, l2)
	return b
}
func Fn11853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11825(m, a+6496, l0, l1, l2)
	return b
}
func Fn11858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11825(m, a+6498, l0, l1, l2)
	return b
}
func Fn11861(m *base.Module, l0 int32) {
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
	Fn11862(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11868(m *base.Module, l0 int32) int32 {
	Fn11862(m, l0)
	return 0
}
