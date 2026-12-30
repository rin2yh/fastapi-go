//go:build !arm64 && !amd64

package p173

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p172"
	"unsafe"
)

func Fn233(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+651536)
	return b
}
func Fn276(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn288(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn312(m, a+9, l0, l1, l2)
	return b
}
func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn312(m, a+11, l0, l1, l2)
	return b
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn312(m, a+13, l0, l1, l2)
	return b
}
func Fn337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn312(m, a+15, l0, l1, l2)
	return b
}
func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn312(m, a+17, l0, l1, l2)
	return b
}
func Fn347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn312(m, a+19, l0, l1, l2)
	return b
}
func Fn351(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn352(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn369(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn370(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn371(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn381(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn477(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+655576)
	return b
}
func Fn479(m *base.Module, l0 int32) {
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
func Fn505(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn512(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn513(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn530(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn531(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn532(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn555(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+656668)
	return b
}
func Fn557(m *base.Module, l0 int32) {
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
func Fn601(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn613(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn627(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn629(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+193, l0, l1, l2)
	return b
}
func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+195, l0, l1, l2)
	return b
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+197, l0, l1, l2)
	return b
}
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+199, l0, l1, l2)
	return b
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+201, l0, l1, l2)
	return b
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+203, l0, l1, l2)
	return b
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+205, l0, l1, l2)
	return b
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+207, l0, l1, l2)
	return b
}
func Fn680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+209, l0, l1, l2)
	return b
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+211, l0, l1, l2)
	return b
}
func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn638(m, a+213, l0, l1, l2)
	return b
}
func Fn693(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn694(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn700(m *base.Module, l0 int32) int32 {
	Fn694(m, l0)
	return 0
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn711(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn712(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn713(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn723(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn804(m *base.Module) {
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
	e = m.G27
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn811(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+661132)
	return b
}
func Fn813(m *base.Module, l0 int32) {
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
func Fn839(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn846(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn847(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn853(m *base.Module, l0 int32) int32 {
	Fn847(m, l0)
	return 0
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn864(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn865(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn866(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn876(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn892(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+662384)
	return b
}
func Fn894(m *base.Module, l0 int32) {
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
func Fn959(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn971(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn984(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn986(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn989(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+383, l0, l1, l2)
	return b
}
func Fn998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+385, l0, l1, l2)
	return b
}
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+387, l0, l1, l2)
	return b
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+389, l0, l1, l2)
	return b
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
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
	b = Fn994(m, a+391, l0, l1, l2)
	return b
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+393, l0, l1, l2)
	return b
}
func Fn1023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+395, l0, l1, l2)
	return b
}
func Fn1029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+397, l0, l1, l2)
	return b
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+399, l0, l1, l2)
	return b
}
func Fn1040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+401, l0, l1, l2)
	return b
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+403, l0, l1, l2)
	return b
}
func Fn1052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+405, l0, l1, l2)
	return b
}
func Fn1057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+407, l0, l1, l2)
	return b
}
func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+409, l0, l1, l2)
	return b
}
func Fn1067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+411, l0, l1, l2)
	return b
}
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+413, l0, l1, l2)
	return b
}
func Fn1077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+415, l0, l1, l2)
	return b
}
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+417, l0, l1, l2)
	return b
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+419, l0, l1, l2)
	return b
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+421, l0, l1, l2)
	return b
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+423, l0, l1, l2)
	return b
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+425, l0, l1, l2)
	return b
}
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+427, l0, l1, l2)
	return b
}
func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+429, l0, l1, l2)
	return b
}
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn994(m, a+431, l0, l1, l2)
	return b
}
func Fn1121(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1122(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1128(m *base.Module, l0 int32) int32 {
	Fn1122(m, l0)
	return 0
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1139(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1140(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1141(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1151(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn1230(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(c) {
		b = m.Env.X_PyLong_Copy(m, l0)
		a = m.M
		if b != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = f & -4
			return b
		}
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = m.Env.PyLong_FromSize_t(m, d)
	a = m.M
	return e
}
func Fn1325(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+670820)
	return b
}
func Fn1327(m *base.Module, l0 int32) {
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
func Fn1361(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn1373(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1384(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1386(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1389(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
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
func Fn1393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1395(m, a+671, l0, l1, l2)
	return b
}
func Fn1400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1395(m, a+673, l0, l1, l2)
	return b
}
func Fn1405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1395(m, a+675, l0, l1, l2)
	return b
}
func Fn1408(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1409(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1415(m *base.Module, l0 int32) int32 {
	Fn1409(m, l0)
	return 0
}
func Fn1416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1426(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1427(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1428(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1448(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn1503(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+673384)
	return b
}
func Fn1505(m *base.Module, l0 int32) {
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
func Fn1546(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn1558(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1572(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1574(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1577(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+774, l0, l1, l2)
	return b
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+776, l0, l1, l2)
	return b
}
func Fn1592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+778, l0, l1, l2)
	return b
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+780, l0, l1, l2)
	return b
}
func Fn1604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+782, l0, l1, l2)
	return b
}
func Fn1609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+784, l0, l1, l2)
	return b
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+786, l0, l1, l2)
	return b
}
func Fn1619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+788, l0, l1, l2)
	return b
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+790, l0, l1, l2)
	return b
}
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+792, l0, l1, l2)
	return b
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1583(m, a+794, l0, l1, l2)
	return b
}
func Fn1637(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1638(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1644(m *base.Module, l0 int32) int32 {
	Fn1638(m, l0)
	return 0
}
func Fn1645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1655(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1656(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1657(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1667(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn1704(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(c) {
		b = m.Env.X_PyLong_Copy(m, l0)
		a = m.M
		if b != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = f & -4
			return b
		}
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = m.Env.PyLong_FromSize_t(m, d)
	a = m.M
	return e
}
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn1730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn1780(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+678324)
	return b
}
func Fn1782(m *base.Module, l0 int32) {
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
func Fn1817(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn1829(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1830(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1845(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1847(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1850(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1856(m, a+946, l0, l1, l2)
	return b
}
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1856(m, a+948, l0, l1, l2)
	return b
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1856(m, a+950, l0, l1, l2)
	return b
}
func Fn1874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1856(m, a+952, l0, l1, l2)
	return b
}
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1856(m, a+954, l0, l1, l2)
	return b
}
func Fn1886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1856(m, a+956, l0, l1, l2)
	return b
}
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1856(m, a+958, l0, l1, l2)
	return b
}
func Fn1896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn1856(m, a+960, l0, l1, l2)
	return b
}
func Fn1899(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn1900(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1906(m *base.Module, l0 int32) int32 {
	Fn1900(m, l0)
	return 0
}
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1917(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1918(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1919(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1929(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn2043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn2049(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+682312)
	return b
}
func Fn2051(m *base.Module, l0 int32) {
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
func Fn2072(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn2084(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn2097(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2099(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2102(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2108(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2109(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2115(m *base.Module, l0 int32) int32 {
	Fn2109(m, l0)
	return 0
}
func Fn2116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2126(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2127(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2128(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2144(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+683724)
	return b
}
func Fn2146(m *base.Module, l0 int32) {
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
func Fn2164(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn2176(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn2191(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2193(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2196(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2202(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2203(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2209(m *base.Module, l0 int32) int32 {
	Fn2203(m, l0)
	return 0
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2220(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2221(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2222(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2254(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+685208)
	return b
}
func Fn2256(m *base.Module, l0 int32) {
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
func Fn2281(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn2282(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2283(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2289(m *base.Module, l0 int32) int32 {
	Fn2283(m, l0)
	return 0
}
func Fn2290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2300(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2301(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2302(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2330(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+686188)
	return b
}
func Fn2332(m *base.Module, l0 int32) {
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
func Fn2345(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+686272)
	return b
}
func Fn2347(m *base.Module, l0 int32) {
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
func Fn2388(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn2400(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn2412(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2414(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2417(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2423(m, a+1255, l0, l1, l2)
	return b
}
func Fn2428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2423(m, a+1257, l0, l1, l2)
	return b
}
func Fn2431(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2432(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2438(m *base.Module, l0 int32) int32 {
	Fn2432(m, l0)
	return 0
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2449(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2450(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2451(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2461(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn2606(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+692440)
	return b
}
func Fn2608(m *base.Module, l0 int32) {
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
func Fn2612(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+692528)
	return b
}
func Fn2614(m *base.Module, l0 int32) {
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
func Fn2616(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+692624)
	return b
}
func Fn2618(m *base.Module, l0 int32) {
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
func Fn2644(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn2645(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2646(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2652(m *base.Module, l0 int32) int32 {
	Fn2646(m, l0)
	return 0
}
func Fn2653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2663(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2664(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2665(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2675(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn2694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn2701(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+693640)
	return b
}
func Fn2703(m *base.Module, l0 int32) {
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
func Fn2724(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn2725(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2726(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2732(m *base.Module, l0 int32) int32 {
	Fn2726(m, l0)
	return 0
}
func Fn2733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2743(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2744(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2745(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2760(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+694464)
	return b
}
func Fn2762(m *base.Module, l0 int32) {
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
func Fn2807(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn2819(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn2833(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2835(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2838(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2844(m, a+1524, l0, l1, l2)
	return b
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn2850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2844(m, a+1526, l0, l1, l2)
	return b
}
func Fn2851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn2856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2844(m, a+1528, l0, l1, l2)
	return b
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2844(m, a+1530, l0, l1, l2)
	return b
}
func Fn2867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn2844(m, a+1532, l0, l1, l2)
	return b
}
func Fn2870(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn2871(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2877(m *base.Module, l0 int32) int32 {
	Fn2871(m, l0)
	return 0
}
func Fn2878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2888(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2889(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2890(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2906(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn2911(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn3033(m *base.Module) {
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
	e = m.G27
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn3070(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+698456)
	return b
}
func Fn3072(m *base.Module, l0 int32) {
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
func Fn3103(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn3104(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3105(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3111(m *base.Module, l0 int32) int32 {
	Fn3105(m, l0)
	return 0
}
func Fn3112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3122(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3123(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3124(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn3193(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+699880)
	return b
}
func Fn3195(m *base.Module, l0 int32) {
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
func Fn3224(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn3231(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3232(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3238(m *base.Module, l0 int32) int32 {
	Fn3232(m, l0)
	return 0
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3249(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3250(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3251(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3282(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn3303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn3305(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+701184)
	return b
}
func Fn3307(m *base.Module, l0 int32) {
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
func Fn3343(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn3355(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn3369(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3371(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3380(m, a+1793, l0, l1, l2)
	return b
}
func Fn3379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3380(m, a+1795, l0, l1, l2)
	return b
}
func Fn3388(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3389(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3395(m *base.Module, l0 int32) int32 {
	Fn3389(m, l0)
	return 0
}
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3406(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3408(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn3484(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn3494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn3550(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+703792)
	return b
}
func Fn3552(m *base.Module, l0 int32) {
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
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn3580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3584(m, a+1891, l0, l1, l2)
	return b
}
func Fn3590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn3584(m, a+1893, l0, l1, l2)
	return b
}
func Fn3593(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3594(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3600(m *base.Module, l0 int32) int32 {
	Fn3594(m, l0)
	return 0
}
func Fn3601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3611(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3612(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3613(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3646(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn3651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn3678(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(c) {
		b = m.Env.X_PyLong_Copy(m, l0)
		a = m.M
		if b != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = f & -4
			return b
		}
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = m.Env.PyLong_FromSize_t(m, d)
	a = m.M
	return e
}
func Fn3681(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+705512)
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
func Fn3702(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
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
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3722(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3743(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+706384)
	return b
}
func Fn3745(m *base.Module, l0 int32) {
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
func Fn3772(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn3773(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3774(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3780(m *base.Module, l0 int32) int32 {
	Fn3774(m, l0)
	return 0
}
func Fn3781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3791(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3792(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3793(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3831(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn3866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn3888(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+708032)
	return b
}
func Fn3890(m *base.Module, l0 int32) {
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
func Fn3924(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn3936(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn3948(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3950(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3959(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn3960(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn3966(m *base.Module, l0 int32) int32 {
	Fn3960(m, l0)
	return 0
}
func Fn3967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3977(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3978(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3979(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn4036(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+709912)
	return b
}
func Fn4038(m *base.Module, l0 int32) {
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
func Fn4087(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn4099(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4112(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4114(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4117(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4123(m, a+2138, l0, l1, l2)
	return b
}
func Fn4122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4123(m, a+2140, l0, l1, l2)
	return b
}
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4123(m, a+2142, l0, l1, l2)
	return b
}
func Fn4139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4123(m, a+2144, l0, l1, l2)
	return b
}
func Fn4147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4123(m, a+2146, l0, l1, l2)
	return b
}
func Fn4153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4123(m, a+2148, l0, l1, l2)
	return b
}
func Fn4157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4123(m, a+2150, l0, l1, l2)
	return b
}
func Fn4164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4123(m, a+2152, l0, l1, l2)
	return b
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
func Fn4175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4185(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4186(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4187(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn4290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn4310(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn4339(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+714648)
	return b
}
func Fn4341(m *base.Module, l0 int32) {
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
func Fn4363(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn4375(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4388(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4390(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4393(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4399(m, a+2300, l0, l1, l2)
	return b
}
func Fn4404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4399(m, a+2302, l0, l1, l2)
	return b
}
func Fn4407(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4408(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4414(m *base.Module, l0 int32) int32 {
	Fn4408(m, l0)
	return 0
}
func Fn4415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4425(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4426(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4427(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4458(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+716560)
	return b
}
func Fn4460(m *base.Module, l0 int32) {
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
func Fn4504(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn4506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4510(m, a+2377, l0, l1, l2)
	return b
}
func Fn4509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4510(m, a+2379, l0, l1, l2)
	return b
}
func Fn4517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4519(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4520(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4526(m *base.Module, l0 int32) int32 {
	Fn4520(m, l0)
	return 0
}
func Fn4527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4537(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4538(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4539(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn4600(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn4647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn4652(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+719036)
	return b
}
func Fn4654(m *base.Module, l0 int32) {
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
func Fn4674(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn4675(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4676(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4682(m *base.Module, l0 int32) int32 {
	Fn4676(m, l0)
	return 0
}
func Fn4683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4693(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4694(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4695(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4710(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+719864)
	return b
}
func Fn4712(m *base.Module, l0 int32) {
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
func Fn4715(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+719952)
	return b
}
func Fn4717(m *base.Module, l0 int32) {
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
func Fn4741(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn4752(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4769(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4771(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4774(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4748(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4790(m, a+2508, l0, l1, l2)
	return b
}
func Fn4795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4790(m, a+2510, l0, l1, l2)
	return b
}
func Fn4800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4790(m, a+2512, l0, l1, l2)
	return b
}
func Fn4803(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4804(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4810(m *base.Module, l0 int32) int32 {
	Fn4804(m, l0)
	return 0
}
func Fn4811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4821(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4822(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4823(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4833(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn4856(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+722088)
	return b
}
func Fn4858(m *base.Module, l0 int32) {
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
func Fn4891(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn4903(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4925(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4927(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4930(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4935(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4898(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4959(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4960(m, l0, a, 1)
	return b
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4966(m, a+2587, l0, l1, l2)
	return b
}
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4966(m, a+2589, l0, l1, l2)
	return b
}
func Fn4976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4966(m, a+2591, l0, l1, l2)
	return b
}
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn4966(m, a+2593, l0, l1, l2)
	return b
}
func Fn4984(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn4985(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4991(m *base.Module, l0 int32) int32 {
	Fn4985(m, l0)
	return 0
}
func Fn4992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5002(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5003(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5004(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5014(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn5051(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+725328)
	return b
}
func Fn5053(m *base.Module, l0 int32) {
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
func Fn5055(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+725424)
	return b
}
func Fn5057(m *base.Module, l0 int32) {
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
func Fn5080(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn5091(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn5107(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5109(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5112(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5117(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn5119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn5087(m, b, l1, l2)
	a = m.M
	return c
}
func Fn5128(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5129(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5135(m *base.Module, l0 int32) int32 {
	Fn5129(m, l0)
	return 0
}
func Fn5136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5146(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5147(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5148(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5178(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+727404)
	return b
}
func Fn5180(m *base.Module, l0 int32) {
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
func Fn5205(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn5216(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn5231(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5233(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5236(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5241(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn5212(m, b, l1, l2)
	a = m.M
	return c
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5251(m, a+2777, l0, l1, l2)
	return b
}
func Fn5256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5251(m, a+2779, l0, l1, l2)
	return b
}
func Fn5259(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5260(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5266(m *base.Module, l0 int32) int32 {
	Fn5260(m, l0)
	return 0
}
func Fn5267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5277(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5278(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5279(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5307(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+729312)
	return b
}
func Fn5309(m *base.Module, l0 int32) {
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
func Fn5333(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn5334(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5335(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5341(m *base.Module, l0 int32) int32 {
	Fn5335(m, l0)
	return 0
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5352(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5353(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5354(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5364(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn5396(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+730340)
	return b
}
func Fn5398(m *base.Module, l0 int32) {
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
func Fn5434(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn5445(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn5461(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5463(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5466(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5469(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5471(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn5441(m, b, l1, l2)
	a = m.M
	return c
}
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5482(m, a+2896, l0, l1, l2)
	return b
}
func Fn5487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5482(m, a+2898, l0, l1, l2)
	return b
}
func Fn5492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5482(m, a+2900, l0, l1, l2)
	return b
}
func Fn5497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5482(m, a+2902, l0, l1, l2)
	return b
}
func Fn5501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5482(m, a+2904, l0, l1, l2)
	return b
}
func Fn5507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5482(m, a+2906, l0, l1, l2)
	return b
}
func Fn5510(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5511(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5517(m *base.Module, l0 int32) int32 {
	Fn5511(m, l0)
	return 0
}
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5528(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5529(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5530(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5595(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn5601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn5700(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+735384)
	return b
}
func Fn5702(m *base.Module, l0 int32) {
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
func Fn5723(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn5724(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5725(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5731(m *base.Module, l0 int32) int32 {
	Fn5725(m, l0)
	return 0
}
func Fn5732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5742(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5743(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5744(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn5768(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+736344)
	return b
}
func Fn5770(m *base.Module, l0 int32) {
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
func Fn5803(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn5814(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn5829(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5831(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5834(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn5836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn5837(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn5839(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn5841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn5810(m, b, l1, l2)
	a = m.M
	return c
}
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5849(m, a+3129, l0, l1, l2)
	return b
}
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn5849(m, a+3131, l0, l1, l2)
	return b
}
func Fn5857(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5858(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5864(m *base.Module, l0 int32) int32 {
	Fn5858(m, l0)
	return 0
}
func Fn5865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5875(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5876(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5877(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5929(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn5935(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+738560)
	return b
}
func Fn5937(m *base.Module, l0 int32) {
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
func Fn5963(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn5964(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn5965(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn5971(m *base.Module, l0 int32) int32 {
	Fn5965(m, l0)
	return 0
}
func Fn5972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5982(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5983(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5984(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5994(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn6010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn6013(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+739440)
	return b
}
func Fn6015(m *base.Module, l0 int32) {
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
func Fn6045(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn6056(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6057(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6073(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6075(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6078(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6081(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn6083(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6052(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6093(m, a+3252, l0, l1, l2)
	return b
}
func Fn6098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6093(m, a+3254, l0, l1, l2)
	return b
}
func Fn6103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6093(m, a+3256, l0, l1, l2)
	return b
}
func Fn6108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6093(m, a+3258, l0, l1, l2)
	return b
}
func Fn6111(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6112(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6118(m *base.Module, l0 int32) int32 {
	Fn6112(m, l0)
	return 0
}
func Fn6119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6129(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6130(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6131(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6178(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+741928)
	return b
}
func Fn6180(m *base.Module, l0 int32) {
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
func Fn6204(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn6215(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6216(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6231(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6233(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6236(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6240(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn6242(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn6244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6211(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6252(m, a+3344, l0, l1, l2)
	return b
}
func Fn6257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6252(m, a+3346, l0, l1, l2)
	return b
}
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6252(m, a+3348, l0, l1, l2)
	return b
}
func Fn6265(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6266(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6272(m *base.Module, l0 int32) int32 {
	Fn6266(m, l0)
	return 0
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6283(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6284(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6285(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn6321(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+744224)
	return b
}
func Fn6323(m *base.Module, l0 int32) {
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
func Fn6347(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn6358(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6359(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6376(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6378(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6381(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6385(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn6387(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn6388(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6389(m, b)
	a = m.M
	return c
}
func Fn6390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6354(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6398(m, a+3427, l0, l1, l2)
	return b
}
func Fn6403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6398(m, a+3429, l0, l1, l2)
	return b
}
func Fn6409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6398(m, a+3431, l0, l1, l2)
	return b
}
func Fn6414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6398(m, a+3433, l0, l1, l2)
	return b
}
func Fn6417(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6418(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6424(m *base.Module, l0 int32) int32 {
	Fn6418(m, l0)
	return 0
}
func Fn6425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6435(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6436(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6437(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6479(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+747184)
	return b
}
func Fn6481(m *base.Module, l0 int32) {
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
func Fn6503(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn6514(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6531(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6533(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6536(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6540(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn6542(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn6544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6510(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6552(m, a+3518, l0, l1, l2)
	return b
}
func Fn6557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6552(m, a+3520, l0, l1, l2)
	return b
}
func Fn6562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6552(m, a+3522, l0, l1, l2)
	return b
}
func Fn6565(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6566(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6572(m *base.Module, l0 int32) int32 {
	Fn6566(m, l0)
	return 0
}
func Fn6573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6583(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6584(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6585(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6619(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+749408)
	return b
}
func Fn6621(m *base.Module, l0 int32) {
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
func Fn6658(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn6669(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6670(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6687(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6689(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6692(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6695(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn6697(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn6698(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6699(m, b)
	a = m.M
	return c
}
func Fn6700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6665(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6709(m, a+3601, l0, l1, l2)
	return b
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6709(m, a+3603, l0, l1, l2)
	return b
}
func Fn6719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6709(m, a+3605, l0, l1, l2)
	return b
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6709(m, a+3607, l0, l1, l2)
	return b
}
func Fn6729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6709(m, a+3609, l0, l1, l2)
	return b
}
func Fn6734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6709(m, a+3611, l0, l1, l2)
	return b
}
func Fn6738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6709(m, a+3613, l0, l1, l2)
	return b
}
func Fn6744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn6709(m, a+3615, l0, l1, l2)
	return b
}
func Fn6747(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6748(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6754(m *base.Module, l0 int32) int32 {
	Fn6748(m, l0)
	return 0
}
func Fn6755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6765(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6766(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6767(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn6827(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+753264)
	return b
}
func Fn6829(m *base.Module, l0 int32) {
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
func Fn6848(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn6859(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6860(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6876(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6878(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6881(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn6884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6885(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn6887(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn6889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6855(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6898(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn6899(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6905(m *base.Module, l0 int32) int32 {
	Fn6899(m, l0)
	return 0
}
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6916(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6917(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6918(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6942(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+754932)
	return b
}
func Fn6944(m *base.Module, l0 int32) {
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
func Fn6963(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn6974(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6975(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6992(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6994(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6997(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7001(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn7003(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6970(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7014(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7015(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7021(m *base.Module, l0 int32) int32 {
	Fn7015(m, l0)
	return 0
}
func Fn7022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7032(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7033(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7034(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7061(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+756612)
	return b
}
func Fn7063(m *base.Module, l0 int32) {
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
func Fn7112(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn7124(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7125(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7146(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7148(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7151(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7154(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn7156(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7119(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7173(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn7174(m, l0, a, 1)
	return b
}
func Fn7177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7180(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn7181(m, l0, a, 1)
	return b
}
func Fn7186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3850, l0, l1, l2)
	return b
}
func Fn7187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3852, l0, l1, l2)
	return b
}
func Fn7196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3854, l0, l1, l2)
	return b
}
func Fn7202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3856, l0, l1, l2)
	return b
}
func Fn7207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3858, l0, l1, l2)
	return b
}
func Fn7212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3860, l0, l1, l2)
	return b
}
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3862, l0, l1, l2)
	return b
}
func Fn7221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3864, l0, l1, l2)
	return b
}
func Fn7227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3866, l0, l1, l2)
	return b
}
func Fn7232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3868, l0, l1, l2)
	return b
}
func Fn7237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7188(m, a+3870, l0, l1, l2)
	return b
}
func Fn7240(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7241(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7247(m *base.Module, l0 int32) int32 {
	Fn7241(m, l0)
	return 0
}
func Fn7248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7258(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7259(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7260(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7279(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn7296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn7334(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+761756)
	return b
}
func Fn7336(m *base.Module, l0 int32) {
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
func Fn7385(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn7397(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7398(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7420(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7422(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7425(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7428(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn7430(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7431(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7432(m, b)
	a = m.M
	return c
}
func Fn7433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7392(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7448(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn7449(m, l0, a, 1)
	return b
}
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7455(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn7456(m, l0, a, 1)
	return b
}
func Fn7457(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn7456(m, l0, l1, 0)
	return a
}
func Fn7459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4027, l0, l1, l2)
	return b
}
func Fn7468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4029, l0, l1, l2)
	return b
}
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4031, l0, l1, l2)
	return b
}
func Fn7478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4033, l0, l1, l2)
	return b
}
func Fn7483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4035, l0, l1, l2)
	return b
}
func Fn7488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4037, l0, l1, l2)
	return b
}
func Fn7493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4039, l0, l1, l2)
	return b
}
func Fn7498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4041, l0, l1, l2)
	return b
}
func Fn7502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4043, l0, l1, l2)
	return b
}
func Fn7508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4045, l0, l1, l2)
	return b
}
func Fn7513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4047, l0, l1, l2)
	return b
}
func Fn7518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4049, l0, l1, l2)
	return b
}
func Fn7523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4051, l0, l1, l2)
	return b
}
func Fn7527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4053, l0, l1, l2)
	return b
}
func Fn7534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4055, l0, l1, l2)
	return b
}
func Fn7539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4057, l0, l1, l2)
	return b
}
func Fn7545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4059, l0, l1, l2)
	return b
}
func Fn7550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7463(m, a+4061, l0, l1, l2)
	return b
}
func Fn7553(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7554(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7560(m *base.Module, l0 int32) int32 {
	Fn7554(m, l0)
	return 0
}
func Fn7561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7571(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7572(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7573(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7622(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn7705(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+769156)
	return b
}
func Fn7707(m *base.Module, l0 int32) {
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
func Fn7757(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn7768(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7769(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7786(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7788(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7791(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7794(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn7796(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn7798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7764(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4248, l0, l1, l2)
	return b
}
func Fn7812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4250, l0, l1, l2)
	return b
}
func Fn7817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4252, l0, l1, l2)
	return b
}
func Fn7821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4254, l0, l1, l2)
	return b
}
func Fn7828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4256, l0, l1, l2)
	return b
}
func Fn7833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4258, l0, l1, l2)
	return b
}
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4260, l0, l1, l2)
	return b
}
func Fn7843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4262, l0, l1, l2)
	return b
}
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4264, l0, l1, l2)
	return b
}
func Fn7853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4266, l0, l1, l2)
	return b
}
func Fn7858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4268, l0, l1, l2)
	return b
}
func Fn7863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4270, l0, l1, l2)
	return b
}
func Fn7867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4272, l0, l1, l2)
	return b
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4274, l0, l1, l2)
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
	b = Fn7807(m, a+4276, l0, l1, l2)
	return b
}
func Fn7883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn7884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4278, l0, l1, l2)
	return b
}
func Fn7889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4280, l0, l1, l2)
	return b
}
func Fn7894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4282, l0, l1, l2)
	return b
}
func Fn7899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4284, l0, l1, l2)
	return b
}
func Fn7904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4286, l0, l1, l2)
	return b
}
func Fn7909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn7807(m, a+4288, l0, l1, l2)
	return b
}
func Fn7912(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn7913(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn7919(m *base.Module, l0 int32) int32 {
	Fn7913(m, l0)
	return 0
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7930(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7931(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7932(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn8012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn8042(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn8073(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+776516)
	return b
}
func Fn8075(m *base.Module, l0 int32) {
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
func Fn8107(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn8108(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn8109(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn8118(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn8119(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn8135(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8137(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8140(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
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
func Fn8143(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn8145(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn8147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn8114(m, b, l1, l2)
	a = m.M
	return c
}
func Fn8153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8155(m, a+4492, l0, l1, l2)
	return b
}
func Fn8160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8155(m, a+4494, l0, l1, l2)
	return b
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8155(m, a+4496, l0, l1, l2)
	return b
}
func Fn8168(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8169(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8175(m *base.Module, l0 int32) int32 {
	Fn8169(m, l0)
	return 0
}
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8186(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8187(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8188(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8198(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn8213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn8228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, e, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	i = m.Env.Memcmp(m, l0+e, l1+e, b)
	a = m.M
	if i == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn8241(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+778880)
	return b
}
func Fn8243(m *base.Module, l0 int32) {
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
func Fn8260(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn8261(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8262(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8268(m *base.Module, l0 int32) int32 {
	Fn8262(m, l0)
	return 0
}
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8280(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8281(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8282(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8300(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+779720)
	return b
}
func Fn8302(m *base.Module, l0 int32) {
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
func Fn8314(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn8317(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+779808)
	return b
}
func Fn8319(m *base.Module, l0 int32) {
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
func Fn8363(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn8375(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn8376(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn8397(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8399(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8402(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8405(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn8407(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn8409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn8370(m, b, l1, l2)
	a = m.M
	return c
}
func Fn8420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn8424(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn8425(m, l0, a, 1)
	return b
}
func Fn8426(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8425(m, l0, l1, 0)
	return a
}
func Fn8428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8431(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn8432(m, l0, a, 1)
	return b
}
func Fn8433(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8432(m, l0, l1, 0)
	return a
}
func Fn8436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4613, l0, l1, l2)
	return b
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4615, l0, l1, l2)
	return b
}
func Fn8448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4617, l0, l1, l2)
	return b
}
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4619, l0, l1, l2)
	return b
}
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4621, l0, l1, l2)
	return b
}
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4623, l0, l1, l2)
	return b
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4625, l0, l1, l2)
	return b
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4627, l0, l1, l2)
	return b
}
func Fn8478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4629, l0, l1, l2)
	return b
}
func Fn8483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4631, l0, l1, l2)
	return b
}
func Fn8488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4633, l0, l1, l2)
	return b
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4635, l0, l1, l2)
	return b
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4637, l0, l1, l2)
	return b
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4639, l0, l1, l2)
	return b
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8438(m, a+4641, l0, l1, l2)
	return b
}
func Fn8511(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8512(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8518(m *base.Module, l0 int32) int32 {
	Fn8512(m, l0)
	return 0
}
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8529(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8530(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8531(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8547(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn8558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn8560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, e, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	i = m.Env.Memcmp(m, l0+e, l1+e, b)
	a = m.M
	if i == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn8605(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+785572)
	return b
}
func Fn8607(m *base.Module, l0 int32) {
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
func Fn8638(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn8640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8644(m, a+4803, l0, l1, l2)
	return b
}
func Fn8643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8646(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8644(m, a+4805, l0, l1, l2)
	return b
}
func Fn8656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8644(m, a+4807, l0, l1, l2)
	return b
}
func Fn8659(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8660(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8666(m *base.Module, l0 int32) int32 {
	Fn8660(m, l0)
	return 0
}
func Fn8667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8677(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8678(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8679(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8710(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn8736(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+787620)
	return b
}
func Fn8738(m *base.Module, l0 int32) {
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
func Fn8743(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+787712)
	return b
}
func Fn8745(m *base.Module, l0 int32) {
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
func Fn8781(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8787(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8788(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn8789(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn8795(m *base.Module, l0 int32) int32 {
	Fn8789(m, l0)
	return 0
}
func Fn8796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8806(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8807(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8808(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, d int32
	e = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		f = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
		d = g
	}
	return d
}
func Fn8838(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn8853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn8890(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+789388)
	return b
}
func Fn8892(m *base.Module, l0 int32) {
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
func Fn8938(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn8939(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn8940(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn8950(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn8962(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8964(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8967(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn8969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8973(m, a+4948, l0, l1, l2)
	return b
}
func Fn8972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8975(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8973(m, a+4950, l0, l1, l2)
	return b
}
func Fn8980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8975(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn8985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8973(m, a+4952, l0, l1, l2)
	return b
}
func Fn8990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8973(m, a+4954, l0, l1, l2)
	return b
}
func Fn8996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8973(m, a+4956, l0, l1, l2)
	return b
}
func Fn9002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8973(m, a+4958, l0, l1, l2)
	return b
}
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn8973(m, a+4960, l0, l1, l2)
	return b
}
func Fn9011(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9012(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9018(m *base.Module, l0 int32) int32 {
	Fn9012(m, l0)
	return 0
}
func Fn9019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9029(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9030(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9031(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9062(m *base.Module) {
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
	e = m.G27
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn9092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn9151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, e, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	i = m.Env.Memcmp(m, l0+e, l1+e, b)
	a = m.M
	if i == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn9165(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+794064)
	return b
}
func Fn9167(m *base.Module, l0 int32) {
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
func Fn9191(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn9192(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn9193(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn9203(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn9216(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9218(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9221(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9227(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9228(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9234(m *base.Module, l0 int32) int32 {
	Fn9228(m, l0)
	return 0
}
func Fn9235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9245(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9246(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9247(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9270(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn9304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l1 != 0 {
		d = m.Env.PyObject_DelItem(m, l0, l1)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
		return d
	}
	return -1
}
func Fn9322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn9325(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+795872)
	return b
}
func Fn9327(m *base.Module, l0 int32) {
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
func Fn9368(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn9372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9374(m, a+5185, l0, l1, l2)
	return b
}
func Fn9373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn9375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn9376(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn9378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn9380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9374(m, a+5187, l0, l1, l2)
	return b
}
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9374(m, a+5189, l0, l1, l2)
	return b
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9374(m, a+5191, l0, l1, l2)
	return b
}
func Fn9398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9374(m, a+5193, l0, l1, l2)
	return b
}
func Fn9401(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9402(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9408(m *base.Module, l0 int32) int32 {
	Fn9402(m, l0)
	return 0
}
func Fn9409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn9420(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9421(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn9454(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn9462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, e, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	i = m.Env.Memcmp(m, l0+e, l1+e, b)
	a = m.M
	if i == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn9546(m *base.Module) {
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
	e = m.G27
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn9610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn9611(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+800088)
	return b
}
func Fn9613(m *base.Module, l0 int32) {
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
func Fn9635(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn9636(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9637(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9643(m *base.Module, l0 int32) int32 {
	Fn9637(m, l0)
	return 0
}
func Fn9644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9654(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9655(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9656(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9686(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+800936)
	return b
}
func Fn9688(m *base.Module, l0 int32) {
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
func Fn9722(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn9723(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn9724(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn9734(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn9735(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn9749(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9751(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9754(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn9757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9759(m, a+5405, l0, l1, l2)
	return b
}
func Fn9764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9759(m, a+5407, l0, l1, l2)
	return b
}
func Fn9769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9759(m, a+5409, l0, l1, l2)
	return b
}
func Fn9774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn9759(m, a+5411, l0, l1, l2)
	return b
}
func Fn9777(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9778(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9784(m *base.Module, l0 int32) int32 {
	Fn9778(m, l0)
	return 0
}
func Fn9785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9795(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9796(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9797(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9836(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn9843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, e, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	i = m.Env.Memcmp(m, l0+e, l1+e, b)
	a = m.M
	if i == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn9854(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+803224)
	return b
}
func Fn9856(m *base.Module, l0 int32) {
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
func Fn9886(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn9887(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn9888(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn9894(m *base.Module, l0 int32) int32 {
	Fn9888(m, l0)
	return 0
}
func Fn9895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn9905(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9906(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9907(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9933(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+804120)
	return b
}
func Fn9935(m *base.Module, l0 int32) {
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
func Fn9982(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn9983(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn9984(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn9994(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn10007(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10009(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10012(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5534, l0, l1, l2)
	return b
}
func Fn10017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn10020(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn10022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5536, l0, l1, l2)
	return b
}
func Fn10025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn10020(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn10030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5538, l0, l1, l2)
	return b
}
func Fn10035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5540, l0, l1, l2)
	return b
}
func Fn10041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5542, l0, l1, l2)
	return b
}
func Fn10046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5544, l0, l1, l2)
	return b
}
func Fn10052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5546, l0, l1, l2)
	return b
}
func Fn10057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5548, l0, l1, l2)
	return b
}
func Fn10062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5550, l0, l1, l2)
	return b
}
func Fn10068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10018(m, a+5552, l0, l1, l2)
	return b
}
func Fn10071(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10072(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10078(m *base.Module, l0 int32) int32 {
	Fn10072(m, l0)
	return 0
}
func Fn10079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10089(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10090(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10091(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn10150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, e, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	i = m.Env.Memcmp(m, l0+e, l1+e, b)
	a = m.M
	if i == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn10189(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b <= d>>1 {
		g = Fn10196(m, l0)
		a = m.M
		return g
	}
	c = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	return f
}
func Fn10195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l1 != 0 {
		d = m.Env.PyObject_DelItem(m, l0, l1)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
		return d
	}
	return -1
}
func Fn10199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn10207(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn10251(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+809248)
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
func Fn10292(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn10293(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn10294(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn10304(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn10317(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10319(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10322(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10328(m, a+5721, l0, l1, l2)
	return b
}
func Fn10327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn10330(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn10333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10328(m, a+5723, l0, l1, l2)
	return b
}
func Fn10338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10328(m, a+5725, l0, l1, l2)
	return b
}
func Fn10343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10328(m, a+5727, l0, l1, l2)
	return b
}
func Fn10346(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10347(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10353(m *base.Module, l0 int32) int32 {
	Fn10347(m, l0)
	return 0
}
func Fn10354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10364(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10365(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10366(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10382(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn10449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn10517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn10518(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+812512)
	return b
}
func Fn10520(m *base.Module, l0 int32) {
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
func Fn10550(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn10551(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10552(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10558(m *base.Module, l0 int32) int32 {
	Fn10552(m, l0)
	return 0
}
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10569(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10570(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10571(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10589(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn10592(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+813352)
	return b
}
func Fn10594(m *base.Module, l0 int32) {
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
func Fn10633(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn10634(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn10635(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn10645(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn10659(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10661(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10664(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5885, l0, l1, l2)
	return b
}
func Fn10669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn10672(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn10674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5887, l0, l1, l2)
	return b
}
func Fn10677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn10672(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn10682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5889, l0, l1, l2)
	return b
}
func Fn10687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5891, l0, l1, l2)
	return b
}
func Fn10692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5893, l0, l1, l2)
	return b
}
func Fn10696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5895, l0, l1, l2)
	return b
}
func Fn10702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5897, l0, l1, l2)
	return b
}
func Fn10707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5899, l0, l1, l2)
	return b
}
func Fn10712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5901, l0, l1, l2)
	return b
}
func Fn10717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10670(m, a+5903, l0, l1, l2)
	return b
}
func Fn10720(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn10721(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn10727(m *base.Module, l0 int32) int32 {
	Fn10721(m, l0)
	return 0
}
func Fn10728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn10738(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10739(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10740(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10779(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn10845(m *base.Module) {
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
	e = m.G27
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	m.Env.PyErr_SetNone(m, f)
	a = m.M
b:
	return
}
func Fn10860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn10861(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+817936)
	return b
}
func Fn10863(m *base.Module, l0 int32) {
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
func Fn10912(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn10913(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn10914(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn10924(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn10938(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10940(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10943(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn10945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6061, l0, l1, l2)
	return b
}
func Fn10948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn10951(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn10954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6063, l0, l1, l2)
	return b
}
func Fn10958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6065, l0, l1, l2)
	return b
}
func Fn10965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6067, l0, l1, l2)
	return b
}
func Fn10971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6069, l0, l1, l2)
	return b
}
func Fn10975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6071, l0, l1, l2)
	return b
}
func Fn10982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6073, l0, l1, l2)
	return b
}
func Fn10987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6075, l0, l1, l2)
	return b
}
func Fn10991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn10993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6077, l0, l1, l2)
	return b
}
func Fn10998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6079, l0, l1, l2)
	return b
}
func Fn11002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn11004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn10949(m, a+6081, l0, l1, l2)
	return b
}
func Fn11007(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11008(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11014(m *base.Module, l0 int32) int32 {
	Fn11008(m, l0)
	return 0
}
func Fn11015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11025(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11026(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11027(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, e, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	i = m.Env.Memcmp(m, l0+e, l1+e, b)
	a = m.M
	if i == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn11074(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn11120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn11259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn11267(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+824160)
	return b
}
func Fn11269(m *base.Module, l0 int32) {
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
func Fn11299(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn11300(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn11301(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn11311(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn11324(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11326(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11329(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11334(m, a+6278, l0, l1, l2)
	return b
}
func Fn11339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11334(m, a+6280, l0, l1, l2)
	return b
}
func Fn11342(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11343(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11349(m *base.Module, l0 int32) int32 {
	Fn11343(m, l0)
	return 0
}
func Fn11350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11360(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11361(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11362(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn11440(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+826712)
	return b
}
func Fn11442(m *base.Module, l0 int32) {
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
func Fn11458(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn11465(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11466(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11472(m *base.Module, l0 int32) int32 {
	Fn11466(m, l0)
	return 0
}
func Fn11473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11484(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11485(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11486(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11506(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+827780)
	return b
}
func Fn11508(m *base.Module, l0 int32) {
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
func Fn11532(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn11533(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn11534(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn11544(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn11558(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11560(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11563(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn11567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11569(m, a+6423, l0, l1, l2)
	return b
}
func Fn11568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn11570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn11571(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn11574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11569(m, a+6425, l0, l1, l2)
	return b
}
func Fn11577(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11578(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11584(m *base.Module, l0 int32) int32 {
	Fn11578(m, l0)
	return 0
}
func Fn11585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11595(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11596(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11597(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11627(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+829600)
	return b
}
func Fn11629(m *base.Module, l0 int32) {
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
func Fn11652(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn11653(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11654(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11660(m *base.Module, l0 int32) int32 {
	Fn11654(m, l0)
	return 0
}
func Fn11661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11672(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11673(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11674(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn11693(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+830440)
	return b
}
func Fn11695(m *base.Module, l0 int32) {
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
func Fn11722(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn11723(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn11724(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn11734(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn11748(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11750(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11753(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11759(m, a+6526, l0, l1, l2)
	return b
}
func Fn11764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11759(m, a+6528, l0, l1, l2)
	return b
}
func Fn11769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11759(m, a+6530, l0, l1, l2)
	return b
}
func Fn11772(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11773(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11779(m *base.Module, l0 int32) int32 {
	Fn11773(m, l0)
	return 0
}
func Fn11780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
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
func Fn11790(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11791(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11792(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11836(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+832396)
	return b
}
func Fn11838(m *base.Module, l0 int32) {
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
func Fn11867(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+92516)
	return b
}
func Fn11868(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn11869(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn11879(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn11892(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11894(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11897(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn11899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn11901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11903(m, a+6597, l0, l1, l2)
	return b
}
func Fn11902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn11904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn11905(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn11908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11903(m, a+6599, l0, l1, l2)
	return b
}
func Fn11913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn11903(m, a+6601, l0, l1, l2)
	return b
}
func Fn11916(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
	} else {
		m.Env.PyObject_ClearWeakRefs(m, l0)
		a = m.M
	}
	Fn11917(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn11923(m *base.Module, l0 int32) int32 {
	Fn11917(m, l0)
	return 0
}
func Fn11924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn11934(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11935(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11936(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	if l0 != 0 {
		d = m.Env.PyObject_Format(m, l0, l1)
		a = m.M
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
		return d
	}
	return 0
}
func Fn11966(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, a, c int32
	b = m.Env.PySet_Contains(m, l1, l0)
	if -1 < b {
		a = b
	} else {
		d = Fn11974(m, l1, l0)
		a = d
	}
	if a < 0 {
		c = a
	} else {
		c = base.B2i32(a == 1)
	}
	return c
}
func Fn11969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, e, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	i = m.Env.Memcmp(m, l0+e, l1+e, b)
	a = m.M
	if i == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
