//go:build !arm64 && !amd64

package p179

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p178"
	"unsafe"
)

func Fn241(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	c = Fn235(m, f, b+773260, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c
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
func Fn292(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn325(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn329(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn336(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn337(m, l0, l0)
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
func Fn339(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn337(m, l0, l0)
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
func Fn344(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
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
func Fn360(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, c, h, i, j, e, k, f, l, b int32
	g = m.G5
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c != h {
		b = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(j)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i != k {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	l = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if l != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn372(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn373(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn430(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	c = Fn423(m, f, b+775784, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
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
func Fn481(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn518(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn522(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn529(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn530(m, l0, l0)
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
func Fn532(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn530(m, l0, l0)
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
func Fn537(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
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
func Fn554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn552(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn553(m, l0, l1)
	a = m.M
	return i
}
func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn577(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn599(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	c = Fn596(m, f, b+777800, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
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
func Fn627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn628(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn632(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn639(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn640(m, l0, l0)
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
func Fn642(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn640(m, l0, l0)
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
func Fn647(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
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
func Fn692(m *base.Module, l0 int32) float64 {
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
func Fn731(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn734(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn753(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	c = Fn747(m, f, b+779948, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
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
func Fn759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn772(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn773(m, l0, l1)
	a = m.M
	return i
}
func Fn797(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn831(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn835(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn842(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn843(m, l0, l0)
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
func Fn845(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn843(m, l0, l0)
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
func Fn850(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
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
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn902(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	c = Fn898(m, f, b+781064, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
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
func Fn928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn929(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn933(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn940(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn941(m, l0, l0)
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
func Fn943(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn941(m, l0, l0)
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
func Fn948(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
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
func Fn982(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	c = Fn973(m, f, b+783564, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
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
func Fn1027(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn1073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1074(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1078(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1085(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1086(m, l0, l0)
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
func Fn1088(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1086(m, l0, l0)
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
func Fn1093(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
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
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1146(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	c = Fn1143(m, f, b+784648, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c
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
func Fn1171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1172(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1176(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1183(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1184(m, l0, l0)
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
func Fn1186(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1184(m, l0, l0)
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
func Fn1191(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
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
func Fn1216(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	c = Fn1213(m, f, b+785688, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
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
func Fn1248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1249(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1253(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1260(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1261(m, l0, l0)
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
func Fn1263(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1261(m, l0, l0)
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
func Fn1268(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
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
func Fn1270(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l0)
	b = m.M
	if a != 0 {
		e = m.G16
		f = m.Env.PyObject_GetItem(m, e, a)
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
		return f
	}
	return 0
}
func Fn1271(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.G16
		f = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, e, a)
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
		return f
	}
	return 0
}
func Fn1295(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	c = Fn1293(m, f, b+786632, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c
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
func Fn1324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1325(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1329(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1336(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1337(m, l0, l0)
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
func Fn1339(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1337(m, l0, l0)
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
func Fn1344(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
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
func Fn1376(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	c = Fn1371(m, f, b+788260, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c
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
func Fn1411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1412(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1416(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1423(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1424(m, l0, l0)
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
func Fn1426(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1424(m, l0, l0)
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
func Fn1431(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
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
func Fn1479(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	c = Fn1474(m, f, b+790292, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = c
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
func Fn1515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1516(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1520(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1527(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1528(m, l0, l0)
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
func Fn1530(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1528(m, l0, l0)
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
func Fn1535(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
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
func Fn1601(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	c = Fn1595(m, f, b+792856, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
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
func Fn1612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn1623(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn1624(m, l0, l1)
	a = m.M
	return i
}
func Fn1648(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn1650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, A, B, C, c, g, h, r, s, i, j, t, k, D, l, u int32
	var E, v, n, w, o, p, x, y, q, z, F, b, d, G, H, e int32
	f = 1
	if l0 == l1 {
		e = f
		goto b
	}
	if l0 == l2 {
		e = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if -1 < B {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if C&64 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	c = 1
	if l0 == l1 {
		b = c
		goto a
	}
	if l0 == l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if g != 0 {
		goto f
	}
	h = l0
g:
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if r != l1 {
		h = r
		goto g
	}
	b = c
a:
	d = b
c:
	return d
b:
	return e
d:
	G = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	if G != 0 {
		e = f
		goto b
	}
	H = m.Env.PyErr_GivenExceptionMatches(m, l0, l2)
	a = m.M
	e = base.B2i32(H != 0)
	goto b
e:
	v = 1
	if l0 == l2 {
		b = v
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= w {
		goto j
	}
	d = 0
	goto c
h:
	D = m.G24
	if l1 == D {
		b = c
		goto a
	}
	l = l0
k:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if u != l2 {
		l = u
		goto k
	}
	b = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(1 <= s) {
		d = 0
		goto c
	}
	i = g + 16
	j = s + -1
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	k = base.B2i32(t == l1) | base.B2i32(t == l2)
	if k != 0 {
		b = k
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j + -1
		goto m
	}
	b = k
	goto a
l:
	E = m.G24
	d = base.B2i32(l2 == E)
	goto c
i:
	q = l0
n:
	if q == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if z != l2 {
		q = z
		goto n
	}
	b = v
	goto a
j:
	o = n + 16
	p = w + -1
p:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == l2)
	if x == l2 {
		b = y
		goto a
	}
	if p != 0 {
		o = o + 4
		p = p + -1
		goto p
	}
	b = y
	goto a
o:
	F = m.G24
	b = base.B2i32(l2 == F)
	goto a
}
func Fn1679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1680(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1684(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1691(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1692(m, l0, l0)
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
func Fn1694(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1692(m, l0, l0)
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
func Fn1699(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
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
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1760(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	c = Fn1757(m, f, b+794032, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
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
func Fn1785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1786(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1790(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1797(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1798(m, l0, l0)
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
func Fn1800(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1798(m, l0, l0)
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
func Fn1805(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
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
func Fn1817(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn1818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn1830(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	c = Fn1826(m, f, b+795164, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c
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
func Fn1865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1866(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1870(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1877(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1878(m, l0, l0)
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
func Fn1880(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1878(m, l0, l0)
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
func Fn1885(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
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
func Fn1908(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	c = Fn1903(m, f, b+796268, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = c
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
func Fn1944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1945(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn1949(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1956(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1957(m, l0, l0)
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
func Fn1959(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1957(m, l0, l0)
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
func Fn1964(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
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
func Fn1985(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	c = Fn1981(m, f, b+797500, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = c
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
func Fn1990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn2001(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn2002(m, l0, l1)
	a = m.M
	return i
}
func Fn2024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2025(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn2029(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2036(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2037(m, l0, l0)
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
func Fn2039(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2037(m, l0, l0)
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
func Fn2044(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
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
func Fn2047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2075(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	c = Fn2066(m, f, b+800304, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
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
func Fn2086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn2101(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn2102(m, l0, l1)
	a = m.M
	return i
}
func Fn2126(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2175(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn2179(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2186(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2187(m, l0, l0)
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
func Fn2189(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2187(m, l0, l0)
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
func Fn2194(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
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
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2243(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	c = Fn2240(m, f, b+801384, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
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
func Fn2267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2268(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn2272(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2279(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2280(m, l0, l0)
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
func Fn2282(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2280(m, l0, l0)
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
func Fn2287(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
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
func Fn2305(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	c = Fn2299(m, f, b+803088, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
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
func Fn2348(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2380(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn2384(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2391(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2392(m, l0, l0)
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
func Fn2394(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2392(m, l0, l0)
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
func Fn2399(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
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
func Fn2415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2436(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	c = Fn2430(m, f, b+805716, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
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
func Fn2448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn2459(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn2460(m, l0, l1)
	a = m.M
	return i
}
func Fn2484(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2516(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn2520(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2527(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2528(m, l0, l0)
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
func Fn2530(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2528(m, l0, l0)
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
func Fn2535(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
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
func Fn2560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn2635(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	c = Fn2631(m, f, b+807132, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = c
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
func Fn2669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2670(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn2674(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2681(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2682(m, l0, l0)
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
func Fn2684(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2682(m, l0, l0)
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
func Fn2689(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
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
func Fn2711(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	c = Fn2704(m, f, b+809060, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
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
func Fn2755(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2792(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn2796(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2803(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2804(m, l0, l0)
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
func Fn2806(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2804(m, l0, l0)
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
func Fn2811(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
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
func Fn2849(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	c = Fn2843(m, f, b+811192, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = c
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
func Fn2854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn2865(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn2866(m, l0, l1)
	a = m.M
	return i
}
func Fn2889(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+63304)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G25
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn2945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2946(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn2950(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2957(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2958(m, l0, l0)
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
func Fn2960(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2958(m, l0, l0)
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
func Fn2965(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2992(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	c = Fn2990(m, f, b+812072, 0)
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
func Fn3012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3013(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn3017(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3024(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3025(m, l0, l0)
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
func Fn3027(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3025(m, l0, l0)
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
func Fn3032(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3040(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	c = Fn3038(m, f, b+812900, 0)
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
func Fn3063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3064(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn3069(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3076(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3077(m, l0, l0)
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
func Fn3079(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3077(m, l0, l0)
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
func Fn3084(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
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
func Fn3101(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	c = Fn3098(m, f, b+813736, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = c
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
func Fn3125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3126(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn3130(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3137(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3138(m, l0, l0)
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
func Fn3140(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3138(m, l0, l0)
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
func Fn3145(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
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
func Fn3165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn3167(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn3168(m, l0, l1)
	a = m.M
	return i
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3187(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	c = Fn3176(m, f, b+817572, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = c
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
func Fn3232(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn3292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3293(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn3297(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3304(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3305(m, l0, l0)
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
func Fn3307(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3305(m, l0, l0)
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
func Fn3312(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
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
func Fn3328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn3380(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3451(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	c = Fn3440(m, f, b+822452, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = c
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
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn3562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3563(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn3567(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3574(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3575(m, l0, l0)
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
func Fn3577(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3575(m, l0, l0)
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
func Fn3582(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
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
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn3621(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn3622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn3667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3679(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3680(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3704(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3784(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	c = Fn3779(m, f, b+824812, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = c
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
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn3850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3851(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn3855(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3862(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3863(m, l0, l0)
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
func Fn3865(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3863(m, l0, l0)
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
func Fn3870(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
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
func Fn3896(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3913(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3914(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3926(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	c = Fn3920(m, f, b+827320, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = c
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
func Fn3967(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3999(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn4003(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4010(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4011(m, l0, l0)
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
func Fn4013(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4011(m, l0, l0)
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
func Fn4018(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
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
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4032(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn4078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn4113(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	c = Fn4108(m, f, b+831220, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = c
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
func Fn4142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn4167(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn4192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4193(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn4197(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4204(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4205(m, l0, l0)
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
func Fn4207(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4205(m, l0, l0)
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
func Fn4212(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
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
func Fn4262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn4259(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn4260(m, l0, l1)
	a = m.M
	return i
}
func Fn4278(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4279(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4364(m *base.Module, l0 int32) float64 {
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
func Fn4379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4440(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	c = Fn4437(m, f, b+832680, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c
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
func Fn4465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4466(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn4470(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4477(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4478(m, l0, l0)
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
func Fn4480(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4478(m, l0, l0)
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
func Fn4485(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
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
func Fn4509(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	c = Fn4503(m, f, b+834496, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = c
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
func Fn4549(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn4580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4581(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn4585(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4592(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4593(m, l0, l0)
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
func Fn4595(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4593(m, l0, l0)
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
func Fn4600(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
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
func Fn4615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn4609(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn4610(m, l0, l1)
	a = m.M
	return i
}
func Fn4620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn4655(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	c = Fn4652(m, f, b+835692, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = c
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
func Fn4660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn4669(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn4670(m, l0, l1)
	a = m.M
	return i
}
func Fn4692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4693(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn4697(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4704(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4705(m, l0, l0)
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
func Fn4707(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4705(m, l0, l0)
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
func Fn4712(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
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
func Fn4715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4743(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	c = Fn4741(m, f, b+836568, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = c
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
func Fn4770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4771(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn4775(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4782(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4783(m, l0, l0)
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
func Fn4785(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4783(m, l0, l0)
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
func Fn4790(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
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
func Fn4803(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	c = Fn4800(m, f, b+837512, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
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
func Fn4827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4828(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn4833(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4840(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4841(m, l0, l0)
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
func Fn4843(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4841(m, l0, l0)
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
func Fn4848(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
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
func Fn4878(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	c = Fn4874(m, f, b+839084, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = c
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
func Fn4888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn4897(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn4898(m, l0, l1)
	a = m.M
	return i
}
func Fn4923(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn4946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4947(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn4951(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4958(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4959(m, l0, l0)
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
func Fn4961(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4959(m, l0, l0)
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
func Fn4966(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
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
func Fn4987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5008(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	c = Fn5000(m, f, b+841688, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c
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
func Fn5015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn5024(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5025(m, l0, l1)
	a = m.M
	return i
}
func Fn5053(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn5096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5097(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn5101(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5108(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5109(m, l0, l0)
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
func Fn5111(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5109(m, l0, l0)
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
func Fn5116(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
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
func Fn5119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn5189(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	c = Fn5185(m, f, b+843080, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = c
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
func Fn5218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5219(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn5223(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5230(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5231(m, l0, l0)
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
func Fn5233(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5231(m, l0, l0)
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
func Fn5238(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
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
func Fn5262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn5254(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5255(m, l0, l1)
	a = m.M
	return i
}
func Fn5266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn5271(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5272(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn5306(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	c = Fn5302(m, f, b+844216, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = c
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
func Fn5335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5336(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn5340(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5347(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5348(m, l0, l0)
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
func Fn5350(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5348(m, l0, l0)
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
func Fn5355(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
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
func Fn5375(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5376(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5399(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	c = Fn5389(m, f, b+847036, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = c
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
func Fn5441(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn5496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5497(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn5501(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5508(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5509(m, l0, l0)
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
func Fn5511(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5509(m, l0, l0)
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
func Fn5516(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn5531(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5532(m, l0, l1)
	a = m.M
	return i
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn5588(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	c = Fn5585(m, f, b+848152, 0)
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
func Fn5614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5615(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn5619(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5626(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5627(m, l0, l0)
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
func Fn5629(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5627(m, l0, l0)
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
func Fn5634(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5678(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	c = Fn5652(m, f, b+856824, 0)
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
func Fn5684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn5704(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5705(m, l0, l1)
	a = m.M
	return i
}
func Fn5733(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn5876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5877(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn5881(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5888(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5889(m, l0, l0)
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
func Fn5891(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5889(m, l0, l0)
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
func Fn5896(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn5924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6104(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6105(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6108(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6109(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6176(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	c = Fn6174(m, f, b+859128, 0)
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
func Fn6200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6201(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn6205(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6212(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6213(m, l0, l0)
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
func Fn6215(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6213(m, l0, l0)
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
func Fn6220(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6233(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	c = Fn6227(m, f, b+860864, 0)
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
func Fn6243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn6252(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn6253(m, l0, l1)
	a = m.M
	return i
}
func Fn6280(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn6312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6313(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn6317(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6324(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6325(m, l0, l0)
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
func Fn6327(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6325(m, l0, l0)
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
func Fn6332(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn6387(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	c = Fn6378(m, f, b+863280, 0)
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
func Fn6393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn6403(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn6404(m, l0, l1)
	a = m.M
	return i
}
func Fn6458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6459(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn6463(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6470(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6471(m, l0, l0)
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
func Fn6473(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6471(m, l0, l0)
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
func Fn6478(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6533(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	c = Fn6524(m, f, b+866408, 0)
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
func Fn6577(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn6626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6627(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn6631(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6638(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6639(m, l0, l0)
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
func Fn6641(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6639(m, l0, l0)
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
func Fn6646(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6708(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6709(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6739(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	c = Fn6734(m, f, b+868420, 0)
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
func Fn6743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn6753(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn6754(m, l0, l1)
	a = m.M
	return i
}
func Fn6782(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn6806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6807(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn6811(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6818(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6819(m, l0, l0)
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
func Fn6821(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6819(m, l0, l0)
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
func Fn6826(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn6874(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	c = Fn6866(m, f, b+870924, 0)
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
func Fn6878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn6889(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn6890(m, l0, l1)
	a = m.M
	return i
}
func Fn6920(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn6966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6967(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn6971(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6978(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6979(m, l0, l0)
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
func Fn6981(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6979(m, l0, l0)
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
func Fn6986(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7026(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	c = Fn7024(m, f, b+871784, 0)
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
func Fn7054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7055(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn7059(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7066(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7067(m, l0, l0)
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
func Fn7069(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7067(m, l0, l0)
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
func Fn7074(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7092(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	c = Fn7089(m, f, b+872728, 0)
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
func Fn7097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn7107(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn7108(m, l0, l1)
	a = m.M
	return i
}
func Fn7124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7125(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn7129(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7136(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7137(m, l0, l0)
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
func Fn7139(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7137(m, l0, l0)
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
func Fn7144(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7173(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	c = Fn7170(m, f, b+873672, 0)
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
func Fn7199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7200(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn7204(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7211(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7212(m, l0, l0)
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
func Fn7214(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7212(m, l0, l0)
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
func Fn7219(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7255(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	c = Fn7250(m, f, b+874892, 0)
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
func Fn7287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7288(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn7292(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7299(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7300(m, l0, l0)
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
func Fn7302(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7300(m, l0, l0)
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
func Fn7307(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7339(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	c = Fn7334(m, f, b+876444, 0)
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
func Fn7343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn7356(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn7357(m, l0, l1)
	a = m.M
	return i
}
func Fn7379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7380(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn7384(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7391(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7392(m, l0, l0)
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
func Fn7394(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7392(m, l0, l0)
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
func Fn7399(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7413(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7414(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7479(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	c = Fn7472(m, f, b+879092, 0)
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
func Fn7518(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn7557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7558(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn7562(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7569(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7570(m, l0, l0)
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
func Fn7572(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7570(m, l0, l0)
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
func Fn7577(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn7667(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	c = Fn7663(m, f, b+880364, 0)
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
func Fn7694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7695(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn7700(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7707(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7708(m, l0, l0)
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
func Fn7710(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7708(m, l0, l0)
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
func Fn7715(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn7730(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn7731(m, l0, l1)
	a = m.M
	return i
}
func Fn7734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7742(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	c = Fn7739(m, f, b+881304, 0)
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
func Fn7768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7769(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn7773(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7780(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7781(m, l0, l0)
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
func Fn7783(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7781(m, l0, l0)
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
func Fn7788(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7821(m *base.Module) int32 {
	a := m.M
	var g, d, b, c, h, i, e, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))) = e
	m.G0 = b + d
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn7823(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	c = Fn7819(m, f, b+882296, 0)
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
func Fn7850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7851(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn7855(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7862(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7863(m, l0, l0)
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
func Fn7865(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7863(m, l0, l0)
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
func Fn7870(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7903(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	c = Fn7889(m, f, b+885884, 0)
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
func Fn7906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn7924(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn7925(m, l0, l1)
	a = m.M
	return i
}
func Fn7957(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8024(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn8028(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8035(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8036(m, l0, l0)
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
func Fn8038(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8036(m, l0, l0)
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
func Fn8043(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn8083(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn8084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn8105(m *base.Module, l0 int32) float64 {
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
func Fn8110(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, e, j, c, k, d int32
	f = m.G5
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b != g {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != j {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	k = m.Env.Memcmp(m, l0+16, e, b)
	a = m.M
	if k == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn8123(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	c = Fn8119(m, f, b+887196, 0)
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
func Fn8127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn8139(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn8140(m, l0, l1)
	a = m.M
	return i
}
func Fn8162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8163(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn8167(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8174(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8175(m, l0, l0)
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
func Fn8177(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8175(m, l0, l0)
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
func Fn8182(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8207(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	c = Fn8203(m, f, b+888136, 0)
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
func Fn8213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn8224(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn8225(m, l0, l1)
	a = m.M
	return i
}
func Fn8241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8242(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn8246(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8253(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8254(m, l0, l0)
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
func Fn8256(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8254(m, l0, l0)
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
func Fn8261(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8296(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	c = Fn8283(m, f, b+892116, 0)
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
func Fn8357(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8430(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn8434(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8441(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8442(m, l0, l0)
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
func Fn8444(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8442(m, l0, l0)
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
func Fn8449(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8506(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8507(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8557(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	c = Fn8548(m, f, b+896376, 0)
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
func Fn8570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn8581(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn8582(m, l0, l1)
	a = m.M
	return i
}
func Fn8606(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.Env.PyErr_Format(m, i, g+12987, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn8656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8657(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn8661(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8668(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8669(m, l0, l0)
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
func Fn8671(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8669(m, l0, l0)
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
func Fn8676(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8749(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	c = Fn8735(m, f, b+902172, 0)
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
func Fn8753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn8769(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn8770(m, l0, l1)
	a = m.M
	return i
}
func Fn8875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8876(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn8887(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8888(m, l0, l0)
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
func Fn8890(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8888(m, l0, l0)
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
func Fn8895(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn8915(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8916(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8962(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8963(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8978(m *base.Module, l0 int32) float64 {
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
func Fn9141(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	c = Fn9135(m, f, b+905536, 0)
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
func Fn9153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn9163(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn9164(m, l0, l1)
	a = m.M
	return i
}
func Fn9190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9191(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn9202(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9203(m, l0, l0)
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
func Fn9205(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9203(m, l0, l0)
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
func Fn9210(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9247(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn9248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn9345(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	c = Fn9342(m, f, b+906824, 0)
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
func Fn9353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn9359(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn9360(m, l0, l1)
	a = m.M
	return i
}
func Fn9376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9377(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn9388(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9389(m, l0, l0)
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
func Fn9391(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9389(m, l0, l0)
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
func Fn9396(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9419(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	c = Fn9416(m, f, b+907848, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = c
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
func Fn9441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9442(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn9454(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9455(m, l0, l0)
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
func Fn9457(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9455(m, l0, l0)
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
func Fn9462(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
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
func Fn9467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, A, B, C, c, g, h, r, s, i, j, t, k, D, l, u int32
	var E, v, n, w, o, p, x, y, q, z, F, b, d, G, H, e int32
	f = 1
	if l0 == l1 {
		e = f
		goto b
	}
	if l0 == l2 {
		e = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if -1 < B {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if C&64 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	c = 1
	if l0 == l1 {
		b = c
		goto a
	}
	if l0 == l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if g != 0 {
		goto f
	}
	h = l0
g:
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if r != l1 {
		h = r
		goto g
	}
	b = c
a:
	d = b
c:
	return d
b:
	return e
d:
	G = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	if G != 0 {
		e = f
		goto b
	}
	H = m.Env.PyErr_GivenExceptionMatches(m, l0, l2)
	a = m.M
	e = base.B2i32(H != 0)
	goto b
e:
	v = 1
	if l0 == l2 {
		b = v
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= w {
		goto j
	}
	d = 0
	goto c
h:
	D = m.G24
	if l1 == D {
		b = c
		goto a
	}
	l = l0
k:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if u != l2 {
		l = u
		goto k
	}
	b = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(1 <= s) {
		d = 0
		goto c
	}
	i = g + 16
	j = s + -1
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	k = base.B2i32(t == l1) | base.B2i32(t == l2)
	if k != 0 {
		b = k
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j + -1
		goto m
	}
	b = k
	goto a
l:
	E = m.G24
	d = base.B2i32(l2 == E)
	goto c
i:
	q = l0
n:
	if q == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if z != l2 {
		q = z
		goto n
	}
	b = v
	goto a
j:
	o = n + 16
	p = w + -1
p:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == l2)
	if x == l2 {
		b = y
		goto a
	}
	if p != 0 {
		o = o + 4
		p = p + -1
		goto p
	}
	b = y
	goto a
o:
	F = m.G24
	b = base.B2i32(l2 == F)
	goto a
}
func Fn9489(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	c = Fn9480(m, f, b+910216, 0)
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
func Fn9494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn9502(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn9503(m, l0, l1)
	a = m.M
	return i
}
func Fn9578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9579(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn9590(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9591(m, l0, l0)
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
func Fn9593(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9591(m, l0, l0)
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
func Fn9598(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9639(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	c = Fn9631(m, f, b+914096, 0)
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
func Fn9649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn9665(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn9666(m, l0, l1)
	a = m.M
	return i
}
func Fn9670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn9740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9741(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn9752(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9753(m, l0, l0)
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
func Fn9755(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9753(m, l0, l0)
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
func Fn9760(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9807(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn9808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn9820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9851(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9852(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9867(m *base.Module, l0 int32) float64 {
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
func Fn9873(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9874(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9932(m *base.Module) int32 {
	b := m.M
	var g, c, a, d, e, f int32
	var h int64
	g = m.G0
	c = 16
	a = g - c
	m.G0 = a
	d = m.G1
	h = *(*int64)(unsafe.Add(b, uint32(d)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	e = m.Env.PyTuple_FromArray(m, a+8, int32(2))
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[212]))) = e
	m.G0 = a + c
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn9935(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	c = Fn9931(m, f, b+916476, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = c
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
func Fn9996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9997(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn10008(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10009(m, l0, l0)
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
func Fn10011(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10009(m, l0, l0)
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
func Fn10016(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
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
func Fn10050(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	c = Fn10038(m, f, b+919700, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = c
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
func Fn10057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn10068(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn10069(m, l0, l1)
	a = m.M
	return i
}
func Fn10159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10160(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn10171(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10172(m, l0, l0)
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
func Fn10174(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10172(m, l0, l0)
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
func Fn10179(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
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
func Fn10188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10206(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10207(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10265(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	c = Fn10250(m, f, b+924080, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = c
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
func Fn10269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn10286(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn10287(m, l0, l1)
	a = m.M
	return i
}
func Fn10389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10390(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn10401(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10402(m, l0, l0)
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
func Fn10404(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10402(m, l0, l0)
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
func Fn10409(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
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
func Fn10412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn10449(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	d = 16
	j = m.Env.Memcmp(m, l0+d, l1+d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn10450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G18
	if b == 1 {
		c = h
		goto b
	}
	i = m.G18
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G17
	c = k
b:
	return c
}
func Fn10471(m *base.Module, l0 int32) float64 {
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
func Fn10475(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, c, e, k, l, d int32
	f = m.G5
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b != g {
		goto a
	}
	h = m.G5
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if i != j {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	k = m.G5
	l = m.Env.Memcmp(m, l0+e, k+e, b)
	a = m.M
	if l == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn10476(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, e, j, c, k, d int32
	f = m.G5
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b != g {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != j {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	k = m.Env.Memcmp(m, l0+16, e, b)
	a = m.M
	if k == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn10488(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	c = Fn10485(m, f, b+925216, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = c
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
func Fn10499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn10509(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn10510(m, l0, l1)
	a = m.M
	return i
}
func Fn10522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10523(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn10534(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10535(m, l0, l0)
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
func Fn10537(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10535(m, l0, l0)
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
func Fn10542(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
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
func Fn10553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10566(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10567(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10584(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	c = Fn10574(m, f, b+928220, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = c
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
func Fn10592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn10608(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn10609(m, l0, l1)
	a = m.M
	return i
}
func Fn10632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10626(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10623(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10692(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn10703(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10704(m, l0, l0)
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
func Fn10706(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10704(m, l0, l0)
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
func Fn10711(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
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
func Fn10714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn10750(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10751(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10781(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	c = Fn10778(m, f, b+929624, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = c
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
func Fn10789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn10794(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn10795(m, l0, l1)
	a = m.M
	return i
}
func Fn10811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10812(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn10823(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10824(m, l0, l0)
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
func Fn10826(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10824(m, l0, l0)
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
func Fn10831(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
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
func Fn10834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn10855(m *base.Module, l0 int32) float64 {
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
func Fn10896(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	c = Fn10889(m, f, b+931236, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = c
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
func Fn10900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn10909(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn10910(m, l0, l1)
	a = m.M
	return i
}
func Fn10946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10947(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn10958(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10959(m, l0, l0)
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
func Fn10961(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10959(m, l0, l0)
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
func Fn10966(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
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
func Fn10969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10995(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10996(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11009(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11010(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11036(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	c = Fn11027(m, f, b+934068, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = c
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
func Fn11042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn11055(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn11056(m, l0, l1)
	a = m.M
	return i
}
func Fn11080(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11073(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11070(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11133(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn11144(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11145(m, l0, l0)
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
func Fn11147(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11145(m, l0, l0)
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
func Fn11152(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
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
func Fn11155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11166(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11167(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11211(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11212(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11224(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	c = Fn11217(m, f, b+936664, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = c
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
func Fn11228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn11239(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn11240(m, l0, l1)
	a = m.M
	return i
}
func Fn11267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11258(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11255(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11313(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn11324(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11325(m, l0, l0)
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
func Fn11327(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11325(m, l0, l0)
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
func Fn11332(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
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
func Fn11335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11382(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	c = Fn11376(m, f, b+938848, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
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
func Fn11420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11413(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11410(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11455(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn11466(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11467(m, l0, l0)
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
func Fn11469(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11467(m, l0, l0)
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
func Fn11474(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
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
func Fn11529(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	c = Fn11517(m, f, b+942592, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = c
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
func Fn11537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn11554(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn11555(m, l0, l1)
	a = m.M
	return i
}
func Fn11575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11568(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11565(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, A, B, C, c, g, h, r, s, i, j, t, k, D, l, u int32
	var E, v, n, w, o, p, x, y, q, z, F, b, d, G, H, e int32
	f = 1
	if l0 == l1 {
		e = f
		goto b
	}
	if l0 == l2 {
		e = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if -1 < B {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if C&64 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	c = 1
	if l0 == l1 {
		b = c
		goto a
	}
	if l0 == l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if g != 0 {
		goto f
	}
	h = l0
g:
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if r != l1 {
		h = r
		goto g
	}
	b = c
a:
	d = b
c:
	return d
b:
	return e
d:
	G = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	if G != 0 {
		e = f
		goto b
	}
	H = m.Env.PyErr_GivenExceptionMatches(m, l0, l2)
	a = m.M
	e = base.B2i32(H != 0)
	goto b
e:
	v = 1
	if l0 == l2 {
		b = v
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= w {
		goto j
	}
	d = 0
	goto c
h:
	D = m.G24
	if l1 == D {
		b = c
		goto a
	}
	l = l0
k:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if u != l2 {
		l = u
		goto k
	}
	b = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(1 <= s) {
		d = 0
		goto c
	}
	i = g + 16
	j = s + -1
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	k = base.B2i32(t == l1) | base.B2i32(t == l2)
	if k != 0 {
		b = k
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j + -1
		goto m
	}
	b = k
	goto a
l:
	E = m.G24
	d = base.B2i32(l2 == E)
	goto c
i:
	q = l0
n:
	if q == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if z != l2 {
		q = z
		goto n
	}
	b = v
	goto a
j:
	o = n + 16
	p = w + -1
p:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == l2)
	if x == l2 {
		b = y
		goto a
	}
	if p != 0 {
		o = o + 4
		p = p + -1
		goto p
	}
	b = y
	goto a
o:
	F = m.G24
	b = base.B2i32(l2 == F)
	goto a
}
func Fn11643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11644(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn11655(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11656(m, l0, l0)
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
func Fn11658(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11656(m, l0, l0)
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
func Fn11663(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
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
func Fn11676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.G34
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
func Fn11689(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11690(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11738(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11739(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11779(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	c = Fn11776(m, f, b+943976, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = c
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
func Fn11802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+60073)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11803(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+8987)
	a = m.M
	return 0
}
func Fn11815(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11816(m, l0, l0)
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
func Fn11818(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11816(m, l0, l0)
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
func Fn11823(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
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
func Fn11836(m *base.Module, l0 int32) float64 {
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
func Fn11855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
