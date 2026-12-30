//go:build !arm64 && !amd64

package p179

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p178"
	"unsafe"
)

func Fn232(m *base.Module, l0 int32) {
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
func Fn273(m *base.Module, l0 int32) {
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
	Fn274(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn307(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn315(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn331(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn332(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn333(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn368(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn389(m *base.Module, l0 int32) int32 {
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
func Fn419(m *base.Module, l0 int32) {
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
func Fn460(m *base.Module, l0 int32) {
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
	Fn461(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn481(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn483(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn507(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn523(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn524(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn525(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn552(m *base.Module, l0 int32) int32 {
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
func Fn556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn591(m *base.Module, l0 int32) {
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
func Fn617(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn633(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn634(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn635(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn715(m *base.Module, l0 int32) {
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
func Fn742(m *base.Module, l0 int32) {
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
func Fn773(m *base.Module, l0 int32) {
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
	Fn774(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn798(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn800(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn819(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn835(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn836(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn837(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn868(m *base.Module, l0 int32) int32 {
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
func Fn869(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn892(m *base.Module, l0 int32) {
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
func Fn917(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn933(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn934(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn935(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn967(m *base.Module, l0 int32) {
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
func Fn1002(m *base.Module, l0 int32) {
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
	Fn1003(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn1025(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1027(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn1038(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn1061(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1077(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1078(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1079(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn1136(m *base.Module, l0 int32) {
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
func Fn1159(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1175(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1176(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1177(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1206(m *base.Module, l0 int32) {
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
func Fn1236(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1252(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1253(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1254(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1264(m *base.Module, l0 int32) int32 {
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
func Fn1286(m *base.Module, l0 int32) {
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
func Fn1312(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1328(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1329(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1330(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1351(m *base.Module, l0 int32) {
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
func Fn1357(m *base.Module, l0 int32) {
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
func Fn1364(m *base.Module, l0 int32) {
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
func Fn1399(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1415(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1416(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1417(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1458(m *base.Module, l0 int32) {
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
func Fn1467(m *base.Module, l0 int32) {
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
func Fn1503(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1519(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1520(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1521(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1588(m *base.Module, l0 int32) {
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
func Fn1622(m *base.Module, l0 int32) {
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
	Fn1623(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn1633(m *base.Module, l0 int32) {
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
func Fn1646(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1648(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn1666(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1682(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1683(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1684(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1709(m *base.Module, l0 int32) int32 {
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
func Fn1710(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn1749(m *base.Module, l0 int32) {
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
func Fn1772(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1788(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1789(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1790(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1818(m *base.Module, l0 int32) {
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
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn1849(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn1852(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1868(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1869(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1870(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1895(m *base.Module, l0 int32) {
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
func Fn1927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn1928(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn1931(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1947(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1948(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1949(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1973(m *base.Module, l0 int32) {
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
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn2008(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn2011(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2027(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2028(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2029(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2039(m *base.Module, l0 int32) int32 {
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
func Fn2040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn2058(m *base.Module, l0 int32) {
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
func Fn2099(m *base.Module, l0 int32) {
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
	Fn2100(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn2110(m *base.Module, l0 int32) {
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
func Fn2123(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2125(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2128(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn2136(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn2160(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2176(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2177(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2178(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2200(m *base.Module, l0 int32) int32 {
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
func Fn2201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn2231(m *base.Module, l0 int32) {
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
func Fn2253(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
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
func Fn2269(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2270(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2271(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2290(m *base.Module, l0 int32) {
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
func Fn2320(m *base.Module, l0 int32) {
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
	Fn2321(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn2331(m *base.Module, l0 int32) {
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
func Fn2343(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2345(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn2356(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn2364(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2380(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2381(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2382(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn2420(m *base.Module, l0 int32) {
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
func Fn2455(m *base.Module, l0 int32) {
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
	Fn2456(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn2466(m *base.Module, l0 int32) {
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
func Fn2478(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2480(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn2490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn2491(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn2499(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2515(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2516(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2517(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2549(m *base.Module, l0 int32) int32 {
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
func Fn2553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn2603(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2620(m *base.Module, l0 int32) {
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
func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn2650(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn2653(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2669(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2670(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2671(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2693(m *base.Module, l0 int32) {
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
func Fn2725(m *base.Module, l0 int32) {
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
	Fn2726(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn2736(m *base.Module, l0 int32) {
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
func Fn2748(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2750(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn2774(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2790(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2791(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2792(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2831(m *base.Module, l0 int32) {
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
func Fn2863(m *base.Module, l0 int32) {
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
	Fn2864(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn2873(m *base.Module, l0 int32) {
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
func Fn2890(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2892(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2896(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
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
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn2927(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2943(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2944(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2945(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2955(m *base.Module, l0 int32) int32 {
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
func Fn2956(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn2977(m *base.Module, l0 int32) {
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
func Fn2994(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3010(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3011(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3012(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3025(m *base.Module, l0 int32) {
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
func Fn3045(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3062(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3063(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3064(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3085(m *base.Module, l0 int32) {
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
func Fn3107(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3123(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3124(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3125(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3147(m *base.Module, l0 int32) {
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
func Fn3158(m *base.Module, l0 int32) int32 {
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
func Fn3159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn3163(m *base.Module, l0 int32) {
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
func Fn3201(m *base.Module, l0 int32) {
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
	Fn3202(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn3212(m *base.Module, l0 int32) {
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
func Fn3224(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3226(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn3250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn3256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn3273(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3289(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3290(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3291(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3366(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn3375(m *base.Module, l0 int32) int32 {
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
func Fn3376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn3392(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3426(m *base.Module, l0 int32) {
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
func Fn3471(m *base.Module, l0 int32) {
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
	Fn3472(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn3482(m *base.Module, l0 int32) {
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
func Fn3495(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3497(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3542(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3558(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3559(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3560(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3587(m *base.Module, l0 int32) int32 {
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
func Fn3591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn3595(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3664(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn3688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn3689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn3764(m *base.Module, l0 int32) {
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
func Fn3792(m *base.Module, l0 int32) {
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
	Fn3793(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn3803(m *base.Module, l0 int32) {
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
func Fn3816(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3818(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn3829(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3845(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3846(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3847(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn3881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn3893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn3898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn3904(m *base.Module, l0 int32) {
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
func Fn3932(m *base.Module, l0 int32) {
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
	Fn3933(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn3943(m *base.Module, l0 int32) {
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
func Fn3956(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3958(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3976(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3992(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3993(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3994(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn4015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn4040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn4046(m *base.Module, l0 int32) int32 {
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
func Fn4049(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4091(m *base.Module, l0 int32) {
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
func Fn4129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn4132(m *base.Module, l0 int32) {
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
	Fn4133(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn4143(m *base.Module, l0 int32) {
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
func Fn4156(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4158(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn4169(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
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
func Fn4241(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4253(m *base.Module, l0 int32) int32 {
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
func Fn4260(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn4394(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4419(m *base.Module, l0 int32) {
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
func Fn4442(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4458(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4459(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4460(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4485(m *base.Module, l0 int32) {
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
func Fn4512(m *base.Module, l0 int32) {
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
	Fn4513(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn4523(m *base.Module, l0 int32) {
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
func Fn4536(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4538(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn4556(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4572(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4573(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4574(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4599(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4601(m *base.Module, l0 int32) int32 {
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
func Fn4605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn4623(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b <= d>>1 {
		g = Fn4621(m, l0)
		a = m.M
		return g
	}
	c = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	return f
}
func Fn4633(m *base.Module, l0 int32) {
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
func Fn4668(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4684(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4685(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4686(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4696(m *base.Module, l0 int32) int32 {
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
func Fn4697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn4722(m *base.Module, l0 int32) {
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
func Fn4746(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4762(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4763(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4764(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4781(m *base.Module, l0 int32) {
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
func Fn4803(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4820(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4821(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4822(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4855(m *base.Module, l0 int32) {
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
func Fn4884(m *base.Module, l0 int32) {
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
	Fn4885(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn4895(m *base.Module, l0 int32) {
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
func Fn4908(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4910(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4921(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn4937(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4938(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4939(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4967(m *base.Module, l0 int32) int32 {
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
func Fn4968(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn4980(m *base.Module, l0 int32) {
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
func Fn5014(m *base.Module, l0 int32) {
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
	Fn5015(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn5025(m *base.Module, l0 int32) {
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
func Fn5038(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5040(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5070(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5086(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5087(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5088(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5098(m *base.Module, l0 int32) int32 {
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
func Fn5102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn5141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, d int32
	e = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		f = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
		d = g
	}
	return d
}
func Fn5143(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5164(m *base.Module, l0 int32) {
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
func Fn5192(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5208(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5209(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5210(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5222(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn5250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn5251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn5254(m *base.Module, l0 int32) int32 {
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
func Fn5281(m *base.Module, l0 int32) {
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
func Fn5309(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5325(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5326(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5327(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5354(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn5361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn5368(m *base.Module, l0 int32) {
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
func Fn5401(m *base.Module, l0 int32) {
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
	Fn5402(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn5412(m *base.Module, l0 int32) {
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
func Fn5426(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5428(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn5439(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn5469(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5485(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5486(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5487(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5507(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5519(m *base.Module, l0 int32) int32 {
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
func Fn5523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn5544(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, a, c int32
	b = m.Env.PySet_Contains(m, l1, l0)
	if -1 < b {
		a = b
	} else {
		d = Fn5548(m, l1, l0)
		a = d
	}
	if a < 0 {
		c = a
	} else {
		c = base.B2i32(a == 1)
	}
	return c
}
func Fn5563(m *base.Module, l0 int32) {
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
func Fn5587(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5603(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5604(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5605(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5624(m *base.Module, l0 int32) int32 {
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
func Fn5625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn5630(m *base.Module, l0 int32) {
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
func Fn5692(m *base.Module, l0 int32) {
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
	Fn5693(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn5703(m *base.Module, l0 int32) {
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
func Fn5717(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5719(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn5730(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn5744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn5848(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn5864(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5865(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5866(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5876(m *base.Module, l0 int32) int32 {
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
func Fn5880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn6003(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6080(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, a, d int32
	c = m.Env.PyDict_GetItemWithError(m, l0, l1)
	b = m.M
	if c != 0 {
		a = c
		goto a
	}
	e = m.G5
	f = m.Env.PyErr_Occurred(m)
	b = m.M
	if f == 0 {
		a = e
		goto a
	}
	return 0
a:
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
b:
	return a
}
func Fn6081(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn6085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn6086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn6143(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b <= d>>1 {
		g = m.G1
		h = Fn6136(m, g+995692, l0)
		a = m.M
		return h
	}
	c = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	return f
}
func Fn6151(m *base.Module, l0 int32) {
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
func Fn6172(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6188(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6189(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6190(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6204(m *base.Module, l0 int32) {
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
func Fn6239(m *base.Module, l0 int32) {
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
	Fn6240(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn6250(m *base.Module, l0 int32) {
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
func Fn6251(m *base.Module, l0 int32) {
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
func Fn6262(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6264(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6283(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn6289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6299(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6300(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6301(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6313(m *base.Module, l0 int32) int32 {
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
func Fn6317(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn6337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if d&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if b != 0 {
		f = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	g = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	return g
}
func Fn6338(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6340(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, a, c int32
	b = m.Env.PySet_Contains(m, l1, l0)
	if -1 < b {
		a = b
	} else {
		d = Fn6345(m, l1, l0)
		a = d
	}
	if a < 0 {
		c = a
	} else {
		c = base.B2i32(a == 1)
	}
	return c
}
func Fn6354(m *base.Module, l0 int32) {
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
func Fn6398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn6416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn6422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn6429(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn6435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn6446(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6447(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6457(m *base.Module, l0 int32) int32 {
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
func Fn6458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn6500(m *base.Module, l0 int32) {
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
func Fn6534(m *base.Module, l0 int32) {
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
	Fn6535(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn6545(m *base.Module, l0 int32) {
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
func Fn6559(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6561(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn6596(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn6602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6612(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6613(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6614(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6662(m *base.Module, l0 int32) int32 {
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
func Fn6663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn6681(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6683(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn6738(m *base.Module, l0 int32) {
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
	Fn6739(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn6749(m *base.Module, l0 int32) {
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
func Fn6762(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6764(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn6775(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn6781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6791(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6792(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6793(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6803(m *base.Module, l0 int32) int32 {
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
func Fn6807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn6833(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b <= d>>1 {
		g = Fn6831(m, l0)
		a = m.M
		return g
	}
	c = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	return f
}
func Fn6840(m *base.Module, l0 int32) {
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
func Fn6874(m *base.Module, l0 int32) {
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
	Fn6875(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn6885(m *base.Module, l0 int32) {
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
func Fn6886(m *base.Module, l0 int32) {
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
func Fn6898(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6900(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6934(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn6950(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6951(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6952(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6962(m *base.Module, l0 int32) int32 {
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
func Fn6963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn6983(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6997(m *base.Module, l0 int32) {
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
func Fn7022(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7038(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7039(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7040(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7062(m *base.Module, l0 int32) {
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
func Fn7092(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7108(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7109(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7110(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7120(m *base.Module, l0 int32) int32 {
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
func Fn7121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn7143(m *base.Module, l0 int32) {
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
func Fn7167(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7183(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7184(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7185(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7217(m *base.Module, l0 int32) int32 {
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
func Fn7218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn7223(m *base.Module, l0 int32) {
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
func Fn7251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn7252(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn7255(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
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
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7271(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7272(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7273(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7307(m *base.Module, l0 int32) {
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
func Fn7343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn7344(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn7347(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn7361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7363(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7364(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7365(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7375(m *base.Module, l0 int32) int32 {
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
func Fn7376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn7386(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn7432(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7445(m *base.Module, l0 int32) {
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
func Fn7472(m *base.Module, l0 int32) {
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
	Fn7473(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn7483(m *base.Module, l0 int32) {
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
func Fn7493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn7497(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7499(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7524(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn7538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7540(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7541(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7542(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7566(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn7612(m *base.Module, l0 int32) int32 {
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
func Fn7630(m *base.Module, l0 int32) int32 {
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
func Fn7635(m *base.Module, l0 int32) {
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
func Fn7654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn7661(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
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
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn7676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7678(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7679(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7680(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7697(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7706(m *base.Module, l0 int32) int32 {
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
func Fn7707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn7711(m *base.Module, l0 int32) {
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
func Fn7735(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn7749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7751(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7752(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7753(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7780(m *base.Module, l0 int32) int32 {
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
func Fn7781(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn7791(m *base.Module, l0 int32) {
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
func Fn7817(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn7831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn7833(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7834(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7835(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7861(m *base.Module, l0 int32) {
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
func Fn7910(m *base.Module, l0 int32) {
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
	Fn7911(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn7921(m *base.Module, l0 int32) {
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
func Fn7931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn7935(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7937(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn7953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn7989(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn8003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8005(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8006(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8007(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8017(m *base.Module, l0 int32) int32 {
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
func Fn8021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn8090(m *base.Module, l0 int32) {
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
func Fn8128(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn8134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn8142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8144(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8145(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8146(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8156(m *base.Module, l0 int32) int32 {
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
func Fn8157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn8166(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8174(m *base.Module, l0 int32) {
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
func Fn8207(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn8221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8223(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8224(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8225(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8235(m *base.Module, l0 int32) int32 {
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
func Fn8236(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn8251(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8254(m *base.Module, l0 int32) {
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
func Fn8308(m *base.Module, l0 int32) {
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
	Fn8309(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn8319(m *base.Module, l0 int32) {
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
func Fn8320(m *base.Module, l0 int32) {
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
func Fn8330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8333(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8335(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8346(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8346(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8346(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8346(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8346(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn8394(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn8408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8410(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8411(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8412(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if d&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if b != 0 {
		f = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	g = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	return g
}
func Fn8453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn8458(m *base.Module, l0 int32) int32 {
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
func Fn8476(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn8492(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8511(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8518(m *base.Module, l0 int32) {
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
func Fn8557(m *base.Module, l0 int32) {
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
	Fn8558(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn8568(m *base.Module, l0 int32) {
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
func Fn8578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8581(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8583(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8594(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn8620(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn8626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn8634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn8636(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8637(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8638(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8668(m *base.Module, l0 int32) int32 {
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
func Fn8669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn8675(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8704(m *base.Module, l0 int32) {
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
func Fn8748(m *base.Module, l0 int32) {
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
	Fn8749(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn8759(m *base.Module, l0 int32) {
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
func Fn8769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8773(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8775(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8786(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn8786(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn8838(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn8856(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8866(m *base.Module, l0 int32) int32 {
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
func Fn8871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn8883(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn8907(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn8931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn9103(m *base.Module, l0 int32) {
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
func Fn9153(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn9171(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9213(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9281(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn9282(m *base.Module, l0 int32) int32 {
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
func Fn9310(m *base.Module, l0 int32) {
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
func Fn9339(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn9357(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9367(m *base.Module, l0 int32) int32 {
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
func Fn9368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn9384(m *base.Module, l0 int32) {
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
func Fn9404(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn9423(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9439(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9448(m *base.Module, l0 int32) {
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
func Fn9480(m *base.Module, l0 int32) {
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
	Fn9481(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn9491(m *base.Module, l0 int32) {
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
func Fn9501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn9504(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9506(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9540(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn9558(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9568(m *base.Module, l0 int32) int32 {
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
func Fn9569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn9598(m *base.Module, l0 int32) {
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
func Fn9641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn9644(m *base.Module, l0 int32) {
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
	Fn9645(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn9655(m *base.Module, l0 int32) {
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
func Fn9665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn9668(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9670(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn9694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn9701(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn9719(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9735(m *base.Module, l0 int32) int32 {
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
func Fn9783(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyNumber_Multiply(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn9817(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn9830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	var i, j float64
	b = m.G5
	if l0 == b {
		g = m.G5
		h = m.Env.PyNumber_Multiply(m, g, l1)
		a = m.M
		return h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = m.G10
	if c != d {
		f = Fn9833(m, l0, l1)
		a = m.M
		return f
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = m.Env.PyFloat_FromDouble(m, base.F64_mul(i, j))
	a = m.M
	return e
}
func Fn9840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn9887(m *base.Module, l0 int32) {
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
func Fn9897(m *base.Module, l0 int32) {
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
func Fn9918(m *base.Module, l0 int32) {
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
	Fn9919(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn9929(m *base.Module, l0 int32) {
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
func Fn9940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn9943(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9945(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn9956(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn9974(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10003(m *base.Module, l0 int32) {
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
func Fn10039(m *base.Module, l0 int32) {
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
	Fn10040(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn10050(m *base.Module, l0 int32) {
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
func Fn10060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn10063(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10065(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn10118(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn10136(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10152(m *base.Module, l0 int32) int32 {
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
func Fn10153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn10170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn10171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn10214(m *base.Module, l0 int32) {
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
func Fn10263(m *base.Module, l0 int32) {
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
	Fn10264(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn10274(m *base.Module, l0 int32) {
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
func Fn10284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn10288(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10290(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn10306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn10347(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn10365(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10375(m *base.Module, l0 int32) int32 {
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
func Fn10379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn10448(m *base.Module, l0 int32) {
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
func Fn10480(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn10498(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10516(m *base.Module, l0 int32) int32 {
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
func Fn10517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn10529(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn10537(m *base.Module, l0 int32) {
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
func Fn10581(m *base.Module, l0 int32) {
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
	Fn10582(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn10592(m *base.Module, l0 int32) {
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
func Fn10601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn10605(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10607(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn10618(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn10642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn10648(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn10666(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10676(m *base.Module, l0 int32) int32 {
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
func Fn10680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn10712(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn10727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = m.G35
	if b == d {
		goto a
	}
	if c&536870912 != 0 {
		goto a
	}
	e = m.G35
	f = m.Env.PyType_IsSubtype(m, b, e)
	a = m.M
	if f == 0 {
		goto b
	}
a:
	g = Fn10728(m, l0, l1)
	a = m.M
	return g
b:
	h = Fn10729(m, l0, l1)
	a = m.M
	return h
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
func Fn10768(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn10786(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10796(m *base.Module, l0 int32) int32 {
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
func Fn10800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn10828(m *base.Module, l0 int32) int32 {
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
func Fn10851(m *base.Module, l0 int32) {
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
func Fn10890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn10896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn10903(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn10921(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10931(m *base.Module, l0 int32) int32 {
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
func Fn10932(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn10957(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn10971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn10972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn10978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = m.G35
	if b == d {
		goto a
	}
	if c&536870912 != 0 {
		goto a
	}
	e = m.G35
	f = m.Env.PyType_IsSubtype(m, b, e)
	a = m.M
	if f == 0 {
		goto b
	}
a:
	g = Fn10976(m, l0, l1)
	a = m.M
	return g
b:
	h = Fn10977(m, l0, l1)
	a = m.M
	return h
}
func Fn10989(m *base.Module, l0 int32) {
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
func Fn11027(m *base.Module, l0 int32) {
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
	Fn11028(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn11038(m *base.Module, l0 int32) {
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
func Fn11048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn11051(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11053(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn11064(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn11071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn11088(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn11094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn11106(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11116(m *base.Module, l0 int32) int32 {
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
func Fn11117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn11127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn11128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn11132(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11172(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
func Fn11178(m *base.Module, l0 int32) {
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
func Fn11211(m *base.Module, l0 int32) {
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
	Fn11212(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn11222(m *base.Module, l0 int32) {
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
func Fn11223(m *base.Module, l0 int32) {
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
func Fn11234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn11237(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11239(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn11251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn11267(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn11273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn11285(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11295(m *base.Module, l0 int32) int32 {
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
func Fn11296(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn11336(m *base.Module, l0 int32) {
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
func Fn11365(m *base.Module, l0 int32) {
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
	Fn11366(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn11376(m *base.Module, l0 int32) {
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
func Fn11386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn11388(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11390(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn11402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn11408(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn11414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn11426(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11476(m *base.Module, l0 int32) {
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
func Fn11519(m *base.Module, l0 int32) {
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
	Fn11520(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn11530(m *base.Module, l0 int32) {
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
func Fn11540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_ = j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+12960, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn11544(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11546(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn11557(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn11570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn11585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn11590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn11596(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+109730, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, b, e, i, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.Env.PyUnicode_InternFromString(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i
b:
	return f
}
func Fn11614(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11634(m *base.Module, l0 int32) int32 {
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
func Fn11638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn11647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, i, e, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h != i {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	j = m.Env.Memcmp(m, l0+f, l1+f, c)
	a = m.M
	if j != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn11648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, e, i, f, j, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != g {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	j = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if j != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn11666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = m.G35
	if b == d {
		goto a
	}
	if c&536870912 != 0 {
		goto a
	}
	e = m.G35
	f = m.Env.PyType_IsSubtype(m, b, e)
	a = m.M
	if f == 0 {
		goto b
	}
a:
	g = Fn11667(m, l0, l1)
	a = m.M
	return g
b:
	h = Fn11668(m, l0, l1)
	a = m.M
	return h
}
func Fn11672(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11696(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != h {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	i = m.Env.Memcmp(m, l0+16, e, b)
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
