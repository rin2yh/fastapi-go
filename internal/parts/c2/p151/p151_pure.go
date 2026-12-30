//go:build !arm64 && !amd64

package p151

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p150"
	"unsafe"
)

func Fn230(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn237(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+783188+g<<2)+3608))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+783188+g<<2)+3644))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+783188+g<<2)+3716))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+783188+g<<2)+3752))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+783188+g<<2)+3788))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn548(m *base.Module) int32 {
	a := m.M
	var i, b, e, j, f, c, d, k, l, g, h int32
	i = m.G0
	b = i - 32
	m.G0 = b
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = f
	if f == 0 {
		goto a
	}
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	g = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = g
	if g != 0 {
		h = 0
		goto b
	}
a:
	h = -1
b:
	m.G0 = b + 32
	return h
}
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn698(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+787972+g<<2)+1504))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+787972+g<<2)+1540))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn890(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn1279(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn1425(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn1493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn1497(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, d, n, e, f, o, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.G58
	if b == h {
		goto a
	}
	i = m.G59
	if b == i {
		goto a
	}
	j = m.G28
	if b == j {
		goto a
	}
	k = m.G53
	if b == k {
		goto a
	}
	l = m.G17
	if b != l {
		goto c
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	return c
b:
	return g
c:
	n = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f != 0 {
		o = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, e)
		a = m.M
		return o
	}
	p = m.Env.PyObject_GetAttr(m, l0, e)
	a = m.M
	g = p
	goto b
}
func Fn1520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn1614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn1646(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1649(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn1650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn1658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn1779(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1781(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn1790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn1827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+799444+g<<2)+1892))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn1846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+799444+g<<2)+2000))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn1930(m *base.Module) int32 {
	a := m.M
	var c, e, f, q, r, s, b, g, h, i, j, k, l, n, o, p int32
	var d int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto c
	}
	q = m.G27
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn1806(m, f, r)
	a = m.M
	if s != 0 {
		goto e
	}
	return 0
a:
	return d
d:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = o + 1
	d = p
	goto a
c:
	l = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		d = l
		goto a
	}
	o = n
	goto d
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	if b == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	j = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 1073741824 {
		o = k
		goto d
	}
	d = j
	goto a
}
func Fn1955(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn1966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn2014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = m.G1
	d = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483646, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483646), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn2065(m *base.Module) int32 {
	a := m.M
	var i, b, c, d, e, f, j, k, g, h int32
	var l, n int64
	i = m.G0
	b = i - 16
	m.G0 = b
	c = m.G1
	l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(l, int64(32))
	d = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	n = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = f
	if f == 0 {
		goto a
	}
	j = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = m.G1
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29]))) = g
	if g != 0 {
		h = 0
		goto b
	}
a:
	h = -1
b:
	m.G0 = b + 16
	return h
}
func Fn2072(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn2083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn2165(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn2229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+803396+g<<2)+2000))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+803396+g<<2)+2036))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+803396+g<<2)+2108))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn2317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn2327(m *base.Module) int32 {
	a := m.M
	var c, e, f, q, r, s, b, g, h, i, j, k, l, n, o, p int32
	var d int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto c
	}
	q = m.G27
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn2193(m, f, r)
	a = m.M
	if s != 0 {
		goto e
	}
	return 0
a:
	return d
d:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = o + 1
	d = p
	goto a
c:
	l = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		d = l
		goto a
	}
	o = n
	goto d
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	if b == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	j = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 1073741824 {
		o = k
		goto d
	}
	d = j
	goto a
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn2446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn2450(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn2453(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn2454(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn2410(m, b)
	a = m.M
	h = 0
	Fn2410(m, h)
	a = m.M
	i = m.G1
	Fn2460(m, i+77910, 1144, i+2690)
	a = m.M
	return h
}
func Fn2455(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn2410(m, b)
	a = m.M
	h = 0
	Fn2410(m, h)
	a = m.M
	i = m.G1
	Fn2460(m, i+77910, 1675, i+2690)
	a = m.M
	return h
}
func Fn2457(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn2410(m, b)
	a = m.M
	h = 0
	Fn2410(m, h)
	a = m.M
	i = m.G1
	Fn2460(m, i+77910, 1756, i+2690)
	a = m.M
	return h
}
func Fn2468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn2521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[37])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn2544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[39])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn2549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[41])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[43])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	b = 0
a:
	return b
}
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[45])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[47])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, p, q, r, s, g, h, b, d, i, j int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G47
	if e == k {
		goto c
	}
	l = m.G47
	n = m.Env.PyType_IsSubtype(m, e, l)
	a = m.M
	if n == 0 {
		return -1
	}
