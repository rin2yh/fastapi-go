//go:build !arm64 && !amd64

package p184

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p183"
	"unsafe"
)

func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+5, l0, l1, l2)
	return b
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+7, l0, l1, l2)
	return b
}
func Fn334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+9, l0, l1, l2)
	return b
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+11, l0, l1, l2)
	return b
}
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+13, l0, l1, l2)
	return b
}
func Fn351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+15, l0, l1, l2)
	return b
}
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+17, l0, l1, l2)
	return b
}
func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+19, l0, l1, l2)
	return b
}
func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+21, l0, l1, l2)
	return b
}
func Fn371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+23, l0, l1, l2)
	return b
}
func Fn376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+25, l0, l1, l2)
	return b
}
func Fn379(m *base.Module, l0 int32) {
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
	Fn380(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn386(m *base.Module, l0 int32) int32 {
	Fn380(m, l0)
	return 0
}
func Fn397(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn398(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn556(m *base.Module, l0 int32) {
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
	Fn557(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn563(m *base.Module, l0 int32) int32 {
	Fn557(m, l0)
	return 0
}
func Fn567(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn572(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn574(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn575(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn596(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+715200)
	return b
}
func Fn629(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn666(m, a+213, l0, l1, l2)
	return b
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn666(m, a+215, l0, l1, l2)
	return b
}
func Fn674(m *base.Module, l0 int32) {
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
	Fn675(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn681(m *base.Module, l0 int32) int32 {
	Fn675(m, l0)
	return 0
}
func Fn685(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn690(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn692(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn693(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn744(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+717076)
	return b
}
func Fn789(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn821(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+283, l0, l1, l2)
	return b
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+285, l0, l1, l2)
	return b
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+287, l0, l1, l2)
	return b
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+289, l0, l1, l2)
	return b
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+291, l0, l1, l2)
	return b
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+293, l0, l1, l2)
	return b
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+295, l0, l1, l2)
	return b
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+297, l0, l1, l2)
	return b
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+299, l0, l1, l2)
	return b
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+301, l0, l1, l2)
	return b
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+303, l0, l1, l2)
	return b
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+305, l0, l1, l2)
	return b
}
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+307, l0, l1, l2)
	return b
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn827(m, a+309, l0, l1, l2)
	return b
}
func Fn895(m *base.Module, l0 int32) {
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
	Fn896(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn902(m *base.Module, l0 int32) int32 {
	Fn896(m, l0)
	return 0
}
func Fn906(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn911(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn913(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn914(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn1177(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+723940)
	return b
}
func Fn1202(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn1203(m *base.Module, l0 int32) {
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
	Fn1204(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1210(m *base.Module, l0 int32) int32 {
	Fn1204(m, l0)
	return 0
}
func Fn1214(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1219(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1221(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1222(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn1312(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+725248)
	return b
}
func Fn1340(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn1370(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1377(m *base.Module, l0 int32) {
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
	Fn1378(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1384(m *base.Module, l0 int32) int32 {
	Fn1378(m, l0)
	return 0
}
func Fn1388(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1393(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1395(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1396(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn1448(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+727188)
	return b
}
func Fn1471(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1478(m *base.Module, l0 int32) {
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
	Fn1479(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1485(m *base.Module, l0 int32) int32 {
	Fn1479(m, l0)
	return 0
}
func Fn1489(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1495(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1497(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1498(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1524(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+728312)
	return b
}
func Fn1549(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn1551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1556(m *base.Module, l0 int32) {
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
	Fn1557(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1563(m *base.Module, l0 int32) int32 {
	Fn1557(m, l0)
	return 0
}
func Fn1567(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1573(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1575(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1576(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1625(m *base.Module) {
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
	e = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn1642(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+729688)
	return b
}
func Fn1667(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn1669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1674(m *base.Module, l0 int32) {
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
	Fn1675(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1681(m *base.Module, l0 int32) int32 {
	Fn1675(m, l0)
	return 0
}
func Fn1685(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1690(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1692(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1693(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1761(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+731324)
	return b
}
func Fn1780(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn1781(m *base.Module, l0 int32) {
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
	Fn1782(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1788(m *base.Module, l0 int32) int32 {
	Fn1782(m, l0)
	return 0
}
func Fn1792(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1798(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1800(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1801(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1826(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+732208)
	return b
}
func Fn1850(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn1851(m *base.Module, l0 int32) {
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
	Fn1852(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1858(m *base.Module, l0 int32) int32 {
	Fn1852(m, l0)
	return 0
}
func Fn1862(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1867(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1869(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1870(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1891(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+733104)
	return b
}
func Fn1923(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn1955(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1962(m, a+925, l0, l1, l2)
	return b
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1962(m, a+927, l0, l1, l2)
	return b
}
func Fn1970(m *base.Module, l0 int32) {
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
	Fn1971(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1977(m *base.Module, l0 int32) int32 {
	Fn1971(m, l0)
	return 0
}
func Fn1981(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1986(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1988(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1989(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn2047(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+735192)
	return b
}
func Fn2080(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn2110(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2116(m, a+1007, l0, l1, l2)
	return b
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2116(m, a+1009, l0, l1, l2)
	return b
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2116(m, a+1011, l0, l1, l2)
	return b
}
func Fn2129(m *base.Module, l0 int32) {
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
	Fn2130(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2136(m *base.Module, l0 int32) int32 {
	Fn2130(m, l0)
	return 0
}
func Fn2140(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2145(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2147(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2148(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn2241(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+737808)
	return b
}
func Fn2275(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn2305(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2312(m, a+1102, l0, l1, l2)
	return b
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2312(m, a+1104, l0, l1, l2)
	return b
}
func Fn2322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2312(m, a+1106, l0, l1, l2)
	return b
}
func Fn2325(m *base.Module, l0 int32) {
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
	Fn2326(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2332(m *base.Module, l0 int32) int32 {
	Fn2326(m, l0)
	return 0
}
func Fn2336(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2341(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2343(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2344(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2438(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+740800)
	return b
}
func Fn2462(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn2494(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2500(m, a+1223, l0, l1, l2)
	return b
}
func Fn2505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2500(m, a+1225, l0, l1, l2)
	return b
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2500(m, a+1227, l0, l1, l2)
	return b
}
func Fn2513(m *base.Module, l0 int32) {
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
	Fn2514(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2520(m *base.Module, l0 int32) int32 {
	Fn2514(m, l0)
	return 0
}
func Fn2524(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2529(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2531(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2532(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2565(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+742788)
	return b
}
func Fn2600(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn2633(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2640(m, a+1294, l0, l1, l2)
	return b
}
func Fn2645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2640(m, a+1296, l0, l1, l2)
	return b
}
func Fn2650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2640(m, a+1298, l0, l1, l2)
	return b
}
func Fn2655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2640(m, a+1300, l0, l1, l2)
	return b
}
func Fn2659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2640(m, a+1302, l0, l1, l2)
	return b
}
func Fn2663(m *base.Module, l0 int32) {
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
	Fn2664(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2670(m *base.Module, l0 int32) int32 {
	Fn2664(m, l0)
	return 0
}
func Fn2674(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2679(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2681(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2682(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn2822(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+746856)
	return b
}
func Fn2850(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn2852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2857(m *base.Module, l0 int32) {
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
	Fn2858(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2864(m *base.Module, l0 int32) int32 {
	Fn2858(m, l0)
	return 0
}
func Fn2868(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2873(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2875(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2876(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2903(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+748080)
	return b
}
func Fn2934(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn2964(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2971(m, a+1492, l0, l1, l2)
	return b
}
func Fn2976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2971(m, a+1494, l0, l1, l2)
	return b
}
func Fn2979(m *base.Module, l0 int32) {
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
	Fn2980(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2986(m *base.Module, l0 int32) int32 {
	Fn2980(m, l0)
	return 0
}
func Fn2990(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2995(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2997(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2998(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3043(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+749924)
	return b
}
func Fn3070(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn3100(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3106(m, a+1560, l0, l1, l2)
	return b
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3106(m, a+1562, l0, l1, l2)
	return b
}
func Fn3116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3106(m, a+1564, l0, l1, l2)
	return b
}
func Fn3119(m *base.Module, l0 int32) {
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
	Fn3120(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3126(m *base.Module, l0 int32) int32 {
	Fn3120(m, l0)
	return 0
}
func Fn3130(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3135(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3137(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3138(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3205(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+752360)
	return b
}
func Fn3211(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+752448)
	return b
}
func Fn3241(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn3275(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3292(m, a+1651, l0, l1, l2)
	return b
}
func Fn3297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3292(m, a+1653, l0, l1, l2)
	return b
}
func Fn3302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3292(m, a+1655, l0, l1, l2)
	return b
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3292(m, a+1657, l0, l1, l2)
	return b
}
func Fn3310(m *base.Module, l0 int32) {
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
	Fn3311(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3317(m *base.Module, l0 int32) int32 {
	Fn3311(m, l0)
	return 0
}
func Fn3321(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3326(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3328(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3329(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3370(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+755360)
	return b
}
func Fn3376(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+755456)
	return b
}
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn3436(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3442(m, a+1745, l0, l1, l2)
	return b
}
func Fn3447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3442(m, a+1747, l0, l1, l2)
	return b
}
func Fn3452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3442(m, a+1749, l0, l1, l2)
	return b
}
func Fn3457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3442(m, a+1751, l0, l1, l2)
	return b
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3442(m, a+1753, l0, l1, l2)
	return b
}
func Fn3465(m *base.Module, l0 int32) {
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
	Fn3466(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3472(m *base.Module, l0 int32) int32 {
	Fn3466(m, l0)
	return 0
}
func Fn3476(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3484(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3527(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+758024)
	return b
}
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn3593(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3600(m, a+1838, l0, l1, l2)
	return b
}
func Fn3604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3600(m, a+1840, l0, l1, l2)
	return b
}
func Fn3611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3600(m, a+1842, l0, l1, l2)
	return b
}
func Fn3616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3600(m, a+1844, l0, l1, l2)
	return b
}
func Fn3619(m *base.Module, l0 int32) {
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
	Fn3620(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3626(m *base.Module, l0 int32) int32 {
	Fn3620(m, l0)
	return 0
}
func Fn3630(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3635(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3637(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3638(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3707(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+760996)
	return b
}
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn3732(m *base.Module, l0 int32) {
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
	Fn3733(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3739(m *base.Module, l0 int32) int32 {
	Fn3733(m, l0)
	return 0
}
func Fn3743(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3748(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3750(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3751(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3767(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+761816)
	return b
}
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn3854(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3827(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+1987, l0, l1, l2)
	return b
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+1989, l0, l1, l2)
	return b
}
func Fn3878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+1991, l0, l1, l2)
	return b
}
func Fn3888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+1993, l0, l1, l2)
	return b
}
func Fn3893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+1995, l0, l1, l2)
	return b
}
func Fn3897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+1997, l0, l1, l2)
	return b
}
func Fn3903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+1999, l0, l1, l2)
	return b
}
func Fn3908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+2001, l0, l1, l2)
	return b
}
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+2003, l0, l1, l2)
	return b
}
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+2005, l0, l1, l2)
	return b
}
func Fn3926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+2007, l0, l1, l2)
	return b
}
func Fn3930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+2009, l0, l1, l2)
	return b
}
func Fn3938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3871(m, a+2011, l0, l1, l2)
	return b
}
func Fn3941(m *base.Module, l0 int32) {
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
	Fn3942(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3948(m *base.Module, l0 int32) int32 {
	Fn3942(m, l0)
	return 0
}
func Fn3952(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3957(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3959(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3960(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3991(m *base.Module, l0 int32, l1 int32) int32 {
	var b, e, a, c, d int32
	b = m.Env.PySet_Contains(m, l1, l0)
	if -1 < b {
		a = b
	} else {
		e = Fn3993(m, l1, l0)
		a = e
	}
	c = 0
	if a < c {
		d = a
	} else {
		d = base.B2i32(a == c)
	}
	return d
}
func Fn4032(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+767296)
	return b
}
func Fn4060(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn4091(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn4097(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4067(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4108(m *base.Module, l0 int32) {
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
	Fn4109(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4115(m *base.Module, l0 int32) int32 {
	Fn4109(m, l0)
	return 0
}
func Fn4119(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4124(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4126(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4127(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4149(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+768976)
	return b
}
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn4215(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn4221(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4183(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4238(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4239(m, l0, a, 1)
	return b
}
func Fn4242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4245(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4246(m, l0, a, 1)
	return b
}
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4252(m, a+2221, l0, l1, l2)
	return b
}
func Fn4257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4252(m, a+2223, l0, l1, l2)
	return b
}
func Fn4262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4252(m, a+2225, l0, l1, l2)
	return b
}
func Fn4265(m *base.Module, l0 int32) {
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
	Fn4266(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4272(m *base.Module, l0 int32) int32 {
	Fn4266(m, l0)
	return 0
}
func Fn4276(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4281(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4283(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4284(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4320(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+771924)
	return b
}
func Fn4352(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn4384(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn4390(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4359(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4400(m, a+2324, l0, l1, l2)
	return b
}
func Fn4405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4400(m, a+2326, l0, l1, l2)
	return b
}
func Fn4410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4400(m, a+2328, l0, l1, l2)
	return b
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4400(m, a+2330, l0, l1, l2)
	return b
}
func Fn4418(m *base.Module, l0 int32) {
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
	Fn4419(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4425(m *base.Module, l0 int32) int32 {
	Fn4419(m, l0)
	return 0
}
func Fn4429(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4434(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4436(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4437(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4477(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+774480)
	return b
}
func Fn4508(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn4538(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4545(m, a+2417, l0, l1, l2)
	return b
}
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4545(m, a+2419, l0, l1, l2)
	return b
}
func Fn4553(m *base.Module, l0 int32) {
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
	Fn4554(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4560(m *base.Module, l0 int32) int32 {
	Fn4554(m, l0)
	return 0
}
func Fn4564(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4569(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4571(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4572(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4614(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+776496)
	return b
}
func Fn4668(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn4708(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn4714(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4675(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4732(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4733(m, l0, a, 1)
	return b
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4739(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4740(m, l0, a, 1)
	return b
}
func Fn4741(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4740(m, l0, l1, 0)
	return a
}
func Fn4743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2495, l0, l1, l2)
	return b
}
func Fn4746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2497, l0, l1, l2)
	return b
}
func Fn4757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2499, l0, l1, l2)
	return b
}
func Fn4762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2501, l0, l1, l2)
	return b
}
func Fn4767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2503, l0, l1, l2)
	return b
}
func Fn4772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2505, l0, l1, l2)
	return b
}
func Fn4777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2507, l0, l1, l2)
	return b
}
func Fn4781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2509, l0, l1, l2)
	return b
}
func Fn4788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2511, l0, l1, l2)
	return b
}
func Fn4793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2513, l0, l1, l2)
	return b
}
func Fn4797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2515, l0, l1, l2)
	return b
}
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2517, l0, l1, l2)
	return b
}
func Fn4809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2519, l0, l1, l2)
	return b
}
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2521, l0, l1, l2)
	return b
}
func Fn4820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2523, l0, l1, l2)
	return b
}
func Fn4825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2525, l0, l1, l2)
	return b
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2527, l0, l1, l2)
	return b
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2529, l0, l1, l2)
	return b
}
func Fn4840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2531, l0, l1, l2)
	return b
}
func Fn4845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2533, l0, l1, l2)
	return b
}
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2535, l0, l1, l2)
	return b
}
func Fn4855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2537, l0, l1, l2)
	return b
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2539, l0, l1, l2)
	return b
}
func Fn4865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2541, l0, l1, l2)
	return b
}
func Fn4870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2543, l0, l1, l2)
	return b
}
func Fn4875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2545, l0, l1, l2)
	return b
}
func Fn4880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2547, l0, l1, l2)
	return b
}
func Fn4885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4747(m, a+2549, l0, l1, l2)
	return b
}
func Fn4888(m *base.Module, l0 int32) {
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
	Fn4889(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4895(m *base.Module, l0 int32) int32 {
	Fn4889(m, l0)
	return 0
}
func Fn4899(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4904(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4906(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4907(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5058(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+786356)
	return b
}
func Fn5088(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn5089(m *base.Module, l0 int32) {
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
	Fn5090(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5096(m *base.Module, l0 int32) int32 {
	Fn5090(m, l0)
	return 0
}
func Fn5100(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5105(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5107(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5108(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5158(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+787400)
	return b
}
func Fn5180(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn5212(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn5219(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn5221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn5187(m, b, l1, l2)
	a = m.M
	return c
}
func Fn5227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5229(m, a+2834, l0, l1, l2)
	return b
}
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5229(m, a+2836, l0, l1, l2)
	return b
}
func Fn5239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5229(m, a+2838, l0, l1, l2)
	return b
}
func Fn5242(m *base.Module, l0 int32) {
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
	Fn5243(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5249(m *base.Module, l0 int32) int32 {
	Fn5243(m, l0)
	return 0
}
func Fn5253(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5258(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5260(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5261(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5287(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+789492)
	return b
}
func Fn5315(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn5316(m *base.Module, l0 int32) {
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
	Fn5317(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5323(m *base.Module, l0 int32) int32 {
	Fn5317(m, l0)
	return 0
}
func Fn5327(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5332(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5334(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5335(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5365(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+790548)
	return b
}
func Fn5372(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+790640)
	return b
}
func Fn5377(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+790736)
	return b
}
func Fn5398(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn5430(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn5437(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn5405(m, b, l1, l2)
	a = m.M
	return c
}
func Fn5448(m *base.Module, l0 int32) {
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
	Fn5449(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5455(m *base.Module, l0 int32) int32 {
	Fn5449(m, l0)
	return 0
}
func Fn5459(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5464(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5466(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5467(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5489(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+792436)
	return b
}
func Fn5494(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+792528)
	return b
}
func Fn5499(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+792624)
	return b
}
func Fn5504(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+792720)
	return b
}
func Fn5509(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+792816)
	return b
}
func Fn5513(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+792912)
	return b
}
func Fn5531(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn5532(m *base.Module, l0 int32) {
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
	Fn5533(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5539(m *base.Module, l0 int32) int32 {
	Fn5533(m, l0)
	return 0
}
func Fn5543(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5549(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5551(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5552(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5581(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+793864)
	return b
}
func Fn5619(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn5647(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5654(m *base.Module, l0 int32) {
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
	Fn5655(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5661(m *base.Module, l0 int32) int32 {
	Fn5655(m, l0)
	return 0
}
func Fn5665(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5670(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5672(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5673(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5699(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+795440)
	return b
}
func Fn5729(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn5760(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5767(m, a+3127, l0, l1, l2)
	return b
}
func Fn5772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5767(m, a+3129, l0, l1, l2)
	return b
}
func Fn5776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5767(m, a+3131, l0, l1, l2)
	return b
}
func Fn5782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5767(m, a+3133, l0, l1, l2)
	return b
}
func Fn5786(m *base.Module, l0 int32) {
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
	Fn5787(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5793(m *base.Module, l0 int32) int32 {
	Fn5787(m, l0)
	return 0
}
func Fn5797(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5802(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5804(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5805(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5861(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+797900)
	return b
}
func Fn5891(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn5895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5897(m, a+3218, l0, l1, l2)
	return b
}
func Fn5896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5897(m, a+3220, l0, l1, l2)
	return b
}
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5906(m *base.Module, l0 int32) {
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
	Fn5907(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5913(m *base.Module, l0 int32) int32 {
	Fn5907(m, l0)
	return 0
}
func Fn5917(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5922(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5924(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5925(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5950(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+799872)
	return b
}
func Fn5992(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn5996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5998(m, a+3279, l0, l1, l2)
	return b
}
func Fn5997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5998(m, a+3281, l0, l1, l2)
	return b
}
func Fn6005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6007(m *base.Module, l0 int32) {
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
	Fn6008(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6014(m *base.Module, l0 int32) int32 {
	Fn6008(m, l0)
	return 0
}
func Fn6018(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6023(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6025(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6026(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn6079(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+801880)
	return b
}
func Fn6085(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+801968)
	return b
}
func Fn6116(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn6117(m *base.Module, l0 int32) {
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
	Fn6118(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6124(m *base.Module, l0 int32) int32 {
	Fn6118(m, l0)
	return 0
}
func Fn6128(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6133(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6135(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6136(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6158(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+802876)
	return b
}
func Fn6266(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn6306(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn6312(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn6313(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6314(m, b)
	a = m.M
	return c
}
func Fn6315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6273(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn6330(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn6331(m, l0, a, 1)
	return b
}
func Fn6332(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6331(m, l0, l1, 0)
	return a
}
func Fn6334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6337(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn6338(m, l0, a, 1)
	return b
}
func Fn6339(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6338(m, l0, l1, 0)
	return a
}
func Fn6343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3389, l0, l1, l2)
	return b
}
func Fn6344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3391, l0, l1, l2)
	return b
}
func Fn6352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3393, l0, l1, l2)
	return b
}
func Fn6358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3395, l0, l1, l2)
	return b
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3397, l0, l1, l2)
	return b
}
func Fn6373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3399, l0, l1, l2)
	return b
}
func Fn6378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3401, l0, l1, l2)
	return b
}
func Fn6382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3403, l0, l1, l2)
	return b
}
func Fn6389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3405, l0, l1, l2)
	return b
}
func Fn6394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3407, l0, l1, l2)
	return b
}
func Fn6398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3409, l0, l1, l2)
	return b
}
func Fn6404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3411, l0, l1, l2)
	return b
}
func Fn6408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3413, l0, l1, l2)
	return b
}
func Fn6416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3415, l0, l1, l2)
	return b
}
func Fn6421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3417, l0, l1, l2)
	return b
}
func Fn6425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3419, l0, l1, l2)
	return b
}
func Fn6431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3421, l0, l1, l2)
	return b
}
func Fn6436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3423, l0, l1, l2)
	return b
}
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3425, l0, l1, l2)
	return b
}
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3427, l0, l1, l2)
	return b
}
func Fn6452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3429, l0, l1, l2)
	return b
}
func Fn6457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3431, l0, l1, l2)
	return b
}
func Fn6462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3433, l0, l1, l2)
	return b
}
func Fn6467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3435, l0, l1, l2)
	return b
}
func Fn6472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3437, l0, l1, l2)
	return b
}
func Fn6477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3439, l0, l1, l2)
	return b
}
func Fn6482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3441, l0, l1, l2)
	return b
}
func Fn6487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3443, l0, l1, l2)
	return b
}
func Fn6493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3445, l0, l1, l2)
	return b
}
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3447, l0, l1, l2)
	return b
}
func Fn6503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3449, l0, l1, l2)
	return b
}
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3451, l0, l1, l2)
	return b
}
func Fn6513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3453, l0, l1, l2)
	return b
}
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3455, l0, l1, l2)
	return b
}
func Fn6523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3457, l0, l1, l2)
	return b
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3459, l0, l1, l2)
	return b
}
func Fn6533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3461, l0, l1, l2)
	return b
}
func Fn6538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3463, l0, l1, l2)
	return b
}
func Fn6543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3465, l0, l1, l2)
	return b
}
func Fn6548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3467, l0, l1, l2)
	return b
}
func Fn6553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3469, l0, l1, l2)
	return b
}
func Fn6558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3471, l0, l1, l2)
	return b
}
func Fn6563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3473, l0, l1, l2)
	return b
}
func Fn6568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3475, l0, l1, l2)
	return b
}
func Fn6573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3477, l0, l1, l2)
	return b
}
func Fn6578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3479, l0, l1, l2)
	return b
}
func Fn6583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3481, l0, l1, l2)
	return b
}
func Fn6588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3483, l0, l1, l2)
	return b
}
func Fn6593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3485, l0, l1, l2)
	return b
}
func Fn6598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3487, l0, l1, l2)
	return b
}
func Fn6603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3489, l0, l1, l2)
	return b
}
func Fn6608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3491, l0, l1, l2)
	return b
}
func Fn6614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3493, l0, l1, l2)
	return b
}
func Fn6620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3495, l0, l1, l2)
	return b
}
func Fn6626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3497, l0, l1, l2)
	return b
}
func Fn6632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3499, l0, l1, l2)
	return b
}
func Fn6637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3501, l0, l1, l2)
	return b
}
func Fn6642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3503, l0, l1, l2)
	return b
}
func Fn6648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6345(m, a+3505, l0, l1, l2)
	return b
}
func Fn6651(m *base.Module, l0 int32) {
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
	Fn6652(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6658(m *base.Module, l0 int32) int32 {
	Fn6652(m, l0)
	return 0
}
func Fn6662(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6667(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6669(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6670(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6794(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn6981(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+822824)
	return b
}
func Fn6987(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+822912)
	return b
}
func Fn7018(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn7049(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn7055(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7025(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7065(m, a+3995, l0, l1, l2)
	return b
}
func Fn7070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7065(m, a+3997, l0, l1, l2)
	return b
}
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7065(m, a+3999, l0, l1, l2)
	return b
}
func Fn7078(m *base.Module, l0 int32) {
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
	Fn7079(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7085(m *base.Module, l0 int32) int32 {
	Fn7079(m, l0)
	return 0
}
func Fn7089(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7094(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7096(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7097(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7128(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+825188)
	return b
}
func Fn7135(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+825280)
	return b
}
func Fn7165(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn7196(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn7202(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7172(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7212(m, a+4082, l0, l1, l2)
	return b
}
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7212(m, a+4084, l0, l1, l2)
	return b
}
func Fn7222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7212(m, a+4086, l0, l1, l2)
	return b
}
func Fn7227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7212(m, a+4088, l0, l1, l2)
	return b
}
func Fn7230(m *base.Module, l0 int32) {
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
	Fn7231(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7237(m *base.Module, l0 int32) int32 {
	Fn7231(m, l0)
	return 0
}
func Fn7241(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7246(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7248(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7249(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7288(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+827840)
	return b
}
func Fn7321(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn7352(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn7358(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7328(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7369(m, a+4176, l0, l1, l2)
	return b
}
func Fn7368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7369(m, a+4178, l0, l1, l2)
	return b
}
func Fn7379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7369(m, a+4180, l0, l1, l2)
	return b
}
func Fn7384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7369(m, a+4182, l0, l1, l2)
	return b
}
func Fn7387(m *base.Module, l0 int32) {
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
	Fn7388(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7394(m *base.Module, l0 int32) int32 {
	Fn7388(m, l0)
	return 0
}
func Fn7398(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7403(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7405(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7406(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7440(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+830492)
	return b
}
func Fn7466(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn7497(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn7503(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7473(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7514(m *base.Module, l0 int32) {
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
	Fn7515(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7521(m *base.Module, l0 int32) int32 {
	Fn7515(m, l0)
	return 0
}
func Fn7525(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7530(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7532(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7533(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7553(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+832188)
	return b
}
func Fn7567(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn7568(m *base.Module, l0 int32) {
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
	Fn7569(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7575(m *base.Module, l0 int32) int32 {
	Fn7569(m, l0)
	return 0
}
func Fn7579(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7584(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7586(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7587(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7608(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+833000)
	return b
}
func Fn7633(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn7634(m *base.Module, l0 int32) {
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
	Fn7635(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7641(m *base.Module, l0 int32) int32 {
	Fn7635(m, l0)
	return 0
}
func Fn7645(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7650(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7652(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7653(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7679(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+833944)
	return b
}
func Fn7685(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+834032)
	return b
}
func Fn7711(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn7742(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7749(m *base.Module, l0 int32) {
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
	Fn7750(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7756(m *base.Module, l0 int32) int32 {
	Fn7750(m, l0)
	return 0
}
func Fn7760(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7765(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7767(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7768(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7804(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+835720)
	return b
}
func Fn7841(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn7875(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn7881(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7883(m, b)
	a = m.M
	return c
}
func Fn7884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7848(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7893(m, a+4470, l0, l1, l2)
	return b
}
func Fn7898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7893(m, a+4472, l0, l1, l2)
	return b
}
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7893(m, a+4474, l0, l1, l2)
	return b
}
func Fn7908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7893(m, a+4476, l0, l1, l2)
	return b
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7893(m, a+4478, l0, l1, l2)
	return b
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7893(m, a+4480, l0, l1, l2)
	return b
}
func Fn7923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7893(m, a+4482, l0, l1, l2)
	return b
}
func Fn7926(m *base.Module, l0 int32) {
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
	Fn7927(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7933(m *base.Module, l0 int32) int32 {
	Fn7927(m, l0)
	return 0
}
func Fn7937(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7942(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7944(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7945(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8012(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+839472)
	return b
}
func Fn8028(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+839576)
	return b
}
func Fn8050(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn8052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8057(m *base.Module, l0 int32) {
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
	Fn8058(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8064(m *base.Module, l0 int32) int32 {
	Fn8058(m, l0)
	return 0
}
func Fn8068(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8074(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8076(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8077(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8119(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+840784)
	return b
}
func Fn8125(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+840880)
	return b
}
func Fn8176(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn8216(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79680)
	a = m.M
	return 0
}
func Fn8222(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn8223(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn8224(m, b)
	a = m.M
	return c
}
func Fn8225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn8183(m, b, l1, l2)
	a = m.M
	return c
}
func Fn8236(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn8240(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn8241(m, l0, a, 1)
	return b
}
func Fn8242(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8241(m, l0, l1, 0)
	return a
}
func Fn8244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8247(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn8248(m, l0, a, 1)
	return b
}
func Fn8249(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8248(m, l0, l1, 0)
	return a
}
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4635, l0, l1, l2)
	return b
}
func Fn8259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4637, l0, l1, l2)
	return b
}
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4639, l0, l1, l2)
	return b
}
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4641, l0, l1, l2)
	return b
}
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4643, l0, l1, l2)
	return b
}
func Fn8279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4645, l0, l1, l2)
	return b
}
func Fn8284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4647, l0, l1, l2)
	return b
}
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4649, l0, l1, l2)
	return b
}
func Fn8294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4651, l0, l1, l2)
	return b
}
func Fn8299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4653, l0, l1, l2)
	return b
}
func Fn8304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4655, l0, l1, l2)
	return b
}
func Fn8308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4657, l0, l1, l2)
	return b
}
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4659, l0, l1, l2)
	return b
}
func Fn8320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4661, l0, l1, l2)
	return b
}
func Fn8326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4663, l0, l1, l2)
	return b
}
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4665, l0, l1, l2)
	return b
}
func Fn8337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4667, l0, l1, l2)
	return b
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4669, l0, l1, l2)
	return b
}
func Fn8348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4671, l0, l1, l2)
	return b
}
func Fn8352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4673, l0, l1, l2)
	return b
}
func Fn8358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4675, l0, l1, l2)
	return b
}
func Fn8365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4677, l0, l1, l2)
	return b
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8254(m, a+4679, l0, l1, l2)
	return b
}
func Fn8373(m *base.Module, l0 int32) {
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
	Fn8374(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8380(m *base.Module, l0 int32) int32 {
	Fn8374(m, l0)
	return 0
}
func Fn8384(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8389(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8391(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8392(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8471(m *base.Module) {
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
	e = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn8480(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8481(m, l0)
	return a
}
func Fn8524(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+849608)
	return b
}
func Fn8546(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn8576(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8583(m *base.Module, l0 int32) {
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
	Fn8584(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8590(m *base.Module, l0 int32) int32 {
	Fn8584(m, l0)
	return 0
}
func Fn8594(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8599(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8601(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8602(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8645(m *base.Module) {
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
	e = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn8646(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+851212)
	return b
}
func Fn8686(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn8715(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8722(m, a+4970, l0, l1, l2)
	return b
}
func Fn8721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8722(m, a+4972, l0, l1, l2)
	return b
}
func Fn8733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8722(m, a+4974, l0, l1, l2)
	return b
}
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8722(m, a+4976, l0, l1, l2)
	return b
}
func Fn8744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8722(m, a+4978, l0, l1, l2)
	return b
}
func Fn8747(m *base.Module, l0 int32) {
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
	Fn8748(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8754(m *base.Module, l0 int32) int32 {
	Fn8748(m, l0)
	return 0
}
func Fn8758(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8763(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8765(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8766(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn8910(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+854572)
	return b
}
func Fn8964(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn8992(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5102, l0, l1, l2)
	return b
}
func Fn8998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5104, l0, l1, l2)
	return b
}
func Fn9006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5106, l0, l1, l2)
	return b
}
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5108, l0, l1, l2)
	return b
}
func Fn9022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5110, l0, l1, l2)
	return b
}
func Fn9026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5112, l0, l1, l2)
	return b
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5114, l0, l1, l2)
	return b
}
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5116, l0, l1, l2)
	return b
}
func Fn9044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5118, l0, l1, l2)
	return b
}
func Fn9051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5120, l0, l1, l2)
	return b
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5122, l0, l1, l2)
	return b
}
func Fn9063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5124, l0, l1, l2)
	return b
}
func Fn9068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5126, l0, l1, l2)
	return b
}
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8999(m, a+5128, l0, l1, l2)
	return b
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
	b = Fn8999(m, a+5130, l0, l1, l2)
	return b
}
func Fn9083(m *base.Module, l0 int32) {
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
	Fn9084(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9090(m *base.Module, l0 int32) int32 {
	Fn9084(m, l0)
	return 0
}
func Fn9094(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9099(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9101(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9102(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9164(m *base.Module) {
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
	e = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn9263(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+860728)
	return b
}
func Fn9306(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn9339(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5320, l0, l1, l2)
	return b
}
func Fn9350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5322, l0, l1, l2)
	return b
}
func Fn9355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5324, l0, l1, l2)
	return b
}
func Fn9360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5326, l0, l1, l2)
	return b
}
func Fn9365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5328, l0, l1, l2)
	return b
}
func Fn9371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5330, l0, l1, l2)
	return b
}
func Fn9377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5332, l0, l1, l2)
	return b
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5334, l0, l1, l2)
	return b
}
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5336, l0, l1, l2)
	return b
}
func Fn9394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5338, l0, l1, l2)
	return b
}
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5340, l0, l1, l2)
	return b
}
func Fn9404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5342, l0, l1, l2)
	return b
}
func Fn9409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5344, l0, l1, l2)
	return b
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9345(m, a+5346, l0, l1, l2)
	return b
}
func Fn9417(m *base.Module, l0 int32) {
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
	Fn9418(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9424(m *base.Module, l0 int32) int32 {
	Fn9418(m, l0)
	return 0
}
func Fn9428(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9433(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9435(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9436(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9454(m *base.Module) {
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
	e = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn9513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn9532(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+865976)
	return b
}
func Fn9567(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn9568(m *base.Module, l0 int32) {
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
	Fn9569(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9575(m *base.Module, l0 int32) int32 {
	Fn9569(m, l0)
	return 0
}
func Fn9579(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9584(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9586(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9587(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9617(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+866864)
	return b
}
func Fn9648(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn9678(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9685(m *base.Module, l0 int32) {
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
	Fn9686(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9692(m *base.Module, l0 int32) int32 {
	Fn9686(m, l0)
	return 0
}
func Fn9696(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9701(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9703(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9704(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn9777(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+868672)
	return b
}
func Fn9816(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn9845(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9850(m, a+5600, l0, l1, l2)
	return b
}
func Fn9854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9850(m, a+5602, l0, l1, l2)
	return b
}
func Fn9858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9850(m, a+5604, l0, l1, l2)
	return b
}
func Fn9863(m *base.Module, l0 int32) {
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
	Fn9864(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9870(m *base.Module, l0 int32) int32 {
	Fn9864(m, l0)
	return 0
}
func Fn9874(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9879(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9881(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9882(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9923(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+870944)
	return b
}
func Fn9945(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn9946(m *base.Module, l0 int32) {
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
	Fn9947(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9953(m *base.Module, l0 int32) int32 {
	Fn9947(m, l0)
	return 0
}
func Fn9957(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9962(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9964(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9965(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9966(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn9995(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+871808)
	return b
}
func Fn10013(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+871904)
	return b
}
func Fn10038(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn10039(m *base.Module, l0 int32) {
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
	Fn10040(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10046(m *base.Module, l0 int32) int32 {
	Fn10040(m, l0)
	return 0
}
func Fn10050(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10055(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10057(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10058(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10059(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10086(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+872888)
	return b
}
func Fn10136(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn10165(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10172(m, a+5763, l0, l1, l2)
	return b
}
func Fn10171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10172(m, a+5765, l0, l1, l2)
	return b
}
func Fn10182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10172(m, a+5767, l0, l1, l2)
	return b
}
func Fn10187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10172(m, a+5769, l0, l1, l2)
	return b
}
func Fn10190(m *base.Module, l0 int32) {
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
	Fn10191(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10197(m *base.Module, l0 int32) int32 {
	Fn10191(m, l0)
	return 0
}
func Fn10201(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10206(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10208(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10209(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10210(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10374(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+876704)
	return b
}
func Fn10412(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn10439(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10446(m, a+5907, l0, l1, l2)
	return b
}
func Fn10445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10446(m, a+5909, l0, l1, l2)
	return b
}
func Fn10453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10446(m, a+5911, l0, l1, l2)
	return b
}
func Fn10460(m *base.Module, l0 int32) {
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
	Fn10461(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10467(m *base.Module, l0 int32) int32 {
	Fn10461(m, l0)
	return 0
}
func Fn10471(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10476(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10478(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10479(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10558(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+879452)
	return b
}
func Fn10587(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn10588(m *base.Module, l0 int32) {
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
	Fn10589(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10595(m *base.Module, l0 int32) int32 {
	Fn10589(m, l0)
	return 0
}
func Fn10599(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10604(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10606(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10607(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10641(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+880304)
	return b
}
func Fn10661(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn10662(m *base.Module, l0 int32) {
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
	Fn10663(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10669(m *base.Module, l0 int32) int32 {
	Fn10663(m, l0)
	return 0
}
func Fn10673(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10679(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10681(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10682(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10683(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10698(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+881128)
	return b
}
func Fn10734(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn10735(m *base.Module, l0 int32) {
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
	Fn10736(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10742(m *base.Module, l0 int32) int32 {
	Fn10736(m, l0)
	return 0
}
func Fn10746(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10751(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10753(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10754(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10788(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+882256)
	return b
}
func Fn10842(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn10874(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6126, l0, l1, l2)
	return b
}
func Fn10880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6128, l0, l1, l2)
	return b
}
func Fn10891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6130, l0, l1, l2)
	return b
}
func Fn10895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6132, l0, l1, l2)
	return b
}
func Fn10902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6134, l0, l1, l2)
	return b
}
func Fn10906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6136, l0, l1, l2)
	return b
}
func Fn10913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6138, l0, l1, l2)
	return b
}
func Fn10917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6140, l0, l1, l2)
	return b
}
func Fn10924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6142, l0, l1, l2)
	return b
}
func Fn10929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6144, l0, l1, l2)
	return b
}
func Fn10933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6146, l0, l1, l2)
	return b
}
func Fn10940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6148, l0, l1, l2)
	return b
}
func Fn10945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6150, l0, l1, l2)
	return b
}
func Fn10951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6152, l0, l1, l2)
	return b
}
func Fn10957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6154, l0, l1, l2)
	return b
}
func Fn10962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6156, l0, l1, l2)
	return b
}
func Fn10967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6158, l0, l1, l2)
	return b
}
func Fn10972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6160, l0, l1, l2)
	return b
}
func Fn10976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6162, l0, l1, l2)
	return b
}
func Fn10983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6164, l0, l1, l2)
	return b
}
func Fn10988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10881(m, a+6166, l0, l1, l2)
	return b
}
func Fn10991(m *base.Module, l0 int32) {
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
	Fn10992(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10998(m *base.Module, l0 int32) int32 {
	Fn10992(m, l0)
	return 0
}
func Fn11002(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11007(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11009(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11010(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn11069(m *base.Module) {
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
	e = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn11179(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+890136)
	return b
}
func Fn11209(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn11211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11216(m *base.Module, l0 int32) {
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
	Fn11217(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11223(m *base.Module, l0 int32) int32 {
	Fn11217(m, l0)
	return 0
}
func Fn11227(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11232(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11234(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11235(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11236(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11274(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+891384)
	return b
}
func Fn11302(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn11304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11309(m *base.Module, l0 int32) {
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
	Fn11310(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11316(m *base.Module, l0 int32) int32 {
	Fn11310(m, l0)
	return 0
}
func Fn11320(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11325(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11327(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11328(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11348(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+892484)
	return b
}
func Fn11374(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn11377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11381(m, a+6496, l0, l1, l2)
	return b
}
func Fn11380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn11387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11381(m, a+6498, l0, l1, l2)
	return b
}
func Fn11390(m *base.Module, l0 int32) {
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
	Fn11391(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11397(m *base.Module, l0 int32) int32 {
	Fn11391(m, l0)
	return 0
}
func Fn11401(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11406(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11408(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11409(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11442(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+893916)
	return b
}
func Fn11466(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn11470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11472(m, a+6550, l0, l1, l2)
	return b
}
func Fn11476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11472(m, a+6552, l0, l1, l2)
	return b
}
func Fn11482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11472(m, a+6554, l0, l1, l2)
	return b
}
func Fn11487(m *base.Module, l0 int32) {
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
	Fn11488(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11494(m *base.Module, l0 int32) int32 {
	Fn11488(m, l0)
	return 0
}
func Fn11498(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11503(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11505(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11506(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11525(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11531(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+895512)
	return b
}
func Fn11556(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn11588(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11595(m, a+6609, l0, l1, l2)
	return b
}
func Fn11594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn11600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11595(m, a+6611, l0, l1, l2)
	return b
}
func Fn11605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11595(m, a+6613, l0, l1, l2)
	return b
}
func Fn11610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11595(m, a+6615, l0, l1, l2)
	return b
}
func Fn11613(m *base.Module, l0 int32) {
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
	Fn11614(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11620(m *base.Module, l0 int32) int32 {
	Fn11614(m, l0)
	return 0
}
func Fn11624(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11629(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11631(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11632(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11663(m *base.Module) {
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
	e = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn11673(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+897780)
	return b
}
func Fn11698(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn11699(m *base.Module, l0 int32) {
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
	Fn11700(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11706(m *base.Module, l0 int32) int32 {
	Fn11700(m, l0)
	return 0
}
func Fn11710(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11715(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11717(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11718(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11749(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+898896)
	return b
}
func Fn11776(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn11777(m *base.Module, l0 int32) {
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
	Fn11778(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11784(m *base.Module, l0 int32) int32 {
	Fn11778(m, l0)
	return 0
}
func Fn11788(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11793(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11795(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11796(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11797(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11838(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+899904)
	return b
}
func Fn11847(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+900000)
	return b
}
func Fn11899(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn11930(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6780, l0, l1, l2)
	return b
}
func Fn11941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6782, l0, l1, l2)
	return b
}
func Fn11946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6784, l0, l1, l2)
	return b
}
func Fn11951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6786, l0, l1, l2)
	return b
}
func Fn11956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6788, l0, l1, l2)
	return b
}
func Fn11961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6790, l0, l1, l2)
	return b
}
func Fn11966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6792, l0, l1, l2)
	return b
}
func Fn11970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6794, l0, l1, l2)
	return b
}
func Fn11977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6796, l0, l1, l2)
	return b
}
func Fn11982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6798, l0, l1, l2)
	return b
}
func Fn11986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6800, l0, l1, l2)
	return b
}
func Fn11993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6802, l0, l1, l2)
	return b
}
func Fn11998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6804, l0, l1, l2)
	return b
}
func Fn12002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6806, l0, l1, l2)
	return b
}
func Fn12008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6808, l0, l1, l2)
	return b
}
func Fn12015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6810, l0, l1, l2)
	return b
}
func Fn12019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6812, l0, l1, l2)
	return b
}
func Fn12026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6814, l0, l1, l2)
	return b
}
func Fn12031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6816, l0, l1, l2)
	return b
}
func Fn12035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6818, l0, l1, l2)
	return b
}
func Fn12042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11936(m, a+6820, l0, l1, l2)
	return b
}
func Fn12045(m *base.Module, l0 int32) {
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
	Fn12046(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn12052(m *base.Module, l0 int32) int32 {
	Fn12046(m, l0)
	return 0
}
func Fn12056(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12061(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12063(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12064(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn12096(m *base.Module) {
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
	e = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn12149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn12344(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+908320)
	return b
}
func Fn12366(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn12367(m *base.Module, l0 int32) {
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
	Fn12368(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn12374(m *base.Module, l0 int32) int32 {
	Fn12368(m, l0)
	return 0
}
func Fn12378(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12383(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12385(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12386(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn12423(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+909424)
	return b
}
func Fn12468(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn12470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn12474(m, a+7142, l0, l1, l2)
	return b
}
func Fn12473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn12480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn12474(m, a+7144, l0, l1, l2)
	return b
}
func Fn12481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn12483(m *base.Module, l0 int32) {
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
	Fn12484(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn12490(m *base.Module, l0 int32) int32 {
	Fn12484(m, l0)
	return 0
}
func Fn12494(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12499(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12501(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12502(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn12549(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+911040)
	return b
}
func Fn12577(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn12584(m *base.Module, l0 int32) {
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
	Fn12585(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn12591(m *base.Module, l0 int32) int32 {
	Fn12585(m, l0)
	return 0
}
func Fn12595(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12600(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12602(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12603(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn12641(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+912116)
	return b
}
