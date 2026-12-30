//go:build !arm64 && !amd64

package p175

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174"
	"unsafe"
)

func Fn231(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn265(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn294(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn300(m, a+15, l0, l1, l2)
	return b
}
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn300(m, a+17, l0, l1, l2)
	return b
}
func Fn323(m *base.Module, l0 int32) {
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
	Fn324(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn334(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn339(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn341(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn342(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn343(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn398(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+735200)
	return b
}
func Fn400(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn420(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn421(m *base.Module, l0 int32) {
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
	Fn422(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn432(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn437(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn439(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn440(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn441(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn452(m *base.Module) {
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
	e = m.G18
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn468(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+736176)
	return b
}
func Fn470(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn497(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn498(m *base.Module, l0 int32) {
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
	Fn499(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn509(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn514(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn516(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn517(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn518(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn548(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+737244)
	return b
}
func Fn550(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn573(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn574(m *base.Module, l0 int32) {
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
	Fn575(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn581(m *base.Module, l0 int32) int32 {
	Fn575(m, l0)
	return 0
}
func Fn585(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn590(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn592(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn593(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn594(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn613(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+738124)
	return b
}
func Fn615(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn619(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+738208)
	return b
}
func Fn621(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn626(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+738304)
	return b
}
func Fn628(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn654(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn661(m *base.Module, l0 int32) {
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
	Fn662(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn668(m *base.Module, l0 int32) int32 {
	Fn662(m, l0)
	return 0
}
func Fn672(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn677(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn679(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn680(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn681(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn720(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+740024)
	return b
}
func Fn722(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn729(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+740112)
	return b
}
func Fn731(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn758(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn765(m *base.Module, l0 int32) {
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
	Fn766(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn772(m *base.Module, l0 int32) int32 {
	Fn766(m, l0)
	return 0
}
func Fn776(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn781(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn783(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn784(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn785(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn850(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+742048)
	return b
}
func Fn852(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn885(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn915(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn920(m, a+357, l0, l1, l2)
	return b
}
func Fn925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn920(m, a+359, l0, l1, l2)
	return b
}
func Fn928(m *base.Module, l0 int32) {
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
	Fn929(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn935(m *base.Module, l0 int32) int32 {
	Fn929(m, l0)
	return 0
}
func Fn939(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn944(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn946(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn947(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn948(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1011(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+744576)
	return b
}
func Fn1013(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1032(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn1034(m *base.Module, l0 int32) {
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
	Fn1035(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1041(m *base.Module, l0 int32) int32 {
	Fn1035(m, l0)
	return 0
}
func Fn1045(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1050(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1052(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1053(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1054(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1080(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+745528)
	return b
}
func Fn1082(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1107(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1114(m *base.Module, l0 int32) {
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
	Fn1115(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1121(m *base.Module, l0 int32) int32 {
	Fn1115(m, l0)
	return 0
}
func Fn1125(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1130(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1132(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1133(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1134(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1152(m *base.Module) {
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
	e = m.G18
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn1157(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+746648)
	return b
}
func Fn1159(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1186(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1193(m *base.Module, l0 int32) {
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
	Fn1194(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1200(m *base.Module, l0 int32) int32 {
	Fn1194(m, l0)
	return 0
}
func Fn1204(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1209(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1211(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1212(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1213(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1235(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+747792)
	return b
}
func Fn1237(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1266(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn1268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1273(m *base.Module, l0 int32) {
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
	Fn1274(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1280(m *base.Module, l0 int32) int32 {
	Fn1274(m, l0)
	return 0
}
func Fn1284(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1289(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1291(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1292(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1293(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1320(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+749072)
	return b
}
func Fn1322(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1362(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn1392(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1398(m, a+632, l0, l1, l2)
	return b
}
func Fn1403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1398(m, a+634, l0, l1, l2)
	return b
}
func Fn1408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1398(m, a+636, l0, l1, l2)
	return b
}
func Fn1412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1398(m, a+638, l0, l1, l2)
	return b
}
func Fn1419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1398(m, a+640, l0, l1, l2)
	return b
}
func Fn1422(m *base.Module, l0 int32) {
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
	Fn1423(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1429(m *base.Module, l0 int32) int32 {
	Fn1423(m, l0)
	return 0
}
func Fn1433(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1438(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1440(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1441(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1442(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1493(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+751972)
	return b
}
func Fn1495(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1514(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn1515(m *base.Module, l0 int32) {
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
	Fn1516(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1522(m *base.Module, l0 int32) int32 {
	Fn1516(m, l0)
	return 0
}
func Fn1526(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1531(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1533(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1534(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1535(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1552(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+752816)
	return b
}
func Fn1554(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1583(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn1612(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1618(m, a+768, l0, l1, l2)
	return b
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1618(m, a+770, l0, l1, l2)
	return b
}
func Fn1626(m *base.Module, l0 int32) {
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
	Fn1627(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1633(m *base.Module, l0 int32) int32 {
	Fn1627(m, l0)
	return 0
}
func Fn1637(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1642(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1644(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1645(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1646(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1682(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+754544)
	return b
}
func Fn1684(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1718(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn1747(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1753(m, a+831, l0, l1, l2)
	return b
}
func Fn1758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1753(m, a+833, l0, l1, l2)
	return b
}
func Fn1761(m *base.Module, l0 int32) {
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
	Fn1762(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1768(m *base.Module, l0 int32) int32 {
	Fn1762(m, l0)
	return 0
}
func Fn1772(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1777(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1779(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1780(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1781(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn1882(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+757408)
	return b
}
func Fn1884(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1908(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn1910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1915(m *base.Module, l0 int32) {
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
	Fn1916(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1922(m *base.Module, l0 int32) int32 {
	Fn1916(m, l0)
	return 0
}
func Fn1926(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1931(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1933(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1934(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1935(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1955(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+758520)
	return b
}
func Fn1957(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1988(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn2017(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2022(m, a+990, l0, l1, l2)
	return b
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2022(m, a+992, l0, l1, l2)
	return b
}
func Fn2033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2022(m, a+994, l0, l1, l2)
	return b
}
func Fn2036(m *base.Module, l0 int32) {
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
	Fn2037(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2043(m *base.Module, l0 int32) int32 {
	Fn2037(m, l0)
	return 0
}
func Fn2047(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2052(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2054(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2055(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2056(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2093(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+760456)
	return b
}
func Fn2095(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn2126(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn2159(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2175(m, a+1059, l0, l1, l2)
	return b
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2175(m, a+1061, l0, l1, l2)
	return b
}
func Fn2184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2175(m, a+1063, l0, l1, l2)
	return b
}
func Fn2189(m *base.Module, l0 int32) {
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
	Fn2190(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2196(m *base.Module, l0 int32) int32 {
	Fn2190(m, l0)
	return 0
}
func Fn2200(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2205(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2207(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2208(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2209(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2224(m *base.Module) {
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
	e = m.G18
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn2239(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+762592)
	return b
}
func Fn2241(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn2255(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn2256(m *base.Module, l0 int32) {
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
	Fn2257(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2263(m *base.Module, l0 int32) int32 {
	Fn2257(m, l0)
	return 0
}
func Fn2267(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2272(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2274(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2275(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2276(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2287(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+763404)
	return b
}
func Fn2289(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn2306(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn2307(m *base.Module, l0 int32) {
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
	Fn2308(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2314(m *base.Module, l0 int32) int32 {
	Fn2308(m, l0)
	return 0
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn2318(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2324(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2326(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2327(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2328(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2347(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+764260)
	return b
}
func Fn2349(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn2368(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn2369(m *base.Module, l0 int32) {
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
	Fn2370(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2376(m *base.Module, l0 int32) int32 {
	Fn2370(m, l0)
	return 0
}
func Fn2377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn2380(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2385(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2387(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2388(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2389(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2402(m *base.Module) {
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
	e = m.G18
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn2409(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+765080)
	return b
}
func Fn2411(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn2425(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+765168)
	return b
}
func Fn2427(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn2464(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn2488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn2490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn2493(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2499(m, a+1241, l0, l1, l2)
	return b
}
func Fn2505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2499(m, a+1243, l0, l1, l2)
	return b
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2499(m, a+1245, l0, l1, l2)
	return b
}
func Fn2516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2499(m, a+1247, l0, l1, l2)
	return b
}
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2499(m, a+1249, l0, l1, l2)
	return b
}
func Fn2527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2499(m, a+1251, l0, l1, l2)
	return b
}
func Fn2532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2499(m, a+1253, l0, l1, l2)
	return b
}
func Fn2535(m *base.Module, l0 int32) {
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
	Fn2536(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2542(m *base.Module, l0 int32) int32 {
	Fn2536(m, l0)
	return 0
}
func Fn2543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn2546(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2551(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2553(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2554(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2555(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2688(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+769036)
	return b
}
func Fn2690(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn2734(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn2759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn2761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn2764(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2770(m, a+1399, l0, l1, l2)
	return b
}
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2770(m, a+1401, l0, l1, l2)
	return b
}
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2770(m, a+1403, l0, l1, l2)
	return b
}
func Fn2784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2770(m, a+1405, l0, l1, l2)
	return b
}
func Fn2791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2770(m, a+1407, l0, l1, l2)
	return b
}
func Fn2796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2770(m, a+1409, l0, l1, l2)
	return b
}
func Fn2801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2770(m, a+1411, l0, l1, l2)
	return b
}
func Fn2804(m *base.Module, l0 int32) {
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
	Fn2805(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2811(m *base.Module, l0 int32) int32 {
	Fn2805(m, l0)
	return 0
}
func Fn2812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn2815(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2820(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2822(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2823(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2824(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3026(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+774464)
	return b
}
func Fn3028(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn3055(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn3080(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn3082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3091(m *base.Module, l0 int32) {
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
	Fn3092(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3098(m *base.Module, l0 int32) int32 {
	Fn3092(m, l0)
	return 0
}
func Fn3099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn3102(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3107(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3109(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3110(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3111(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3166(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+776196)
	return b
}
func Fn3168(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn3195(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn3220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn3222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn3225(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3230(m, a+1680, l0, l1, l2)
	return b
}
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3230(m, a+1682, l0, l1, l2)
	return b
}
func Fn3238(m *base.Module, l0 int32) {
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
	Fn3239(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3245(m *base.Module, l0 int32) int32 {
	Fn3239(m, l0)
	return 0
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn3249(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3254(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3256(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3257(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3258(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn3353(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+778960)
	return b
}
func Fn3355(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn3395(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn3420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn3425(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3431(m *base.Module, l0 int32) {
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
	Fn3432(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3438(m *base.Module, l0 int32) int32 {
	Fn3432(m, l0)
	return 0
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn3442(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3447(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3449(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3450(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3451(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn3624(m *base.Module) {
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
	e = m.G18
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn3681(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+783088)
	return b
}
func Fn3683(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn3704(m *base.Module, l0 int32) {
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
	Fn3705(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3711(m *base.Module, l0 int32) int32 {
	Fn3705(m, l0)
	return 0
}
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn3715(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3720(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3722(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3724(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3747(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+783928)
	return b
}
func Fn3749(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn3775(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn3800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn3802(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn3805(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3810(m, a+2003, l0, l1, l2)
	return b
}
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3810(m, a+2005, l0, l1, l2)
	return b
}
func Fn3818(m *base.Module, l0 int32) {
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
	Fn3819(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3825(m *base.Module, l0 int32) int32 {
	Fn3819(m, l0)
	return 0
}
func Fn3826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn3829(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3834(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3837(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3838(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn3895(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+785832)
	return b
}
func Fn3897(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn3923(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn3925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3930(m *base.Module, l0 int32) {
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
	Fn3931(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3937(m *base.Module, l0 int32) int32 {
	Fn3931(m, l0)
	return 0
}
func Fn3938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn3941(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3946(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3948(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3949(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3950(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3984(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+786960)
	return b
}
func Fn3986(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn4007(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn4008(m *base.Module, l0 int32) {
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
	Fn4009(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4015(m *base.Module, l0 int32) int32 {
	Fn4009(m, l0)
	return 0
}
func Fn4016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn4019(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4024(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4026(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4027(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4028(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4043(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+787796)
	return b
}
func Fn4045(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn4064(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn4065(m *base.Module, l0 int32) {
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
	Fn4066(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4072(m *base.Module, l0 int32) int32 {
	Fn4066(m, l0)
	return 0
}
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn4076(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4082(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4084(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4086(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4117(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+788772)
	return b
}
func Fn4119(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn4147(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn4174(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn4177(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4183(m *base.Module, l0 int32) {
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
	Fn4184(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4190(m *base.Module, l0 int32) int32 {
	Fn4184(m, l0)
	return 0
}
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn4194(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4199(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4201(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4202(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4203(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4242(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+790352)
	return b
}
func Fn4244(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn4302(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn4304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn4307(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4312(m, a+2248, l0, l1, l2)
	return b
}
func Fn4318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4312(m, a+2250, l0, l1, l2)
	return b
}
func Fn4322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4312(m, a+2252, l0, l1, l2)
	return b
}
func Fn4329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4312(m, a+2254, l0, l1, l2)
	return b
}
func Fn4332(m *base.Module, l0 int32) {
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
	Fn4333(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4339(m *base.Module, l0 int32) int32 {
	Fn4333(m, l0)
	return 0
}
func Fn4340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn4343(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4348(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4350(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4351(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4352(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4426(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+793216)
	return b
}
func Fn4428(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn4453(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn4454(m *base.Module, l0 int32) {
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
	Fn4455(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4461(m *base.Module, l0 int32) int32 {
	Fn4455(m, l0)
	return 0
}
func Fn4462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn4465(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4470(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4472(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4473(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4474(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn4543(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+794432)
	return b
}
func Fn4545(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn4570(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn4571(m *base.Module, l0 int32) {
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
	Fn4572(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4578(m *base.Module, l0 int32) int32 {
	Fn4572(m, l0)
	return 0
}
func Fn4579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn4582(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4587(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4589(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4590(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4591(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4630(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+795444)
	return b
}
func Fn4632(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn4664(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn4690(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn4692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn4695(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4701(m, a+2441, l0, l1, l2)
	return b
}
func Fn4707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4701(m, a+2443, l0, l1, l2)
	return b
}
func Fn4712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4701(m, a+2445, l0, l1, l2)
	return b
}
func Fn4717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4701(m, a+2447, l0, l1, l2)
	return b
}
func Fn4721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4701(m, a+2449, l0, l1, l2)
	return b
}
func Fn4728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4701(m, a+2451, l0, l1, l2)
	return b
}
func Fn4731(m *base.Module, l0 int32) {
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
	Fn4732(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4738(m *base.Module, l0 int32) int32 {
	Fn4732(m, l0)
	return 0
}
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn4742(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4747(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4749(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4750(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4751(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn4825(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+798472)
	return b
}
func Fn4827(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn4848(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn4849(m *base.Module, l0 int32) {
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
	Fn4850(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4856(m *base.Module, l0 int32) int32 {
	Fn4850(m, l0)
	return 0
}
func Fn4857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn4860(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4865(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4867(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4868(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4869(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4892(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+799332)
	return b
}
func Fn4894(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn4955(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn4981(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn4983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn4986(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2583, l0, l1, l2)
	return b
}
func Fn4996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2585, l0, l1, l2)
	return b
}
func Fn5004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2587, l0, l1, l2)
	return b
}
func Fn5010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2589, l0, l1, l2)
	return b
}
func Fn5016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2591, l0, l1, l2)
	return b
}
func Fn5020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2593, l0, l1, l2)
	return b
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2595, l0, l1, l2)
	return b
}
func Fn5032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2597, l0, l1, l2)
	return b
}
func Fn5038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2599, l0, l1, l2)
	return b
}
func Fn5043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2601, l0, l1, l2)
	return b
}
func Fn5048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2603, l0, l1, l2)
	return b
}
func Fn5052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2605, l0, l1, l2)
	return b
}
func Fn5059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2607, l0, l1, l2)
	return b
}
func Fn5065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2609, l0, l1, l2)
	return b
}
func Fn5070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2611, l0, l1, l2)
	return b
}
func Fn5075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2613, l0, l1, l2)
	return b
}
func Fn5080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2615, l0, l1, l2)
	return b
}
func Fn5086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2617, l0, l1, l2)
	return b
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2619, l0, l1, l2)
	return b
}
func Fn5097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2621, l0, l1, l2)
	return b
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2623, l0, l1, l2)
	return b
}
func Fn5107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4992(m, a+2625, l0, l1, l2)
	return b
}
func Fn5110(m *base.Module, l0 int32) {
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
	Fn5111(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5117(m *base.Module, l0 int32) int32 {
	Fn5111(m, l0)
	return 0
}
func Fn5118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn5121(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5126(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5128(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5129(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5130(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5413(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+809448)
	return b
}
func Fn5415(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn5433(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn5434(m *base.Module, l0 int32) {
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
	Fn5435(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5441(m *base.Module, l0 int32) int32 {
	Fn5435(m, l0)
	return 0
}
func Fn5442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn5445(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5450(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5452(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5453(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5454(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5466(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+810268)
	return b
}
func Fn5468(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn5502(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn5526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn5528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn5531(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5536(m, a+2986, l0, l1, l2)
	return b
}
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5536(m, a+2988, l0, l1, l2)
	return b
}
func Fn5545(m *base.Module, l0 int32) {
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
	Fn5546(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5552(m *base.Module, l0 int32) int32 {
	Fn5546(m, l0)
	return 0
}
func Fn5553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn5556(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5561(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5563(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5564(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5565(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5616(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+812112)
	return b
}
func Fn5618(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn5652(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn5654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5658(m, a+3056, l0, l1, l2)
	return b
}
func Fn5664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5658(m, a+3058, l0, l1, l2)
	return b
}
func Fn5668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5658(m, a+3060, l0, l1, l2)
	return b
}
func Fn5676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5658(m, a+3062, l0, l1, l2)
	return b
}
func Fn5682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5658(m, a+3064, l0, l1, l2)
	return b
}
func Fn5688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5658(m, a+3066, l0, l1, l2)
	return b
}
func Fn5691(m *base.Module, l0 int32) {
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
	Fn5692(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5698(m *base.Module, l0 int32) int32 {
	Fn5692(m, l0)
	return 0
}
func Fn5699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn5702(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5707(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5709(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5710(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5711(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5762(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+814792)
	return b
}
func Fn5764(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn5797(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn5823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn5825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn5828(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5834(m, a+3152, l0, l1, l2)
	return b
}
func Fn5839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5834(m, a+3154, l0, l1, l2)
	return b
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5834(m, a+3156, l0, l1, l2)
	return b
}
func Fn5849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5834(m, a+3158, l0, l1, l2)
	return b
}
func Fn5853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5834(m, a+3160, l0, l1, l2)
	return b
}
func Fn5858(m *base.Module, l0 int32) {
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
	Fn5859(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5865(m *base.Module, l0 int32) int32 {
	Fn5859(m, l0)
	return 0
}
func Fn5866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn5869(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5874(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5876(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5877(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5878(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5971(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+817904)
	return b
}
func Fn5973(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6001(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn6028(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn6031(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6037(m *base.Module, l0 int32) {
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
	Fn6038(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6044(m *base.Module, l0 int32) int32 {
	Fn6038(m, l0)
	return 0
}
func Fn6045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn6048(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6053(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6055(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6056(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6057(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn6102(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+819576)
	return b
}
func Fn6104(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6137(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn6164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn6167(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6173(m, a+3325, l0, l1, l2)
	return b
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6173(m, a+3327, l0, l1, l2)
	return b
}
func Fn6183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6173(m, a+3329, l0, l1, l2)
	return b
}
func Fn6188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6173(m, a+3331, l0, l1, l2)
	return b
}
func Fn6193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6173(m, a+3333, l0, l1, l2)
	return b
}
func Fn6196(m *base.Module, l0 int32) {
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
	Fn6197(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6203(m *base.Module, l0 int32) int32 {
	Fn6197(m, l0)
	return 0
}
func Fn6204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn6207(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6212(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6214(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6215(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6216(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6259(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+822032)
	return b
}
func Fn6261(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6283(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6284(m *base.Module, l0 int32) {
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
	Fn6285(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6291(m *base.Module, l0 int32) int32 {
	Fn6285(m, l0)
	return 0
}
func Fn6292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn6295(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6300(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6302(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6303(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6304(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6324(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+822856)
	return b
}
func Fn6326(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6353(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6354(m *base.Module, l0 int32) {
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
	Fn6355(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6361(m *base.Module, l0 int32) int32 {
	Fn6355(m, l0)
	return 0
}
func Fn6362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn6365(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6370(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6372(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6373(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6374(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6405(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+823868)
	return b
}
func Fn6407(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6428(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6429(m *base.Module, l0 int32) {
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
	Fn6430(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6436(m *base.Module, l0 int32) int32 {
	Fn6430(m, l0)
	return 0
}
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn6440(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6445(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6447(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6448(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6449(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6485(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+824840)
	return b
}
func Fn6487(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6510(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6517(m *base.Module, l0 int32) {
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
	Fn6518(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6524(m *base.Module, l0 int32) int32 {
	Fn6518(m, l0)
	return 0
}
func Fn6525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn6528(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6533(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6535(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6536(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6537(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6569(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+825992)
	return b
}
func Fn6571(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6602(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6609(m *base.Module, l0 int32) {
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
	Fn6610(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6616(m *base.Module, l0 int32) int32 {
	Fn6610(m, l0)
	return 0
}
func Fn6617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn6620(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6625(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6627(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6628(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6629(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = m.Env.PyModuleDef_Init(m, a+827840)
	return b
}
func Fn6709(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6735(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn6763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn6766(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6772(m, a+3640, l0, l1, l2)
	return b
}
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6772(m, a+3642, l0, l1, l2)
	return b
}
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6772(m, a+3644, l0, l1, l2)
	return b
}
func Fn6786(m *base.Module, l0 int32) {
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
	Fn6787(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6793(m *base.Module, l0 int32) int32 {
	Fn6787(m, l0)
	return 0
}
func Fn6794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn6797(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6802(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6804(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6805(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6806(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6897(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+830392)
	return b
}
func Fn6899(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6916(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6923(m *base.Module, l0 int32) {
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
	Fn6924(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6930(m *base.Module, l0 int32) int32 {
	Fn6924(m, l0)
	return 0
}
func Fn6931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn6934(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6940(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6942(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6943(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6944(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6973(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+831440)
	return b
}
func Fn6975(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn6996(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn6997(m *base.Module, l0 int32) {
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
	Fn6998(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7004(m *base.Module, l0 int32) int32 {
	Fn6998(m, l0)
	return 0
}
func Fn7005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn7008(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7013(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7015(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7016(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7017(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7053(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+832432)
	return b
}
func Fn7055(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn7078(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn7079(m *base.Module, l0 int32) {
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
	Fn7080(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7086(m *base.Module, l0 int32) int32 {
	Fn7080(m, l0)
	return 0
}
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn7090(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7095(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7097(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7098(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7099(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7123(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+833352)
	return b
}
func Fn7125(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn7173(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn7199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn7201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn7204(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7208(m, a+3853, l0, l1, l2)
	return b
}
func Fn7213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7208(m, a+3855, l0, l1, l2)
	return b
}
func Fn7218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7208(m, a+3857, l0, l1, l2)
	return b
}
func Fn7222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7208(m, a+3859, l0, l1, l2)
	return b
}
func Fn7228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7208(m, a+3861, l0, l1, l2)
	return b
}
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7208(m, a+3863, l0, l1, l2)
	return b
}
func Fn7238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7208(m, a+3865, l0, l1, l2)
	return b
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7208(m, a+3867, l0, l1, l2)
	return b
}
func Fn7248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7208(m, a+3869, l0, l1, l2)
	return b
}
func Fn7251(m *base.Module, l0 int32) {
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
	Fn7252(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7258(m *base.Module, l0 int32) int32 {
	Fn7252(m, l0)
	return 0
}
func Fn7259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn7262(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7267(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7269(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7270(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7271(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7352(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+837152)
	return b
}
func Fn7354(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn7383(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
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
func Fn7398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn7401(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7406(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7408(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7409(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7410(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7430(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7436(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+838248)
	return b
}
func Fn7438(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn7468(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn7469(m *base.Module, l0 int32) {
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
	Fn7470(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7476(m *base.Module, l0 int32) int32 {
	Fn7470(m, l0)
	return 0
}
func Fn7477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn7480(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7485(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7487(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7488(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7489(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7516(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+839264)
	return b
}
func Fn7518(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn7571(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn7597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn7599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn7602(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7608(m, a+4074, l0, l1, l2)
	return b
}
func Fn7607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7608(m, a+4076, l0, l1, l2)
	return b
}
func Fn7615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7608(m, a+4078, l0, l1, l2)
	return b
}
func Fn7621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7608(m, a+4080, l0, l1, l2)
	return b
}
func Fn7627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7608(m, a+4082, l0, l1, l2)
	return b
}
func Fn7633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7608(m, a+4084, l0, l1, l2)
	return b
}
func Fn7642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7608(m, a+4086, l0, l1, l2)
	return b
}
func Fn7646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7608(m, a+4088, l0, l1, l2)
	return b
}
func Fn7653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7608(m, a+4090, l0, l1, l2)
	return b
}
func Fn7656(m *base.Module, l0 int32) {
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
	Fn7657(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7663(m *base.Module, l0 int32) int32 {
	Fn7657(m, l0)
	return 0
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn7667(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7672(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7674(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7675(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7676(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn7775(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7780(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+844584)
	return b
}
func Fn7782(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn7820(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn7845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn7847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn7850(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7856(m, a+4225, l0, l1, l2)
	return b
}
func Fn7855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7856(m, a+4227, l0, l1, l2)
	return b
}
func Fn7867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7856(m, a+4229, l0, l1, l2)
	return b
}
func Fn7871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7856(m, a+4231, l0, l1, l2)
	return b
}
func Fn7877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7856(m, a+4233, l0, l1, l2)
	return b
}
func Fn7882(m *base.Module, l0 int32) {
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
	Fn7883(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7889(m *base.Module, l0 int32) int32 {
	Fn7883(m, l0)
	return 0
}
func Fn7890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn7893(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7898(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7900(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7901(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7902(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7966(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+847660)
	return b
}
func Fn7968(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn8011(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn8037(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn8039(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn8042(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4345, l0, l1, l2)
	return b
}
func Fn8047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4347, l0, l1, l2)
	return b
}
func Fn8055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4349, l0, l1, l2)
	return b
}
func Fn8065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4351, l0, l1, l2)
	return b
}
func Fn8071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4353, l0, l1, l2)
	return b
}
func Fn8076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4355, l0, l1, l2)
	return b
}
func Fn8082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4357, l0, l1, l2)
	return b
}
func Fn8087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4359, l0, l1, l2)
	return b
}
func Fn8092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4361, l0, l1, l2)
	return b
}
func Fn8097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8048(m, a+4363, l0, l1, l2)
	return b
}
func Fn8100(m *base.Module, l0 int32) {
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
	Fn8101(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8107(m *base.Module, l0 int32) int32 {
	Fn8101(m, l0)
	return 0
}
func Fn8108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn8111(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8116(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8118(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8119(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8120(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8141(m *base.Module) {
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
	e = m.G18
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn8262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn8365(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+854024)
	return b
}
func Fn8367(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn8400(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn8402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8406(m, a+4601, l0, l1, l2)
	return b
}
func Fn8410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8406(m, a+4603, l0, l1, l2)
	return b
}
func Fn8415(m *base.Module, l0 int32) {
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
	Fn8416(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8422(m *base.Module, l0 int32) int32 {
	Fn8416(m, l0)
	return 0
}
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn8426(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8431(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8433(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8434(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8435(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8572(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+856904)
	return b
}
func Fn8574(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn8600(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn8601(m *base.Module, l0 int32) {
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
	Fn8602(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8608(m *base.Module, l0 int32) int32 {
	Fn8602(m, l0)
	return 0
}
func Fn8609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn8612(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8617(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8619(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8620(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8621(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8646(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+858016)
	return b
}
func Fn8648(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn8665(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn8666(m *base.Module, l0 int32) {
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
	Fn8667(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8673(m *base.Module, l0 int32) int32 {
	Fn8667(m, l0)
	return 0
}
func Fn8674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn8677(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8683(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8685(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8686(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8687(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8710(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+858828)
	return b
}
func Fn8712(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn8743(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn8768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn8770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn8773(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8779(m, a+4799, l0, l1, l2)
	return b
}
func Fn8784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8779(m, a+4801, l0, l1, l2)
	return b
}
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8779(m, a+4803, l0, l1, l2)
	return b
}
func Fn8794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8779(m, a+4805, l0, l1, l2)
	return b
}
func Fn8799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8779(m, a+4807, l0, l1, l2)
	return b
}
func Fn8802(m *base.Module, l0 int32) {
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
	Fn8803(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8809(m *base.Module, l0 int32) int32 {
	Fn8803(m, l0)
	return 0
}
func Fn8810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn8813(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8818(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8820(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8821(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8822(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8860(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+861332)
	return b
}
func Fn8862(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn8907(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn8932(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn8934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn8937(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8942(m, a+4883, l0, l1, l2)
	return b
}
func Fn8946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8942(m, a+4885, l0, l1, l2)
	return b
}
func Fn8954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8942(m, a+4887, l0, l1, l2)
	return b
}
func Fn8960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8942(m, a+4889, l0, l1, l2)
	return b
}
func Fn8963(m *base.Module, l0 int32) {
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
	Fn8964(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8970(m *base.Module, l0 int32) int32 {
	Fn8964(m, l0)
	return 0
}
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn8974(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8979(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8981(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8982(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8983(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9149(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+865840)
	return b
}
func Fn9151(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn9159(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+865936)
	return b
}
func Fn9161(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn9181(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn9207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn9209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn9212(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9218(m *base.Module, l0 int32) {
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
	Fn9219(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9225(m *base.Module, l0 int32) int32 {
	Fn9219(m, l0)
	return 0
}
func Fn9226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn9229(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9234(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9236(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9237(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9238(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9265(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+867432)
	return b
}
func Fn9267(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn9302(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn9327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn9329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn9332(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9338(m, a+5121, l0, l1, l2)
	return b
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9338(m, a+5123, l0, l1, l2)
	return b
}
func Fn9349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9338(m, a+5125, l0, l1, l2)
	return b
}
func Fn9353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9338(m, a+5127, l0, l1, l2)
	return b
}
func Fn9360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9338(m, a+5129, l0, l1, l2)
	return b
}
func Fn9365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9338(m, a+5131, l0, l1, l2)
	return b
}
func Fn9369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9338(m, a+5133, l0, l1, l2)
	return b
}
func Fn9375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9338(m, a+5135, l0, l1, l2)
	return b
}
func Fn9380(m *base.Module, l0 int32) {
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
	Fn9381(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9387(m *base.Module, l0 int32) int32 {
	Fn9381(m, l0)
	return 0
}
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn9391(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9396(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9398(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9399(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9400(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9476(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+871216)
	return b
}
func Fn9478(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn9526(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn9552(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn9554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn9557(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5253, l0, l1, l2)
	return b
}
func Fn9566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5255, l0, l1, l2)
	return b
}
func Fn9571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5257, l0, l1, l2)
	return b
}
func Fn9575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5259, l0, l1, l2)
	return b
}
func Fn9581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5261, l0, l1, l2)
	return b
}
func Fn9585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5263, l0, l1, l2)
	return b
}
func Fn9591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5265, l0, l1, l2)
	return b
}
func Fn9596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5267, l0, l1, l2)
	return b
}
func Fn9601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5269, l0, l1, l2)
	return b
}
func Fn9606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9561(m, a+5271, l0, l1, l2)
	return b
}
func Fn9609(m *base.Module, l0 int32) {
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
	Fn9610(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9616(m *base.Module, l0 int32) int32 {
	Fn9610(m, l0)
	return 0
}
func Fn9617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn9620(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9625(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9627(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9628(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9629(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9710(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+875184)
	return b
}
func Fn9712(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn9741(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn9742(m *base.Module, l0 int32) {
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
	Fn9743(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9749(m *base.Module, l0 int32) int32 {
	Fn9743(m, l0)
	return 0
}
func Fn9750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn9753(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9758(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9760(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9761(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9762(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9799(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+876200)
	return b
}
func Fn9801(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn9844(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn9869(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn9871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn9874(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9880(m, a+5422, l0, l1, l2)
	return b
}
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn9886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9880(m, a+5424, l0, l1, l2)
	return b
}
func Fn9891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9880(m, a+5426, l0, l1, l2)
	return b
}
func Fn9897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9880(m, a+5428, l0, l1, l2)
	return b
}
func Fn9901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9880(m, a+5430, l0, l1, l2)
	return b
}
func Fn9907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9880(m, a+5432, l0, l1, l2)
	return b
}
func Fn9910(m *base.Module, l0 int32) {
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
	Fn9911(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9917(m *base.Module, l0 int32) int32 {
	Fn9911(m, l0)
	return 0
}
func Fn9918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn9921(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9926(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9928(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9929(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9930(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10002(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+879572)
	return b
}
func Fn10004(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn10029(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn10030(m *base.Module, l0 int32) {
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
	Fn10031(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10037(m *base.Module, l0 int32) int32 {
	Fn10031(m, l0)
	return 0
}
func Fn10038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn10041(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10046(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10048(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10049(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10050(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10113(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+880536)
	return b
}
func Fn10115(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn10144(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn10146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10150(m, a+5574, l0, l1, l2)
	return b
}
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10150(m, a+5576, l0, l1, l2)
	return b
}
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10150(m, a+5578, l0, l1, l2)
	return b
}
func Fn10165(m *base.Module, l0 int32) {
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
	Fn10166(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10172(m *base.Module, l0 int32) int32 {
	Fn10166(m, l0)
	return 0
}
func Fn10173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn10176(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10181(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10183(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10184(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10185(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10232(m *base.Module) {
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
	e = m.G18
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn10251(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+882340)
	return b
}
func Fn10253(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn10290(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn10315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10317(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10320(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10326(m, a+5640, l0, l1, l2)
	return b
}
func Fn10325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10326(m, a+5642, l0, l1, l2)
	return b
}
func Fn10336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10326(m, a+5644, l0, l1, l2)
	return b
}
func Fn10340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10326(m, a+5646, l0, l1, l2)
	return b
}
func Fn10347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10326(m, a+5648, l0, l1, l2)
	return b
}
func Fn10350(m *base.Module, l0 int32) {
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
	Fn10351(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10357(m *base.Module, l0 int32) int32 {
	Fn10351(m, l0)
	return 0
}
func Fn10358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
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
func Fn10366(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10368(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10369(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10370(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn10440(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+885216)
	return b
}
func Fn10442(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn10474(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn10501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10506(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10511(m, a+5737, l0, l1, l2)
	return b
}
func Fn10516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10511(m, a+5739, l0, l1, l2)
	return b
}
func Fn10521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10511(m, a+5741, l0, l1, l2)
	return b
}
func Fn10526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10511(m, a+5743, l0, l1, l2)
	return b
}
func Fn10529(m *base.Module, l0 int32) {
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
	Fn10530(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10536(m *base.Module, l0 int32) int32 {
	Fn10530(m, l0)
	return 0
}
func Fn10537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn10540(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10545(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10547(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10548(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10549(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10598(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+887624)
	return b
}
func Fn10600(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn10628(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn10652(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10654(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10657(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10662(m, a+5823, l0, l1, l2)
	return b
}
func Fn10667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10662(m, a+5825, l0, l1, l2)
	return b
}
func Fn10670(m *base.Module, l0 int32) {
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
	Fn10671(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10677(m *base.Module, l0 int32) int32 {
	Fn10671(m, l0)
	return 0
}
func Fn10678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn10681(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10686(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10688(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10689(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10690(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10738(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+889860)
	return b
}
func Fn10740(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn10782(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn10808(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn10813(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10819(m, a+5914, l0, l1, l2)
	return b
}
func Fn10818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10819(m, a+5916, l0, l1, l2)
	return b
}
func Fn10830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10819(m, a+5918, l0, l1, l2)
	return b
}
func Fn10835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10819(m, a+5920, l0, l1, l2)
	return b
}
func Fn10840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10819(m, a+5922, l0, l1, l2)
	return b
}
func Fn10845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10819(m, a+5924, l0, l1, l2)
	return b
}
func Fn10850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10819(m, a+5926, l0, l1, l2)
	return b
}
func Fn10855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10819(m, a+5928, l0, l1, l2)
	return b
}
func Fn10858(m *base.Module, l0 int32) {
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
	Fn10859(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10865(m *base.Module, l0 int32) int32 {
	Fn10859(m, l0)
	return 0
}
func Fn10866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn10869(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10874(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10876(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10877(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10878(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10996(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+893836)
	return b
}
func Fn10998(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn11016(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn11017(m *base.Module, l0 int32) {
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
	Fn11018(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11024(m *base.Module, l0 int32) int32 {
	Fn11018(m, l0)
	return 0
}
func Fn11025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn11028(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11034(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11036(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11037(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11038(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11085(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+894816)
	return b
}
func Fn11087(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn11130(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+113267)
	return b
}
func Fn11159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn11164(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G21
	d = m.G22
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6094, l0, l1, l2)
	return b
}
func Fn11169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn11174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6096, l0, l1, l2)
	return b
}
func Fn11181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6098, l0, l1, l2)
	return b
}
func Fn11185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6100, l0, l1, l2)
	return b
}
func Fn11192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6102, l0, l1, l2)
	return b
}
func Fn11196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6104, l0, l1, l2)
	return b
}
func Fn11203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6106, l0, l1, l2)
	return b
}
func Fn11208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6108, l0, l1, l2)
	return b
}
func Fn11212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6110, l0, l1, l2)
	return b
}
func Fn11218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11170(m, a+6112, l0, l1, l2)
	return b
}
func Fn11221(m *base.Module, l0 int32) {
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
	Fn11222(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11228(m *base.Module, l0 int32) int32 {
	Fn11222(m, l0)
	return 0
}
func Fn11229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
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
func Fn11237(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11239(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11240(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11241(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11273(m *base.Module, l0 int32, l1 int32) int32 {
	var b, e, a, c, d int32
	b = m.Env.PySet_Contains(m, l1, l0)
	if -1 < b {
		a = b
	} else {
		e = Fn11289(m, l1, l0)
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
func Fn11290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