c:
	f = -1
	o = m.G13
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_ExceptionMatches(m, p)
	a = m.M
	if q == 0 {
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G48
	if r != s {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
b:
	d = m.Env.PySet_Contains(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
a:
	return c
d:
	h = m.Env.PyFrozenSet_New(m, l1)
	a = m.M
	if h == 0 {
		c = f
		goto a
	}
	b = h
	goto b
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn3015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn3024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn3032(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn3025(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+814244+g<<2)+1312))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn3125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, p, q, r, s, g, h, b, d, i, j int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G47
	if e == k {
		goto c
	}
	l = m.G47
	n = m.Env.PyType_IsSubtype(m, e, l)
	a = m.M
	if n == 0 {
		return -1
	}
c:
	f = -1
	o = m.G13
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_ExceptionMatches(m, p)
	a = m.M
	if q == 0 {
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G48
	if r != s {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
b:
	d = m.Env.PySet_Contains(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
a:
	return c
d:
	h = m.Env.PyFrozenSet_New(m, l1)
	a = m.M
	if h == 0 {
		c = f
		goto a
	}
	b = h
	goto b
}
func Fn3153(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn3297(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn3303(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn3310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn3361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+816980+g<<2)+2308))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn3502(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn3531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn3637(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn3695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+820276+g<<2)+792))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+820276+g<<2)+828))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+820276+g<<2)+864))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+820276+g<<2)+900))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3787(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn3796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn3854(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn3912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn3941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn4016(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn4003(m, b)
	a = m.M
	h = 0
	Fn4003(m, h)
	a = m.M
	i = m.G1
	Fn4018(m, i+77634, 72, i+1372)
	a = m.M
	return h
}
func Fn4017(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn4003(m, b)
	a = m.M
	h = 0
	Fn4003(m, h)
	a = m.M
	i = m.G1
	Fn4018(m, i+77634, 83, i+1372)
	a = m.M
	return h
}
func Fn4023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn4075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn4104(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4106(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn4107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn4115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn4177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn4265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+824964+g<<2)+1540))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn4402(m *base.Module) int32 {
	a := m.M
	var c, e, f, q, r, s, b, g, h, i, j, k, l, n, o, p int32
	var d int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto c
	}
	q = m.G27
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn4264(m, f, r)
	a = m.M
	if s != 0 {
		goto e
	}
	return 0
a:
	return d
d:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = o + 1
	d = p
	goto a
c:
	l = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		d = l
		goto a
	}
	o = n
	goto d
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	if b == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	j = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 1073741824 {
		o = k
		goto d
	}
	d = j
	goto a
}
func Fn4429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn4481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn4499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn4508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn4591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn4669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, b, d, e, f, j, k, l, n, o, p, q, r, g int32
	var h float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = m.G24
	if c != i {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
a:
	return g
b:
	p = m.G23
	if c != p {
		goto d
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	q = m.Env.PyFloat_FromDouble(m, base.F64_add(h, h))
	a = m.M
	return q
c:
	if b&-8 != 8 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b&2 != 0 {
		goto f
	}
	f = e
g:
	j = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f)<<1)
	a = m.M
	return j
e:
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return o
f:
	f = 0 - e
	goto g
