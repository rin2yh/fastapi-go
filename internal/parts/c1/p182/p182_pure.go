//go:build !arm64 && !amd64

package p182

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p181"
	"unsafe"
)

func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn381(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn393(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn437(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn442(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn545(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	c = Fn543(m, f, b+713224, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn558(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn570(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn606(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	c = Fn600(m, f, b+715040, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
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
	return -1
}
func Fn651(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn676(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn688(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn717(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn766(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	c = Fn748(m, f, b+721712, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn813(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn897(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn909(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn951(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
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
	return -1
}
func Fn1076(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn1078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn1164(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1165(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1184(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	c = Fn1181(m, f, b+723176, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn1205(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1217(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn1242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn1243(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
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
	return -1
}
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, 0)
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
	return -1
}
func Fn1297(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1321(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	c = Fn1316(m, f, b+725084, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn1362(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn1379(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1391(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn1429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn1430(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1456(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	c = Fn1452(m, f, b+726300, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn1480(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1493(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn1519(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1520(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1532(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	c = Fn1528(m, f, b+727576, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn1558(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1571(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn1596(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn1598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn1612(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn1618(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1619(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1651(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	c = Fn1646(m, f, b+728988, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn1676(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1688(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn1720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn1721(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1768(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	c = Fn1765(m, f, b+730232, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn1783(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1796(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn1833(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	c = Fn1830(m, f, b+731112, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn1853(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1865(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn1901(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	c = Fn1895(m, f, b+733104, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn1946(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn1972(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn1984(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn2020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn2021(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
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
	return -1
}
func Fn2058(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	c = Fn2051(m, f, b+735508, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn2102(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2131(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2143(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn2187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn2188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn2189(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2191(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2192(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn2194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn2200(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn2202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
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
	return -1
}
func Fn2252(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	c = Fn2245(m, f, b+738588, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn2297(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2327(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2339(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn2367(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, d, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn2449(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	c = Fn2442(m, f, b+740756, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn2487(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2515(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2527(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn2561(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn2563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn2578(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	c = Fn2569(m, f, b+744272, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn2624(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2665(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2677(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn2709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn2710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn2711(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2721(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn2723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn2747(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2748(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn2750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn2830(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	c = Fn2826(m, f, b+746060, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn2859(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2871(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn2913(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	c = Fn2907(m, f, b+747888, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn2956(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2981(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2993(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn3021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn3023(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3029(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn3031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn3054(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	c = Fn3047(m, f, b+750172, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn3092(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn3115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3121(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3133(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn3172(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3173(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn3175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn3183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn3185(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3221(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	c = Fn3215(m, f, b+753288, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn3259(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn3277(m *base.Module, l0 int32) {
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
func Fn3306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3312(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3324(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn3353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn3354(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3389(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	c = Fn3380(m, f, b+756024, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn3429(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3467(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3479(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn3509(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn3539(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	c = Fn3531(m, f, b+758656, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn3585(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn3621(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3633(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn3656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn3657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn3658(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3714(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	c = Fn3711(m, f, b+759848, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn3734(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3746(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn3788(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	c = Fn3771(m, f, b+764388, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn3838(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn3856(m *base.Module, l0 int32) {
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
func Fn3858(m *base.Module, l0 int32) int32 {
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
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3943(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn3955(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn3983(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3984(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn3986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn4041(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	c = Fn4036(m, f, b+766992, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn4077(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn4093(m *base.Module, l0 int32) {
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
func Fn4110(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4122(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn4159(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	c = Fn4153(m, f, b+769912, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn4184(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, h, i, d, e int32
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	h = m.G34
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == f {
		d = 58623
	} else {
		d = 58629
	}
	if c == g {
		e = 58657
	} else {
		e = d
	}
	m.Env.PyErr_SetString(m, i, b+e)
	a = m.M
	return
}
func Fn4195(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn4217(m *base.Module, l0 int32) {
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
func Fn4229(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, c, f, d, g, h int32
	e = m.G0
	a = e - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	f = m.G5
	if c != 0 {
		d = c
	} else {
		d = f
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	g = m.G1
	h = m.Env.PyUnicode_FromFormat(m, g+97551, a)
	b = m.M
	m.G0 = a + 16
	return h
}
func Fn4237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4267(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4279(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn4331(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	c = Fn4324(m, f, b+772384, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn4369(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn4386(m *base.Module, l0 int32) {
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
func Fn4397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4420(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4432(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn4472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, d, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn4487(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	c = Fn4481(m, f, b+774432, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn4530(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn4555(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4567(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn4592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn4593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn4594(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4650(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	c = Fn4618(m, f, b+783820, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn4676(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, h, i, d, e int32
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	h = m.G34
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == f {
		d = 58623
	} else {
		d = 58629
	}
	if c == g {
		e = 58657
	} else {
		e = d
	}
	m.Env.PyErr_SetString(m, i, b+e)
	a = m.M
	return
}
func Fn4687(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn4710(m *base.Module, l0 int32) {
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
func Fn4723(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, c, f, d, g, h int32
	e = m.G0
	a = e - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	f = m.G5
	if c != 0 {
		d = c
	} else {
		d = f
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	g = m.G1
	h = m.Env.PyUnicode_FromFormat(m, g+97551, a)
	b = m.M
	m.G0 = a + 16
	return h
}
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4890(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn4902(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4912(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn4910(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn4917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn4946(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn4948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn4958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, d, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	f = m.Env.PyObject_GetOptionalAttr(m, l0, l1, a+12)
	b = m.M
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l2)))
		if 1073741823 < d {
			c = l2
		} else {
			*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
			c = l2
		}
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = g
	}
	m.G0 = a + 16
	return c
}
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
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
func Fn5014(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5015(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn5017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn5066(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	c = Fn5062(m, f, b+785360, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn5091(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5103(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5110(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5111(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5113(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5111(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn5134(m *base.Module, l0 int32) float64 {
	b := m.M
	var a, c, d int32
	var e float64
	a = m.Env.PyFloat_FromString(m, l0)
	b = m.M
	if a != 0 {
		e = *(*float64)(unsafe.Add(b, uint32(a)+8))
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
	return float64(-1)
}
func Fn5149(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn5168(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	c = Fn5162(m, f, b+787516, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn5197(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn5215(m *base.Module, l0 int32) {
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
func Fn5233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5244(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5256(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5264(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5264(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn5295(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	c = Fn5291(m, f, b+788480, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn5318(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5330(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5337(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5338(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5338(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn5385(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	c = Fn5381(m, f, b+790432, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn5415(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn5433(m *base.Module, l0 int32) {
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
func Fn5450(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5462(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5470(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5470(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn5520(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	c = Fn5517(m, f, b+791816, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn5534(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5547(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5555(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5555(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn5589(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	c = Fn5585(m, f, b+793404, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn5640(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn5656(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5668(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5676(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5676(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn5697(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn5711(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	c = Fn5703(m, f, b+795720, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn5751(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn5788(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5800(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5808(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5808(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn5840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn5841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn5842(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5870(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	c = Fn5865(m, f, b+797296, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn5908(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn5920(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5928(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5930(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn5928(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn5935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn5960(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	c = Fn5954(m, f, b+799312, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn6009(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn6021(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6028(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn6029(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn6031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn6029(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn6036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn6048(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn6050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn6072(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6073(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn6075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn6077(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn6092(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	c = Fn6089(m, f, b+800872, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn6119(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn6131(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn6139(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn6141(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn6139(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn6146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn6225(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	c = Fn6162(m, f, b+818368, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn6274(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, h, i, d, e int32
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	h = m.G34
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == f {
		d = 58623
	} else {
		d = 58629
	}
	if c == g {
		e = 58657
	} else {
		e = d
	}
	m.Env.PyErr_SetString(m, i, b+e)
	a = m.M
	return
}
func Fn6285(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn6308(m *base.Module, l0 int32) {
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
func Fn6321(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, c, f, d, g, h int32
	e = m.G0
	a = e - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	f = m.G5
	if c != 0 {
		d = c
	} else {
		d = f
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	g = m.G1
	h = m.Env.PyUnicode_FromFormat(m, g+97551, a)
	b = m.M
	m.G0 = a + 16
	return h
}
func Fn6329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6653(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn6665(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn6673(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn6675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn6673(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn6680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn6683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn6684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn6685(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, d, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	f = m.Env.PyObject_GetOptionalAttr(m, l0, l1, a+12)
	b = m.M
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l2)))
		if 1073741823 < d {
			c = l2
		} else {
			*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
			c = l2
		}
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = g
	}
	m.G0 = a + 16
	return c
}
func Fn6755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = m.G10
	if b == d {
		goto a
	}
	if c&536870912 != 0 {
		goto a
	}
	e = m.G10
	f = m.Env.PyType_IsSubtype(m, b, e)
	a = m.M
	if f == 0 {
		goto b
	}
a:
	g = Fn6757(m, l0, l1)
	a = m.M
	return g
b:
	h = Fn6758(m, l0, l1)
	a = m.M
	return h
}
func Fn6790(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6791(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn6793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn6849(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn6851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn6910(m *base.Module, l0 int32) float64 {
	b := m.M
	var a, c, d int32
	var e float64
	a = m.Env.PyFloat_FromString(m, l0)
	b = m.M
	if a != 0 {
		e = *(*float64)(unsafe.Add(b, uint32(a)+8))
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
	return float64(-1)
}
func Fn6998(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	c = Fn6991(m, f, b+823132, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn7035(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn7051(m *base.Module, l0 int32) {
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
func Fn7080(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7092(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7099(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7100(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7100(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn7146(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	c = Fn7139(m, f, b+825744, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn7182(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn7198(m *base.Module, l0 int32) {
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
func Fn7232(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7244(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7252(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7252(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn7300(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	c = Fn7292(m, f, b+828340, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn7338(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn7354(m *base.Module, l0 int32) {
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
func Fn7389(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7401(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7409(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7409(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn7448(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	c = Fn7444(m, f, b+830180, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn7483(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn7499(m *base.Module, l0 int32) {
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
func Fn7516(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7528(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7535(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7536(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7536(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn7559(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	c = Fn7557(m, f, b+831032, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn7570(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7582(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7590(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7590(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn7615(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	c = Fn7612(m, f, b+831928, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn7636(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7648(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7656(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7656(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn7693(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	c = Fn7689(m, f, b+833672, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn7733(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn7751(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7763(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7771(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7773(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7771(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn7819(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	c = Fn7808(m, f, b+837272, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn7859(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn7877(m *base.Module, l0 int32) {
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
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7928(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn7940(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7948(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7950(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn7948(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn7955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn7958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn7960(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8003(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8004(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn8006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn8020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, d, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	f = m.Env.PyObject_GetOptionalAttr(m, l0, l1, a+12)
	b = m.M
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l2)))
		if 1073741823 < d {
			c = l2
		} else {
			*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
			c = l2
		}
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = g
	}
	m.G0 = a + 16
	return c
}
func Fn8026(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn8036(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	c = Fn8032(m, f, b+838732, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn8059(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn8072(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn8080(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn8082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn8080(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn8087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn8109(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn8155(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	c = Fn8129(m, f, b+846032, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn8193(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8211(m *base.Module, l0 int32) {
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
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8342(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn8354(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn8362(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn8364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn8362(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn8369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn8455(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = m.G10
	if b == d {
		goto a
	}
	if c&536870912 != 0 {
		goto a
	}
	e = m.G10
	f = m.Env.PyType_IsSubtype(m, b, e)
	a = m.M
	if f == 0 {
		goto b
	}
a:
	g = Fn8474(m, l0, l1)
	a = m.M
	return g
b:
	h = Fn8475(m, l0, l1)
	a = m.M
	return h
}
func Fn8493(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	c = Fn8489(m, f, b+848188, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn8529(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8546(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn8558(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn8566(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn8568(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn8566(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn8573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn8594(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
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
	return -1
}
func Fn8601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn8620(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	c = Fn8611(m, f, b+851260, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn8668(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8710(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn8722(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn8730(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn8732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn8730(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn8737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn8830(m *base.Module, l0 int32) float64 {
	b := m.M
	var a, c, d int32
	var e float64
	a = m.Env.PyFloat_FromString(m, l0)
	b = m.M
	if a != 0 {
		e = *(*float64)(unsafe.Add(b, uint32(a)+8))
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
	return float64(-1)
}
func Fn8853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, d, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn8867(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn8869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn8894(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	c = Fn8875(m, f, b+856912, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn8945(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9046(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9058(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9066(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9068(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9066(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn9081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, d, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	f = m.Env.PyObject_GetOptionalAttr(m, l0, l1, a+12)
	b = m.M
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l2)))
		if 1073741823 < d {
			c = l2
		} else {
			*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
			c = l2
		}
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = g
	}
	m.G0 = a + 16
	return c
}
func Fn9091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, d, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn9116(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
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
	return -1
}
func Fn9191(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9192(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn9194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn9246(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	c = Fn9228(m, f, b+862472, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn9252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, d, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	f = m.Env.PyObject_GetOptionalAttr(m, l0, l1, a+12)
	b = m.M
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l2)))
		if 1073741823 < d {
			c = l2
		} else {
			*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
			c = l2
		}
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = g
	}
	m.G0 = a + 16
	return c
}
func Fn9291(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn9380(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9392(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9400(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9400(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn9428(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9429(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn9431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn9450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn9452(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9501(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	c = Fn9497(m, f, b+863880, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn9531(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9543(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9551(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9551(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn9576(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn9587(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	c = Fn9582(m, f, b+865596, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn9631(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn9648(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9660(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9668(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9668(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn9687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn9688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn9689(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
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
	return -1
}
func Fn9735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d <= b {
		f = m.Env.PyList_Append(m, l0, l1)
		a = m.M
		return f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
}
func Fn9749(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	c = Fn9742(m, f, b+867828, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn9798(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn9826(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9838(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9846(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9846(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn9891(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	c = Fn9888(m, f, b+868824, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn9909(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9921(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9928(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9929(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn9929(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn9936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn9949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn9950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn9951(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9982(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	c = Fn9978(m, f, b+869864, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn10002(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10014(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10022(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10022(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn10059(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	c = Fn10051(m, f, b+873120, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn10117(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn10137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10153(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10165(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10173(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10173(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn10198(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn10200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn10213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, g, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if !(1 <= c) {
		return 0
	}
	a = l1 + 16
	d = c
a:
	g = *(*int32)(unsafe.Add(b, uint32(a)))
	e = m.Env.PyUnicode_Tailmatch(m, l0, g, int32(0), int32(2147483647), int32(-1))
	b = m.M
	if e != 0 {
		goto b
	}
	f = d + -1
	if f != 0 {
		a = a + 4
		d = f
		goto a
	}
	return 0
b:
	return e
}
func Fn10223(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10224(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn10226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn10298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn10299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn10300(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10346(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	c = Fn10339(m, f, b+876164, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn10392(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn10403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10423(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10435(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10443(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10443(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn10463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn10464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn10465(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, d, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn10526(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	c = Fn10523(m, f, b+877320, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn10551(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10563(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10570(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10571(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10571(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn10598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn10599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn10600(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10608(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	c = Fn10606(m, f, b+878152, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn10625(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10638(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10646(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10646(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn10667(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	c = Fn10663(m, f, b+879192, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn10698(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+97529, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10710(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10718(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10720(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10718(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn10778(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	c = Fn10753(m, f, b+886496, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn10826(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn10910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10966(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10973(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10974(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn10974(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn10981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn11020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, d, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn11054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn11055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn11056(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11083(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11149(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	c = Fn11144(m, f, b+888300, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn11191(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11199(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11199(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn11233(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn11241(m *base.Module) int32 {
	a := m.M
	var g, d, b, c, h, i, e, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))) = e
	m.G0 = b + d
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn11244(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	c = Fn11239(m, f, b+889468, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn11284(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11291(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11292(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11294(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11292(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn11319(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	c = Fn11313(m, f, b+890892, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn11365(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11372(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11373(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11373(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn11390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn11391(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11412(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	c = Fn11407(m, f, b+892436, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn11429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11462(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11470(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11470(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn11502(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	c = Fn11496(m, f, b+894712, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn11542(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn11588(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11596(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11596(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn11626(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn11641(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	c = Fn11638(m, f, b+895848, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn11674(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11682(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11682(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn11718(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	c = Fn11714(m, f, b+896888, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn11752(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11760(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn11760(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn11767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn11784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, d, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn11806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if d&8 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if c != 0 {
		f = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, -2147483646, 0)
		a = m.M
		return f
	}
a:
	g = m.Env.PyObject_VectorcallDict(m, l0, l1, int32(-2147483646), int32(0))
	a = m.M
	return g
}
func Fn11837(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	c = Fn11812(m, f, b+904972, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn11883(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.Env.PyErr_Format(m, i, g+14435, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn11911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
func Fn11916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
func Fn12002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
func Fn12020(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn12028(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn12030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn12028(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn12035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn12062(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12063(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn12065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn12101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn12102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, f, i, c, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != g {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 1
b:
	return d
a:
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != i {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	j = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if j == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn12115(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn12135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + c
	return 0
a:
	return 0
b:
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.Env.PyErr_ExceptionMatches(m, f)
	a = m.M
	if g == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn12140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, d, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn12312(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	c = Fn12309(m, f, b+906248, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn12342(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn12350(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn12352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn12350(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn12357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn12377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn12378(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12394(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	c = Fn12388(m, f, b+907824, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn12439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12458(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn12466(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn12468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn12466(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn12473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn12501(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
func Fn12517(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	c = Fn12514(m, f, b+909100, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn12559(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn12567(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn12569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn12567(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn12574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn12598(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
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
