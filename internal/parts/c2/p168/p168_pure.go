//go:build !arm64 && !amd64

package p168

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p167"
	"unsafe"
)

func Fn242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn232(m, k)
	a = m.M
	Fn232(m, j)
	a = m.M
	Fn232(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn376(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn381(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn383(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 7652
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G15
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+27413, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn419(m, k)
	a = m.M
	Fn419(m, j)
	a = m.M
	Fn419(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn553(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn552(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn715(m, k)
	a = m.M
	Fn715(m, j)
	a = m.M
	Fn715(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn742(m, k)
	a = m.M
	Fn742(m, j)
	a = m.M
	Fn742(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn896(m *base.Module) int32 {
	a := m.M
	var l, b, d, n, e, f, g, o, c, p, q, h, r, s, i, t int32
	var u, j, k int32
	var v int64
	l = m.G0
	b = l - 16
	m.G0 = b
	d = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	v = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	g = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))) = g
	if g == 0 {
		goto a
	}
	o = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = m.G48
	if p != q {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
d:
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))) = c
b:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = m.G1
	j = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = j
	if j != 0 {
		k = 0
		goto e
	}
a:
	k = -1
e:
	m.G0 = b + 16
	return k
c:
	s = m.G1
	i = m.Env.PyFrozenSet_New(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9]))) = i
	if i == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn892(m, k)
	a = m.M
	Fn892(m, j)
	a = m.M
	Fn892(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn967(m, k)
	a = m.M
	Fn967(m, j)
	a = m.M
	Fn967(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1091(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn1112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn1143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1136(m, k)
	a = m.M
	Fn1136(m, j)
	a = m.M
	Fn1136(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1206(m, k)
	a = m.M
	Fn1206(m, j)
	a = m.M
	Fn1206(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1286(m, k)
	a = m.M
	Fn1286(m, j)
	a = m.M
	Fn1286(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1364(m, k)
	a = m.M
	Fn1364(m, j)
	a = m.M
	Fn1364(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1458(m, k)
	a = m.M
	Fn1458(m, j)
	a = m.M
	Fn1458(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1467(m, k)
	a = m.M
	Fn1467(m, j)
	a = m.M
	Fn1467(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1588(m, k)
	a = m.M
	Fn1588(m, j)
	a = m.M
	Fn1588(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1659(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+749 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+960260+d<<2+1340))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1749(m, k)
	a = m.M
	Fn1749(m, j)
	a = m.M
	Fn1749(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1818(m, k)
	a = m.M
	Fn1818(m, j)
	a = m.M
	Fn1818(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1895(m, k)
	a = m.M
	Fn1895(m, j)
	a = m.M
	Fn1895(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1973(m, k)
	a = m.M
	Fn1973(m, j)
	a = m.M
	Fn1973(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2058(m, k)
	a = m.M
	Fn2058(m, j)
	a = m.M
	Fn2058(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	b = 0
a:
	return b
}
func Fn2238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2231(m, k)
	a = m.M
	Fn2231(m, j)
	a = m.M
	Fn2231(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2290(m, k)
	a = m.M
	Fn2290(m, j)
	a = m.M
	Fn2290(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2420(m, k)
	a = m.M
	Fn2420(m, j)
	a = m.M
	Fn2420(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G16
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G24
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G16
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn2451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn2550(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn2549(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn2697(m *base.Module) int32 {
	a := m.M
	var p, b, d, e, f, q, g, c, r, s, h, i, t, j, k, l int32
	var u, n, o int32
	var v int64
	p = m.G0
	b = p - 16
	m.G0 = b
	d = m.G1
	v = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	j = m.G5
	k = m.Env.PySlice_New(m, t, j, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	n = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40]))) = n
	if n != 0 {
		o = 0
		goto b
	}
a:
	o = -1
b:
	m.G0 = b + 16
	return o
}
func Fn2704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2693(m, k)
	a = m.M
	Fn2693(m, j)
	a = m.M
	Fn2693(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2754(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1380 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+968356+d<<2+704))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn2841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2831(m, k)
	a = m.M
	Fn2831(m, j)
	a = m.M
	Fn2831(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2906(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1449 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+969236+d<<2+476))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn2983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2977(m, k)
	a = m.M
	Fn2977(m, j)
	a = m.M
	Fn2977(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3025(m, k)
	a = m.M
	Fn3025(m, j)
	a = m.M
	Fn3025(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3085(m, k)
	a = m.M
	Fn3085(m, j)
	a = m.M
	Fn3085(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3147(m, k)
	a = m.M
	Fn3147(m, j)
	a = m.M
	Fn3147(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3163(m, k)
	a = m.M
	Fn3163(m, j)
	a = m.M
	Fn3163(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3230(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1631 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+970900+d<<2+1460))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3238(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1633 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+970900+d<<2+1496))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3249(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1637 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+970900+d<<2+1568))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3255(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1639 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+970900+d<<2+1604))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3426(m, k)
	a = m.M
	Fn3426(m, j)
	a = m.M
	Fn3426(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G16
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G24
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G16
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn3584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn3588(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn3587(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn3774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3764(m, k)
	a = m.M
	Fn3764(m, j)
	a = m.M
	Fn3764(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3822(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2004 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+976580+d<<2+788))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn3914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3904(m, k)
	a = m.M
	Fn3904(m, j)
	a = m.M
	Fn3904(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn4037(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn4046(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn4100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4091(m, k)
	a = m.M
	Fn4091(m, j)
	a = m.M
	Fn4091(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4162(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2178 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 20 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+979108+d<<2)+uint32(_consts[61]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn4210(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn4224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn4227(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn4243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn4116(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn4253(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn4269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn4270(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn4311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, f, i, j, p, g, d, q, r, h, k, l, s int32
	var t, u, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= o>>1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = e<<2 + -4
	if j == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, f, f+4, j)
	c = i
a:
	m.G0 = b + 16
	return c
b:
	p = m.G5
	if l1 != p {
		goto c
	}
	g = 0
	d = m.Env.PyLong_FromSsize_t(m, g)
	a = m.M
	if d == g {
		c = g
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = m.Env.PyObject_VectorcallMethod(m, r, b+8, int32(-2147483646), int32(0))
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = h
	goto a
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn4426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4419(m, k)
	a = m.M
	Fn4419(m, j)
	a = m.M
	Fn4419(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4485(m, k)
	a = m.M
	Fn4485(m, j)
	a = m.M
	Fn4485(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4549(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2395 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+984740+d<<2+1372))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn4602(m, l0, f)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn4601(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn4640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4633(m, k)
	a = m.M
	Fn4633(m, j)
	a = m.M
	Fn4633(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4722(m, k)
	a = m.M
	Fn4722(m, j)
	a = m.M
	Fn4722(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4781(m, k)
	a = m.M
	Fn4781(m, j)
	a = m.M
	Fn4781(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4855(m, k)
	a = m.M
	Fn4855(m, j)
	a = m.M
	Fn4855(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto b
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn4992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4980(m, k)
	a = m.M
	Fn4980(m, j)
	a = m.M
	Fn4980(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn5099(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn5098(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn5051(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2640 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+988932+d<<2+1928))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn5172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5164(m, k)
	a = m.M
	Fn5164(m, j)
	a = m.M
	Fn5164(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn5241(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn5254(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn5289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5281(m, k)
	a = m.M
	Fn5281(m, j)
	a = m.M
	Fn5281(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5368(m, k)
	a = m.M
	Fn5368(m, j)
	a = m.M
	Fn5368(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5442(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn5520(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn5519(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn5513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto b
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn5570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5563(m, k)
	a = m.M
	Fn5563(m, j)
	a = m.M
	Fn5563(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5630(m, k)
	a = m.M
	Fn5630(m, j)
	a = m.M
	Fn5630(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn5877(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn5876(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn5743(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2979 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[78]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5751(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5771(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2989 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[80]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5777(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2991 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[82]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5782(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2993 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[84]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5798(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2999 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[86]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5809(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3003 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[88]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5814(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3005 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[90]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5821(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5831(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3011 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[92]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5836(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3013 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[94]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5841(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3015 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+995412+d<<2)+uint32(_consts[96]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto b
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn6157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6151(m, k)
	a = m.M
	Fn6151(m, j)
	a = m.M
	Fn6151(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6207(m *base.Module) int32 {
	a := m.M
	var j, c, e, k, f, l, g, n, o, p, q, r, s, b, d, t int32
	var h, i int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G16
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = d
		t = m.G55
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = g
		h = b + 1004944
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = b + 1004976
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = b + 1004804
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = b + 1004696
		i = 0
	} else {
		n = m.Env.PyErr_Occurred(m)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			o = m.G1
			p = m.G11
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+71259, c)
			a = m.M
		}
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))) = 0
		i = -1
	}
	m.G0 = c + 16
	return i
}
func Fn6214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6204(m, k)
	a = m.M
	Fn6204(m, j)
	a = m.M
	Fn6204(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn6314(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn6313(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn6277(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto b
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn6367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6354(m, k)
	a = m.M
	Fn6354(m, j)
	a = m.M
	Fn6354(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6397(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3448 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1005156+d<<2+1088))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6409(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3452 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1005156+d<<2+1160))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6415(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3454 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1005156+d<<2+1196))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6421(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3456 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1005156+d<<2+1232))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6500(m, k)
	a = m.M
	Fn6500(m, j)
	a = m.M
	Fn6500(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G16
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G24
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G16
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn6567(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6583(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3548 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[119])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1006468+d<<2+2344))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto b
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn6718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6709(m, k)
	a = m.M
	Fn6709(m, j)
	a = m.M
	Fn6709(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn6804(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn6803(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn6768(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3651 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1008948+d<<2+724))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6840(m, k)
	a = m.M
	Fn6840(m, j)
	a = m.M
	Fn6840(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[123])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6997(m, k)
	a = m.M
	Fn6997(m, j)
	a = m.M
	Fn6997(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7062(m, k)
	a = m.M
	Fn7062(m, j)
	a = m.M
	Fn7062(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7143(m, k)
	a = m.M
	Fn7143(m, j)
	a = m.M
	Fn7143(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn7232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7223(m, k)
	a = m.M
	Fn7223(m, j)
	a = m.M
	Fn7223(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7307(m, k)
	a = m.M
	Fn7307(m, j)
	a = m.M
	Fn7307(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7445(m, k)
	a = m.M
	Fn7445(m, j)
	a = m.M
	Fn7445(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7505(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7511(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4032 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1014452+d<<2+1504))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn7594(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn7595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn7624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn7567(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn7630(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn7643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[130])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7635(m, k)
	a = m.M
	Fn7635(m, j)
	a = m.M
	Fn7635(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7653(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4126 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1016084+d<<2+1408))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[132])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7711(m, k)
	a = m.M
	Fn7711(m, j)
	a = m.M
	Fn7711(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7791(m, k)
	a = m.M
	Fn7791(m, j)
	a = m.M
	Fn7791(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7861(m, k)
	a = m.M
	Fn7861(m, j)
	a = m.M
	Fn7861(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn7898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn8018(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8017(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn7947(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4245 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1018596+d<<2+3160))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7952(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4247 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1018596+d<<2+3196))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7957(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4249 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 20 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1018596+d<<2+3232))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn8098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8090(m, k)
	a = m.M
	Fn8090(m, j)
	a = m.M
	Fn8090(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8174(m, k)
	a = m.M
	Fn8174(m, j)
	a = m.M
	Fn8174(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8254(m, k)
	a = m.M
	Fn8254(m, j)
	a = m.M
	Fn8254(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8376(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4476 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1023940+d<<2+2472))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8518(m, k)
	a = m.M
	Fn8518(m, j)
	a = m.M
	Fn8518(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8601(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4619 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1026580+d<<2+1736))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8664(m *base.Module, l0 int32) {
	a := m.M
	var f, o, b, g, p, q, r, h, i, s, t, d, j, u, c, k int32
	var v, w, x, e, l, n int32
	_ = x
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if p&4 == f {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+52))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 103879
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, k+124813, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	s = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if s == i {
		goto a
	}
	t = m.Env.PyDict_Next(m, l0, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
	goto b
}
func Fn8722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8704(m, k)
	a = m.M
	Fn8704(m, j)
	a = m.M
	Fn8704(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn8867(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8866(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn8810(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4745 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1028484+d<<2)+uint32(_consts[146]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8817(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto b
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn8972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn9113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9103(m, k)
	a = m.M
	Fn9103(m, j)
	a = m.M
	Fn9103(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G16
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G24
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G16
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn9133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn9278(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9282(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn9286(m *base.Module, l0 int32) {
	a := m.M
	var f, o, b, g, p, q, r, h, i, s, t, d, j, u, c, k int32
	var v, w, x, e, l, n int32
	_ = x
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if p&4 == f {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+52))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 60564
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, k+124813, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	s = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if s == i {
		goto a
	}
	t = m.Env.PyDict_Next(m, l0, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
	goto b
}
func Fn9307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn9317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[149])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9310(m, k)
	a = m.M
	Fn9310(m, j)
	a = m.M
	Fn9310(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9384(m, k)
	a = m.M
	Fn9384(m, j)
	a = m.M
	Fn9384(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9448(m, k)
	a = m.M
	Fn9448(m, j)
	a = m.M
	Fn9448(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9598(m, k)
	a = m.M
	Fn9598(m, j)
	a = m.M
	Fn9598(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn9634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn9623(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9735(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn9687(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5277 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1039268+d<<2)+uint32(_consts[154]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9693(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5279 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1039268+d<<2)+uint32(_consts[156]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9887(m, k)
	a = m.M
	Fn9887(m, j)
	a = m.M
	Fn9887(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9897(m, k)
	a = m.M
	Fn9897(m, j)
	a = m.M
	Fn9897(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9949(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5455 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1044212+d<<2+436))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10003(m, k)
	a = m.M
	Fn10003(m, j)
	a = m.M
	Fn10003(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10077(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5513 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1044740+d<<2+1384))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10084(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn10188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, f, i, j, p, g, d, q, r, h, k, l, s int32
	var t, u, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= o>>1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = e<<2 + -4
	if j == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, f, f+4, j)
	c = i
a:
	m.G0 = b + 16
	return c
b:
	p = m.G5
	if l1 != p {
		goto c
	}
	g = 0
	d = m.Env.PyLong_FromSsize_t(m, g)
	a = m.M
	if d == g {
		c = g
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = m.Env.PyObject_VectorcallMethod(m, r, b+8, int32(-2147483646), int32(0))
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = h
	goto a
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn10233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10214(m, k)
	a = m.M
	Fn10214(m, j)
	a = m.M
	Fn10214(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn10252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn10376(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10375(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn10300(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5645 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1046436+d<<2+3028))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10305(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5647 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1046436+d<<2+3064))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10310(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5649 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 20 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1046436+d<<2+3100))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G18
	if a == n {
		goto c
	}
	o = m.G17
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G18
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn10455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10448(m, k)
	a = m.M
	Fn10448(m, j)
	a = m.M
	Fn10448(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10537(m, k)
	a = m.M
	Fn10537(m, j)
	a = m.M
	Fn10537(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn10677(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10676(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn10641(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5822 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1050756+d<<2+1636))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10740(m, k)
	a = m.M
	Fn10740(m, j)
	a = m.M
	Fn10740(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn10797(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10796(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn10840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto c
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn10862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10851(m, k)
	a = m.M
	Fn10851(m, j)
	a = m.M
	Fn10851(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10889(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5966 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1053188+d<<2+1108))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10895(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5968 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 20 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1053188+d<<2+1144))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G16
	if e == p {
		goto b
	}
	h = m.G35
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G14
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn11002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10989(m, k)
	a = m.M
	Fn10989(m, j)
	a = m.M
	Fn10989(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11070(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6034 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1054420+d<<2+1396))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn11178(m, k)
	a = m.M
	Fn11178(m, j)
	a = m.M
	Fn11178(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11243(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6127 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1055988+d<<2+964))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11250(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6129 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1055988+d<<2+1000))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[179])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn11336(m, k)
	a = m.M
	Fn11336(m, j)
	a = m.M
	Fn11336(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11394(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6213 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1057140+d<<2+1808))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11401(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6215 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1057140+d<<2+1844))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn11476(m, k)
	a = m.M
	Fn11476(m, j)
	a = m.M
	Fn11476(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+109639, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn11635(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43054, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn11634(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn11569(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6310 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1059076+d<<2+2536))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11584(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6316 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1059076+d<<2+2644))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11589(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6318 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1059076+d<<2+2680))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