d:
	r = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	g = r
	goto a
}
func Fn4671(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4672(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn4683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn4703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4726(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+829108+f<<2)+3124))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+829108+g<<2)+3268))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn4750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+829108+g<<2)+3304))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn4755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+829108+g<<2)+3340))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn4896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn4971(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4972(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn5059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, i, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 1 {
		g = l0
		goto c
	}
	b = l0
	f = l1 + 16
	i = h
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto e
	}
	e = d
a:
	j = i + -1
	if j != 0 {
		b = e
		f = f + 4
		i = j
		goto d
	}
	g = e
c:
	t = m.G8
	if g != 0 {
		goto f
	}
	c = t
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
b:
	return l
e:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto a
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto a
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto b
f:
	c = g
	goto g
}
func Fn5062(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn5034(m, b)
	a = m.M
	h = 0
	Fn5034(m, h)
	a = m.M
	i = m.G1
	Fn5078(m, i+77754, 462, i+1639)
	a = m.M
	return h
}
func Fn5066(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn5084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn5154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+834452+g<<2)+2436))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn5170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+834452+g<<2)+2544))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn5316(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn5320(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn5350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn5506(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn5515(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn5582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+838996+g<<2)+uint32(_consts[80])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn5614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+838996+g<<2)+uint32(_consts[82])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn5674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn5698(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn5484(m, b)
	a = m.M
	h = 0
	Fn5484(m, h)
	a = m.M
	i = m.G1
	Fn5516(m, i+77876, 534, i+2659)
	a = m.M
	return h
}
func Fn5699(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn5484(m, b)
	a = m.M
	h = 0
	Fn5484(m, h)
	a = m.M
	i = m.G1
	Fn5516(m, i+77876, 545, i+2659)
	a = m.M
	return h
}
func Fn5817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = m.G1
	d = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483646, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483646), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn5839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, p, q, r, s, g, h, b, d, i, j int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G47
	if e == k {
		goto c
	}
	l = m.G47
	n = m.Env.PyType_IsSubtype(m, e, l)
	a = m.M
	if n == 0 {
		return -1
	}
c:
	f = -1
	o = m.G13
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_ExceptionMatches(m, p)
	a = m.M
	if q == 0 {
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G48
	if r != s {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
b:
	d = m.Env.PySet_Contains(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
a:
	return c
d:
	h = m.Env.PyFrozenSet_New(m, l1)
	a = m.M
	if h == 0 {
		c = f
		goto a
	}
	b = h
	goto b
}
func Fn5899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn5900(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn5902(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn5972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn6100(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn6102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn6113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn6256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	b = 0
a:
	return b
}
func Fn6294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+832))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn6301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+868))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn6306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+904))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn6311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+940))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn6316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+976))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn6394(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn6397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn6399(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn6538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn6559(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a float64
	var c, f, g, d, h, e, i int32
	a = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(c) {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = m.G12
	if base.F64_eq(a, base.F64_convert_i32_s(f*(1-c&3))) != 0 {
		e = g
		goto b
	}
a:
	i = m.G11
	return i
b:
	return e
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a)<<1) {
		goto a
	}
	d = c & 3
	if base.F64_ge(a, float64(0)) == 0 {
		goto e
	}
	if 1 < uint32(d) {
		goto a
	}
	if base.F64_lt(a, float64(1.073741824e+09)) != 0 {
		goto a
	}
c:
	h = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	e = h
	goto b
e:
	if d == 0 {
		goto a
	}
	if base.F64_gt(a, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn6711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn6813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn6853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+855252+g<<2)+1348))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	b = 0
a:
	return b
}
func Fn6877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+855252+g<<2)+1492))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, d, e, f, i, j, k, l, n, o, p, q, g int32
	var r float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.G24
	if c != h {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d {
		g = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	return l0
a:
	return g
b:
	o = m.G23
	if c != o {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	p = m.Env.PyFloat_FromDouble(m, base.F64_mul(r, base.F64_convert_i32_u(l2)))
	a = m.M
	return p
c:
	if b&-8 != 8 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto f
	}
	f = e
g:
	i = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f)*base.I64_extend_i32_u(l2))
	a = m.M
	return i
e:
	j = m.G24
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return n
f:
	f = 0 - e
	goto g
d:
	q = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	g = q
	goto a
}
func Fn7022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, b, d, e, f, j, k, l, n, o, p, q, r, g int32
	var h float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = m.G24
	if c != i {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
a:
	return g
b:
	p = m.G23
	if c != p {
		goto d
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	q = m.Env.PyFloat_FromDouble(m, base.F64_add(h, h))
	a = m.M
	return q
c:
	if b&-8 != 8 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b&2 != 0 {
		goto f
	}
	f = e
g:
	j = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f)<<1)
	a = m.M
	return j
e:
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return o
f:
	f = 0 - e
	goto g
d:
	r = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	g = r
	goto a
}
func Fn7024(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn7025(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn7036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn7056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn7078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7079(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+856948+f<<2)+2992))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7220(m *base.Module, l0 int32) int32 {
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
func Fn7237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn7239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, i, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 1 {
		g = l0
		goto c
	}
	b = l0
	f = l1 + 16
	i = h
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto e
	}
	e = d
a:
	j = i + -1
	if j != 0 {
		b = e
		f = f + 4
		i = j
		goto d
	}
	g = e
c:
	t = m.G8
	if g != 0 {
		goto f
	}
	c = t
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
b:
	return l
e:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto a
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto a
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto b
f:
	c = g
	goto g
}
func Fn7246(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn7252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn7336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn7340(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn7351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn7357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn7366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn7373(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn7367(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn7403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+861268+g<<2)+1492))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn7625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn7648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn7657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn7761(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn7788(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn7790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn7793(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn7803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn7820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn7927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn7973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, i, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 1 {
		g = l0
		goto c
	}
	b = l0
	f = l1 + 16
	i = h
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto e
	}
	e = d
a:
	j = i + -1
	if j != 0 {
		b = e
		f = f + 4
		i = j
		goto d
	}
	g = e
c:
	t = m.G8
	if g != 0 {
		goto f
	}
	c = t
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
b:
	return l
e:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto a
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto a
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto b
f:
	c = g
	goto g
}
func Fn7975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, d, i, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	if l4 != 0 {
		goto a
	}
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), l4)
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn7987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn7996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn8004(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn7997(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn8006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn8043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+866500+g<<2)+1072))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn8099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn8130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn8132(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn8140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn8277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn8280(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn8281(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn8256(m, b)
	a = m.M
	h = 0
	Fn8256(m, h)
	a = m.M
	i = m.G1
	Fn8287(m, i+77783, 151, i+1665)
	a = m.M
	return h
}
func Fn8284(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn8293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn8453(m *base.Module) int32 {
	a := m.M
	var c, e, f, q, r, s, b, g, h, i, j, k, l, n, o, p int32
	var d int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto c
	}
	q = m.G27
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn8311(m, f, r)
	a = m.M
	if s != 0 {
		goto e
	}
	return 0
a:
	return d
d:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = o + 1
	d = p
	goto a
c:
	l = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		d = l
		goto a
	}
	o = n
	goto d
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	if b == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	j = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 1073741824 {
		o = k
		goto d
	}
	d = j
	goto a
}
func Fn8517(m *base.Module) int32 {
	a := m.M
	var i, b, d, j, e, f, c, k, l, n, g, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	e = m.G5
	f = m.Env.PySlice_New(m, e, j, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = f
	if f == 0 {
		goto a
	}
	c = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	g = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = g
	if g != 0 {
		h = 0
		goto b
	}
a:
	h = -1
b:
	m.G0 = b + 16
	return h
}
func Fn8528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn8626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, i, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 1 {
		g = l0
		goto c
	}
	b = l0
	f = l1 + 16
	i = h
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto e
	}
	e = d
a:
	j = i + -1
	if j != 0 {
		b = e
		f = f + 4
		i = j
		goto d
	}
	g = e
c:
	t = m.G8
	if g != 0 {
		goto f
	}
	c = t
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
b:
	return l
e:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto a
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto a
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto b
f:
	c = g
	goto g
}
func Fn8631(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn8643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn8652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn8660(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn8653(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn8662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+873060+g<<2)+2988))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn8725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+873060+g<<2)+3024))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn8736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8688(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 84 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+873060+f<<2)+3096))
		base.MemoryFill(m, b, int32(0), int32(84))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn8782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn8805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, p, q, r, s, g, h, b, d, i, j int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G47
	if e == k {
		goto c
	}
	l = m.G47
	n = m.Env.PyType_IsSubtype(m, e, l)
	a = m.M
	if n == 0 {
		return -1
	}
c:
	f = -1
	o = m.G13
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_ExceptionMatches(m, p)
	a = m.M
	if q == 0 {
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G48
	if r != s {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
b:
	d = m.Env.PySet_Contains(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
a:
	return c
d:
	h = m.Env.PyFrozenSet_New(m, l1)
	a = m.M
	if h == 0 {
		c = f
		goto a
	}
	b = h
	goto b
}
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, d, i, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	if l4 != 0 {
		goto a
	}
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), l4)
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn8903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, i, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 1 {
		g = l0
		goto c
	}
	b = l0
	f = l1 + 16
	i = h
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto e
	}
	e = d
a:
	j = i + -1
	if j != 0 {
		b = e
		f = f + 4
		i = j
		goto d
	}
	g = e
c:
	t = m.G8
	if g != 0 {
		goto f
	}
	c = t
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
b:
	return l
e:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto a
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto a
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto b
f:
	c = g
	goto g
}
func Fn8908(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G21
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G21
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G22
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G21
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn8918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn8935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn9076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn9127(m *base.Module) int32 {
	a := m.M
	var h, b, d, e, c, i, j, k, l, n, f, g int32
	var o int64
	h = m.G0
	b = h - 32
	m.G0 = b
	d = m.G1
	o = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(o, int64(32))
	e = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = e
	if e == 0 {
		goto a
	}
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	f = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = f
	if f != 0 {
		g = 0
		goto b
	}
a:
	g = -1
b:
	m.G0 = b + 32
	return g
}
func Fn9135(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn9149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn9223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G51
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G51
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn9231(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+18968)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn9233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn9242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5755
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+21096, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn9245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 8560
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 43923
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 43923
	goto b
}
func Fn9260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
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
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn9375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, p, q, r, s, g, h, b, d, i, j int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G47
	if e == k {
		goto c
	}
	l = m.G47
	n = m.Env.PyType_IsSubtype(m, e, l)
	a = m.M
	if n == 0 {
		return -1
	}
c:
	f = -1
	o = m.G13
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_ExceptionMatches(m, p)
	a = m.M
	if q == 0 {
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G48
	if r != s {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
b:
	d = m.Env.PySet_Contains(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
a:
	return c
d:
	h = m.Env.PyFrozenSet_New(m, l1)
	a = m.M
	if h == 0 {
		c = f
		goto a
	}
	b = h
	goto b
}
