//go:build !arm64 && !amd64

package p161

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p160"
	"unsafe"
)

func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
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
	y = m.G11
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
	s = m.G21
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G11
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
func Fn269(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn382(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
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
func Fn405(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d float64
	var f, i, n, g, j, h, a, o, p, q, r, s, e, k, l, b int32
	d = *(*float64)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	if 15 < uint32(f) {
		goto c
	}
	i = 1
	n = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if base.F64_ne(d, base.F64_convert_i32_s(n*(i-f&3))) != 0 {
		b = i
		goto a
	}
	return 0
a:
	return b
c:
	g = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		b = g
		goto a
	}
	j = f & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto d
	}
	h = 1
	if uint32(h) < uint32(j) {
		b = h
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = h
		goto a
	}
e:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	c = m.M
	if a != 0 {
		goto f
	}
	return -1
d:
	if j == 0 {
		b = g
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = g
		goto a
	}
	goto e
f:
	o = m.G9
	if a == o {
		goto b
	}
	p = m.G10
	if a == p {
		goto b
	}
	q = m.G5
	if a != q {
		goto g
	}
b:
	r = m.G9
	e = base.B2i32(a == r)
h:
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(c, uint32(a))) = l
	if l != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	c = m.M
	b = e
	goto a
g:
	s = m.Env.PyObject_IsTrue(m, a)
	c = m.M
	e = s
	goto h
}
func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, k, w, x, y, c, e, l, n, o, p, q, b, r, s int32
	var f, g, h, z, A, i, t, B, C, d, D, E, j int32
	u = m.G5
	if l1 != u {
		goto d
	}
	v = m.G5
	if l0 != v {
		goto c
	}
	return 0
b:
	return base.B2i32(j != 0)
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = D - E
	goto b
a:
	return d
c:
	B = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	C = Fn415(m, B)
	a = m.M
	d = C
	goto a
d:
	if l0 == l1 {
		d = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = m.G34
	if k == w {
		x = Fn405(m, l0, l1)
		a = m.M
		return x
	}
	y = m.G12
	if k != y {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != e {
		goto f
	}
	b = int32(uint32(c) >> 3)
g:
	r = 0
	if b == r {
		d = r
		goto a
	}
	if b == 1 {
		goto e
	}
	s = b<<2 + 8
	f = l0 + s
	g = l1 + s
	h = b
h:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	i = z - A
	if uint32(h) < 2 {
		j = i
		goto b
	}
	t = -4
	if i == 0 {
		f = f + t
		g = g + t
		h = h + -1
		goto h
	}
	j = i
	goto b
f:
	l = 3
	n = c & l
	if n != e&l {
		return 1
	}
	o = 1
	p = 3
	q = int32(uint32(c) >> (uint(p) % 32))
	if base.B2i32(q-int32(uint32(e)>>(uint(p)%32)) != 0)&base.B2i32(n != o) != 0 {
		d = o
		goto a
	}
	b = q
	goto g
}
func Fn487(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn479(m, k)
	a = m.M
	Fn479(m, j)
	a = m.M
	Fn479(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn560(m *base.Module) int32 {
	a := m.M
	var j, c, e, k, f, l, g, n, o, p, q, r, s, b, t, d int32
	var h, i int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		t = m.G44
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g
		h = b + 839348
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b + 839376
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b + 839080
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b + 838824
		i = 0
	} else {
		n = m.Env.PyErr_Occurred(m)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			o = m.G1
			p = m.G16
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+64351, c)
			a = m.M
		}
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9]))) = 0
		i = -1
	}
	m.G0 = c + 16
	return i
}
func Fn582(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, e, n, o, p, f, q, r, s, d, g, t, u, h, c int32
	var v, i, w, x, j, k int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	l = m.G9
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e {
		goto b
	}
	n = m.G9
	*(*int32)(unsafe.Add(a, uint32(n))) = e + 1
b:
	o = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f {
		goto c
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = f + 1
c:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(s)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h = u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	v = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i {
		goto e
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = i + 1
e:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	return c
a:
	Fn557(m, b)
	a = m.M
	j = 0
	Fn557(m, j)
	a = m.M
	k = m.G1
	Fn589(m, k+77659, 162, k+2522)
	a = m.M
	return j
}
func Fn593(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn724(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn723(m, c)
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
func Fn658(m *base.Module, l0 int32) int32 {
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
func Fn662(m *base.Module, l0 int32) {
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
	if q != o+202 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+837332+d<<2+2356))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn668(m *base.Module, l0 int32) {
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
	if q != o+204 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+837332+d<<2+2392))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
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
	y = m.G11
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
	s = m.G21
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G11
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
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G11
	if e == p {
		goto c
	}
	h = m.G33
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
	r = m.G32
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
	t = m.G31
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
func Fn946(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn941(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn1151(m, c)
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
func Fn1050(m *base.Module, l0 int32) {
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
	if q != o+404 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+840532+d<<2+3668))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn1199(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn1229(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn1234(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn1358(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn1449(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn1448(m, c)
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
func Fn1467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn1539(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn1668(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn1667(m, c)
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
func Fn1586(m *base.Module, l0 int32) {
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
	if q != o+775 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+846420+d<<2+2652))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	p = m.G11
	if e == p {
		goto b
	}
	h = m.G33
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
	r = m.G32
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
	t = m.G31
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
func Fn1718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn1851(m *base.Module, l0 int32) {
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
	if q != o+945 {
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
	*(*int32)(unsafe.Add(a, uint32(j+849524+d<<2+2200))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1871(m *base.Module, l0 int32) {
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
	if q != o+951 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+849524+d<<2+2308))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1883(m *base.Module, l0 int32) {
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
	if q != o+955 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+849524+d<<2+2380))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1971(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn2140(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2051(m, k)
	a = m.M
	Fn2051(m, j)
	a = m.M
	Fn2051(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn2335(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2332(m, k)
	a = m.M
	Fn2332(m, j)
	a = m.M
	Fn2332(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn2381(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn2462(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn2461(m, c)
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
func Fn2496(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 89794
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, k+100081, b)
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
func Fn2611(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2608(m, k)
	a = m.M
	Fn2608(m, j)
	a = m.M
	Fn2608(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn2790(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, e, n, o, p, f, q, r, s, d, g, t, u, h, c int32
	var v, i, w, x, j, k int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	l = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e {
		goto b
	}
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(n))) = e + 1
b:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = m.G10
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f {
		goto c
	}
	q = m.G10
	*(*int32)(unsafe.Add(a, uint32(q))) = f + 1
c:
	r = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(s)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h = u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	v = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i {
		goto e
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = i + 1
e:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	return c
a:
	Fn2762(m, b)
	a = m.M
	j = 0
	Fn2762(m, j)
	a = m.M
	k = m.G1
	Fn2794(m, k+77100, 824, k+779)
	a = m.M
	return j
}
func Fn2802(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn2907(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn2906(m, c)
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
func Fn2849(m *base.Module, l0 int32) int32 {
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
func Fn2962(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d float64
	var f, i, n, g, j, h, a, o, p, q, r, s, e, k, l, b int32
	d = *(*float64)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	if 15 < uint32(f) {
		goto c
	}
	i = 1
	n = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if base.F64_ne(d, base.F64_convert_i32_s(n*(i-f&3))) != 0 {
		b = i
		goto a
	}
	return 0
a:
	return b
c:
	g = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		b = g
		goto a
	}
	j = f & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto d
	}
	h = 1
	if uint32(h) < uint32(j) {
		b = h
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = h
		goto a
	}
e:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	c = m.M
	if a != 0 {
		goto f
	}
	return -1
d:
	if j == 0 {
		b = g
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = g
		goto a
	}
	goto e
f:
	o = m.G9
	if a == o {
		goto b
	}
	p = m.G10
	if a == p {
		goto b
	}
	q = m.G5
	if a != q {
		goto g
	}
b:
	r = m.G9
	e = base.B2i32(a == r)
h:
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(c, uint32(a))) = l
	if l != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	c = m.M
	b = e
	goto a
g:
	s = m.Env.PyObject_IsTrue(m, a)
	c = m.M
	e = s
	goto h
}
func Fn2964(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn3023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, i, u, v, w, c, e, j, k, l, n, o, b, p, f int32
	var g, h, x, y, q, r, z, A, d, B, C int32
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.G5
	if l0 != t {
		goto b
	}
	return 1
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(B-C == 0)
a:
	return d
b:
	z = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	A = Fn2917(m, z)
	a = m.M
	d = A
	goto a
c:
	if l0 == l1 {
		d = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G34
	if i == u {
		v = Fn2977(m, l0, l1)
		a = m.M
		return v
	}
	w = m.G12
	if i != w {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != e {
		goto e
	}
	b = int32(uint32(c) >> 3)
f:
	if b == 0 {
		d = 1
		goto a
	}
	if b == 1 {
		goto d
	}
	p = b<<2 + 8
	f = l0 + p
	g = l1 + p
	h = b
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	q = x - y
	if uint32(h) < 2 {
		goto h
	}
	r = -4
	if q == 0 {
		f = f + r
		g = g + r
		h = h + -1
		goto g
	}
h:
	return base.B2i32(q == 0)
e:
	j = 3
	k = c & j
	if k != e&j {
		return 0
	}
	l = 0
	n = 3
	o = int32(uint32(c) >> (uint(n) % 32))
	if base.B2i32(o-int32(uint32(e)>>(uint(n)%32)) != l)&base.B2i32(k != 1) != 0 {
		d = l
		goto a
	}
	b = o
	goto f
}
func Fn3062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, r, s, g, h, t, b, u, v int32
	var w, x, y, d, i, j, c int32
	k = m.G5
	if l1 != k {
		goto e
	}
	l = m.G5
	if l0 != l {
		goto b
	}
	return 1
a:
	return c
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto f
	}
	return -1
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.G34
	if e == n {
		goto b
	}
	o = m.G12
	if e != o {
		goto g
	}
	if l0 != l1 {
		goto b
	}
	return 1
g:
	p = m.G13
	if e != p {
		goto b
	}
	if l0 == l1 {
		return 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != q {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r != s {
		goto c
	}
	g = 1
	if f == g {
		c = g
		goto a
	}
	h = 16
	t = m.Env.Memcmp(m, l0+h, l1+h, f)
	a = m.M
	if t == 0 {
		c = g
		goto a
	}
c:
	return 0
f:
	u = m.G9
	if b == u {
		goto d
	}
	v = m.G10
	if b == v {
		goto d
	}
	w = m.G5
	if b != w {
		goto h
	}
d:
	x = m.G9
	d = base.B2i32(b == x)
i:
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
	goto a
h:
	y = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	d = y
	goto i
}
func Fn3075(m *base.Module) int32 {
	a := m.M
	var n, b, c, o, d, e, p, f, g, q, h, i, j, r, s, k int32
	var l int32
	var t, u int64
	n = m.G0
	b = n - 16
	m.G0 = b
	c = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	t = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	d = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	h = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	u = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = j
	if j == 0 {
		goto a
	}
	r = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = m.G1
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35]))) = k
	if k != 0 {
		l = 0
		goto b
	}
a:
	l = -1
b:
	m.G0 = b + 16
	return l
}
func Fn3160(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn3266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, r, s, g, h, t, b, u, v int32
	var w, x, y, d, i, j, c int32
	k = m.G5
	if l1 != k {
		goto e
	}
	l = m.G5
	if l0 != l {
		goto b
	}
	return 1
a:
	return c
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto f
	}
	return -1
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.G34
	if e == n {
		goto b
	}
	o = m.G12
	if e != o {
		goto g
	}
	if l0 != l1 {
		goto b
	}
	return 1
g:
	p = m.G13
	if e != p {
		goto b
	}
	if l0 == l1 {
		return 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != q {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r != s {
		goto c
	}
	g = 1
	if f == g {
		c = g
		goto a
	}
	h = 16
	t = m.Env.Memcmp(m, l0+h, l1+h, f)
	a = m.M
	if t == 0 {
		c = g
		goto a
	}
c:
	return 0
f:
	u = m.G9
	if b == u {
		goto d
	}
	v = m.G10
	if b == v {
		goto d
	}
	w = m.G5
	if b != w {
		goto h
	}
d:
	x = m.G9
	d = base.B2i32(b == x)
i:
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
	goto a
h:
	y = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	d = y
	goto i
}
func Fn3323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, d, l, n, o, b, p, q, c, e, g, h, i, r, s int32
	var t, u, v, f int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G12
	if j != k {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&1 == 0 {
		goto c
	}
	l = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	return l
b:
	return f
a:
	u = m.G5
	v = m.Env.PyNumber_Power(m, l0, l1, u)
	a = m.M
	f = v
	goto b
c:
	if d&2 != 0 {
		goto a
	}
	if 15 < uint32(d) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = n
e:
	if b < 0 {
		goto f
	}
	if 30 < uint32(b) {
		goto g
	}
	p = m.Env.PyLong_FromLong(m, int32(1)<<(uint(b)%32))
	a = m.M
	return p
d:
	o = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = o
	goto e
f:
	if b != -1 {
		goto a
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i == 0 {
		goto a
	}
	r = m.G18
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_GivenExceptionMatches(m, i, s)
	a = m.M
	if t != 0 {
		goto h
	}
	return 0
g:
	if !(63 < uint32(b)) {
		q = m.Env.PyLong_FromUnsignedLongLong(m, int64(1)<<(uint(base.I64_extend_i32_u(b))%64))
		a = m.M
		return q
	}
	c = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if c == 0 {
		return 0
	}
	e = m.Env.PyNumber_Lshift(m, c, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		f = e
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return e
h:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn3437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, d, p, e, f, q, r, g, h, s, i, t, j, u, k int32
	var v, w, l int32
	var n, b, x float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G34
	if c != o {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = p * (1 - d&3)
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 1073741823 {
		goto h
	}
	return l1
c:
	return l
d:
	l = 0
	goto c
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	s = m.G35
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if s != i {
		l = i
		goto c
	}
	t = m.G35
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto a
	}
	u = m.G35
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	if k != 0 {
		goto a
	}
	v = m.G35
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a:
	w = m.G1
	Fn3438(m, l0, l1, w+99493, l2)
	a = m.M
	goto d
b:
	x = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = m.Env.PyFloat_FromDouble(m, base.F64_add(b, x))
	a = m.M
	return r
g:
	b = base.F64_convert_i32_s(e)
	goto b
f:
	n = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		b = n
		goto b
	}
	q = m.Env.PyErr_Occurred(m)
	a = m.M
	if q == 0 {
		b = float64(-1)
		goto b
	}
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	return l1
}
func Fn3469(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn3475(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn3426(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn3484(m, c)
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
func Fn3491(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn3589(m *base.Module, l0 int32) int32 {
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
func Fn3690(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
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
	Fn3683(m, k)
	a = m.M
	Fn3683(m, j)
	a = m.M
	Fn3683(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn3899(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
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
	Fn3890(m, k)
	a = m.M
	Fn3890(m, j)
	a = m.M
	Fn3890(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn3954(m *base.Module, l0 int32) {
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
	if q != o+2065 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+870660+d<<2+996))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4059(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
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
	Fn4038(m, k)
	a = m.M
	Fn4038(m, j)
	a = m.M
	Fn4038(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn4144(m *base.Module, l0 int32) {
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
	if q != o+2145 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+871764+d<<2+3144))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4213(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn4238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, b, g, o, p, q, h, i, r, s, d, j, t, c, u int32
	var v, w, x, e, k, l int32
	_ = x
	f = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if o&4 == f {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+52))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	u = m.G1
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, u+100081, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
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
	r = m.Env.PyArg_ValidateKeywordArguments(m, l1)
	a = m.M
	if r == i {
		goto a
	}
	s = m.Env.PyDict_Next(m, l1, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = t
	goto b
}
func Fn4308(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn4259(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn4310(m, c)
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
func Fn4350(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4341(m, k)
	a = m.M
	Fn4341(m, j)
	a = m.M
	Fn4341(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn4402(m *base.Module, l0 int32) {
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
	if q != o+2301 {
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
	*(*int32)(unsafe.Add(a, uint32(j+875108+d<<2+552))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4471(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4460(m, k)
	a = m.M
	Fn4460(m, j)
	a = m.M
	Fn4460(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn4590(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn4709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, d, n, o, p, e, f, q, r, s, t, c, g, h, i int32
	var j, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	d = m.Env.PyDict_Size(m, l2)
	a = m.M
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&4 != 0 {
		goto b
	}
	p = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if p == 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = m.G59
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = Fn4667(m, t, b+12, -2147483647)
	a = m.M
	if c == f {
		goto c
	}
	Fn4708(m, c)
	a = m.M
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
	i = m.G1
	Fn4665(m, i+3969, 57, i+2120)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a:
	m.G0 = b + 16
	return 0
}
func Fn4714(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4712(m, k)
	a = m.M
	Fn4712(m, j)
	a = m.M
	Fn4712(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn4726(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4717(m, k)
	a = m.M
	Fn4717(m, j)
	a = m.M
	Fn4717(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn4798(m *base.Module, l0 int32) {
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
	if q != o+2511 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+878964+d<<2+560))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn4870(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4858(m, k)
	a = m.M
	Fn4858(m, j)
	a = m.M
	Fn4858(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn4884(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn5015(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn5014(m, c)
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
func Fn4898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn4899(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn4900(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn4901(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn4902(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn4974(m *base.Module, l0 int32) {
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
	if q != o+2590 {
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
	*(*int32)(unsafe.Add(a, uint32(j+879604+d<<2+936))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn5066(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51])))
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
	Fn5057(m, k)
	a = m.M
	Fn5057(m, j)
	a = m.M
	Fn5057(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn5188(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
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
	Fn5180(m, k)
	a = m.M
	Fn5180(m, j)
	a = m.M
	Fn5180(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn5298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn5412(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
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
	Fn5398(m, k)
	a = m.M
	Fn5398(m, j)
	a = m.M
	Fn5398(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn5420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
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
	y = m.G11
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
	s = m.G21
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G11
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
func Fn5431(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn5572(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn5595(m, c)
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
func Fn5478(m *base.Module, l0 int32) {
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
	if q != o+2895 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883476+d<<2+2724))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5490(m *base.Module, l0 int32) {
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
	if q != o+2899 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883476+d<<2+2796))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5495(m *base.Module, l0 int32) {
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
	if q != o+2901 {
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
	*(*int32)(unsafe.Add(a, uint32(j+883476+d<<2+2832))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn5709(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5702(m, k)
	a = m.M
	Fn5702(m, j)
	a = m.M
	Fn5702(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn5779(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5770(m, k)
	a = m.M
	Fn5770(m, j)
	a = m.M
	Fn5770(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn5912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn5943(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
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
	Fn5937(m, k)
	a = m.M
	Fn5937(m, j)
	a = m.M
	Fn5937(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn6027(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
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
	Fn6015(m, k)
	a = m.M
	Fn6015(m, j)
	a = m.M
	Fn6015(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn6101(m *base.Module, l0 int32) {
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
	if q != o+3255 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+888628+d<<2+736))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn6191(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6180(m, k)
	a = m.M
	Fn6180(m, j)
	a = m.M
	Fn6180(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn6335(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6323(m, k)
	a = m.M
	Fn6323(m, j)
	a = m.M
	Fn6323(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn6401(m *base.Module, l0 int32) {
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
	if q != o+3428 {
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
	*(*int32)(unsafe.Add(a, uint32(j+890484+d<<2+936))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6406(m *base.Module, l0 int32) {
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
	if q != o+3430 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+890484+d<<2+972))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn6491(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6481(m, k)
	a = m.M
	Fn6481(m, j)
	a = m.M
	Fn6481(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn6608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn6637(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6621(m, k)
	a = m.M
	Fn6621(m, j)
	a = m.M
	Fn6621(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn6808(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn6824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, f, p, q, r, g, s, t, e, u, v, d, h int32
	var i, j, b, w, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
	} else {
		o = m.G5
		if l2 == o {
			g = 0
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
			s = m.G1
			t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
			e = 226
			u = m.G6
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			d = Fn6647(m, v, c+12, -2147483647)
			a = m.M
			if d == g {
				b = e
			} else {
				h = 0
				Fn6682(m, d, h, h)
				a = m.M
				i = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < i {
					b = e
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = j
					if j != 0 {
						b = e
					} else {
						m.Env.X_Py_Dealloc(m, d)
						a = m.M
						b = e
					}
				}
			}
		} else {
			f = 225
			if l2 == 0 {
				b = f
			} else {
				p = m.G1
				q = m.G15
				r = *(*int32)(unsafe.Add(a, uint32(q)))
				m.Env.PyErr_SetString(m, r, p+54604)
				a = m.M
				b = f
			}
		}
		w = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if w == 0 {
		} else {
			k = m.G1
			Fn6791(m)
			a = m.M
			Fn6649(m, k+61679, b, k+1841)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6660(m, l0)
		a = m.M
	}
	m.G0 = c + 16
	return 0
}
func Fn6837(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6829(m, k)
	a = m.M
	Fn6829(m, j)
	a = m.M
	Fn6829(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn6894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6952(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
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
	Fn6944(m, k)
	a = m.M
	Fn6944(m, j)
	a = m.M
	Fn6944(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn7082(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7063(m, k)
	a = m.M
	Fn7063(m, j)
	a = m.M
	Fn7063(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn7120(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn7121(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn7122(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn7123(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 8 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+894756+f<<2)+1636))
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7210(m *base.Module, l0 int32) {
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
	if q != o+3859 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+894756+d<<2+1780))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, g, p, q, r, f, s, t, e, u, v, d, h int32
	var i, j, b, w, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
	} else {
		o = m.G5
		if l2 == o {
			f = 0
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
			s = m.G1
			t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
			e = 208
			u = m.G6
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			d = Fn7097(m, v, c+12, -2147483647, f)
			a = m.M
			if d == f {
				b = e
			} else {
				h = 0
				Fn7136(m, d, h, h)
				a = m.M
				i = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < i {
					b = e
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = j
					if j != 0 {
						b = e
					} else {
						m.Env.X_Py_Dealloc(m, d)
						a = m.M
						b = e
					}
				}
			}
		} else {
			g = 207
			if l2 == 0 {
				b = g
			} else {
				p = m.G1
				q = m.G15
				r = *(*int32)(unsafe.Add(a, uint32(q)))
				m.Env.PyErr_SetString(m, r, p+54604)
				a = m.M
				b = g
			}
		}
		w = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if w == 0 {
		} else {
			Fn7306(m, 0)
			a = m.M
			k = m.G1
			Fn7086(m, k+46454, b, k+964)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn7114(m, l0)
		a = m.M
	}
	m.G0 = c + 16
	return 0
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn7308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, g, p, q, r, f, s, t, e, u, v, d, h int32
	var i, j, b, w, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
	} else {
		o = m.G5
		if l2 == o {
			f = 0
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
			s = m.G1
			t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
			e = 212
			u = m.G6
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			d = Fn7097(m, v, c+12, -2147483647, f)
			a = m.M
			if d == f {
				b = e
			} else {
				h = 0
				Fn7136(m, d, h, h)
				a = m.M
				i = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < i {
					b = e
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = j
					if j != 0 {
						b = e
					} else {
						m.Env.X_Py_Dealloc(m, d)
						a = m.M
						b = e
					}
				}
			}
		} else {
			g = 211
			if l2 == 0 {
				b = g
			} else {
				p = m.G1
				q = m.G15
				r = *(*int32)(unsafe.Add(a, uint32(q)))
				m.Env.PyErr_SetString(m, r, p+54604)
				a = m.M
				b = g
			}
		}
		w = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if w == 0 {
		} else {
			Fn7306(m, 0)
			a = m.M
			k = m.G1
			Fn7086(m, k+61421, b, k+964)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn7114(m, l0)
		a = m.M
	}
	m.G0 = c + 16
	return 0
}
func Fn7324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, r, s, g, h, t, b, u, v int32
	var w, x, y, d, i, j, c int32
	k = m.G5
	if l1 != k {
		goto e
	}
	l = m.G5
	if l0 != l {
		goto b
	}
	return 1
a:
	return c
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto f
	}
	return -1
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.G34
	if e == n {
		goto b
	}
	o = m.G12
	if e != o {
		goto g
	}
	if l0 != l1 {
		goto b
	}
	return 1
g:
	p = m.G13
	if e != p {
		goto b
	}
	if l0 == l1 {
		return 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != q {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r != s {
		goto c
	}
	g = 1
	if f == g {
		c = g
		goto a
	}
	h = 16
	t = m.Env.Memcmp(m, l0+h, l1+h, f)
	a = m.M
	if t == 0 {
		c = g
		goto a
	}
c:
	return 0
f:
	u = m.G9
	if b == u {
		goto d
	}
	v = m.G10
	if b == v {
		goto d
	}
	w = m.G5
	if b != w {
		goto h
	}
d:
	x = m.G9
	d = base.B2i32(b == x)
i:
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
	goto a
h:
	y = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	d = y
	goto i
}
func Fn7362(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[78])))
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
	Fn7336(m, k)
	a = m.M
	Fn7336(m, j)
	a = m.M
	Fn7336(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn7382(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn7592(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn7622(m, c)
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
func Fn7392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn7393(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn7394(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn7395(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn7396(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn7491(m *base.Module, l0 int32) {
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
	if q != o+4038 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+897476+d<<2+2512))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7544(m *base.Module, l0 int32) int32 {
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
func Fn7598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, d, p, e, f, q, r, g, h, s, i, t, j, u, k int32
	var v, w, l int32
	var n, b, x float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G34
	if c != o {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = p * (1 - d&3)
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 1073741823 {
		goto h
	}
	return l1
c:
	return l
d:
	l = 0
	goto c
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	s = m.G35
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if s != i {
		l = i
		goto c
	}
	t = m.G35
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto a
	}
	u = m.G35
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	if k != 0 {
		goto a
	}
	v = m.G35
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a:
	w = m.G1
	Fn7603(m, l0, l1, w+99493, l2)
	a = m.M
	goto d
b:
	x = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = m.Env.PyFloat_FromDouble(m, base.F64_add(b, x))
	a = m.M
	return r
g:
	b = base.F64_convert_i32_s(e)
	goto b
f:
	n = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		b = n
		goto b
	}
	q = m.Env.PyErr_Occurred(m)
	a = m.M
	if q == 0 {
		b = float64(-1)
		goto b
	}
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	return l1
}
func Fn7611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn7670(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn7688(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn7736(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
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
	Fn7707(m, k)
	a = m.M
	Fn7707(m, j)
	a = m.M
	Fn7707(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn7754(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn7967(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8042(m, c)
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
func Fn7842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7887(m *base.Module, l0 int32) {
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
	if q != o+4279 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+901156+d<<2+3044))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G11
	if e == p {
		goto c
	}
	h = m.G33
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
	r = m.G32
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
	t = m.G31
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
func Fn8086(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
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
	Fn8075(m, k)
	a = m.M
	Fn8075(m, j)
	a = m.M
	Fn8075(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn8250(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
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
	Fn8243(m, k)
	a = m.M
	Fn8243(m, j)
	a = m.M
	Fn8243(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn8305(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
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
	Fn8302(m, k)
	a = m.M
	Fn8302(m, j)
	a = m.M
	Fn8302(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn8307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, l, c, d, n, e, o, p, q, r, f, s, t, u int32
	var v, g, w, x, h, y, z, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G20
	if b == j {
		goto d
	}
	k = m.G20
	l = m.Env.PyType_IsSubtype(m, b, k)
	a = m.M
	if l == 0 {
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d&8 == 0 {
		goto a
	}
	if d&32 != 0 {
		e = 0
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = m.G1
	r = m.Env.Py_EnterRecursiveCall(m, q+10430)
	a = m.M
	if r == 0 {
		goto f
	}
	return 0
b:
	return i
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if w&8 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if h == 0 {
		goto c
	}
	y = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, -2147483647, 0)
	a = m.M
	return y
f:
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, e, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f != 0 {
		i = f
		goto b
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		return 0
	}
	t = m.G1
	u = m.G19
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+41256)
	a = m.M
	return 0
c:
	z = m.Env.PyObject_VectorcallDict(m, l0, l1, int32(-2147483647), int32(0))
	a = m.M
	i = z
	goto b
}
func Fn8342(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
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
	Fn8319(m, k)
	a = m.M
	Fn8319(m, j)
	a = m.M
	Fn8319(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn8371(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn8372(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn8373(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn8374(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn8451(m *base.Module, l0 int32) {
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
	if q != o+4618 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+906820+d<<2+1156))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8456(m *base.Module, l0 int32) {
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
	if q != o+4620 {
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
	*(*int32)(unsafe.Add(a, uint32(j+906820+d<<2+1192))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8481(m *base.Module, l0 int32) {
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
	if q != o+4630 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+906820+d<<2+1372))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8486(m *base.Module, l0 int32) {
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
	if q != o+4632 {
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
	*(*int32)(unsafe.Add(a, uint32(j+906820+d<<2+1408))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8501(m *base.Module, l0 int32) {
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
	if q != o+4638 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+906820+d<<2+1516))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn8611(m *base.Module) int32 {
	a := m.M
	var o, b, c, p, d, e, q, f, g, h, r, i, s, t, j, k int32
	var u, l, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	c = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	d = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	f = m.G5
	g = m.Env.PySlice_New(m, f, q, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	i = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98]))) = i
	if i == 0 {
		goto a
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = m.G1
	j = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	l = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 16
	return n
}
func Fn8647(m *base.Module, l0 int32) {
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
	if q != o+4804 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+909124+d<<2+1048))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8653(m *base.Module, l0 int32) {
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
	if q != o+4806 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+909124+d<<2+1084))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8706(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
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
	Fn8607(m, k)
	a = m.M
	Fn8607(m, j)
	a = m.M
	Fn8607(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn8742(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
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
	Fn8738(m, k)
	a = m.M
	Fn8738(m, j)
	a = m.M
	Fn8738(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn8754(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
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
	Fn8745(m, k)
	a = m.M
	Fn8745(m, j)
	a = m.M
	Fn8745(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn8766(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, d, e, n, o, f, p, g, q, r, s, h, t, u, c int32
	var v, i, w, x, j, k int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = o
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	p = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g {
		goto c
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = g + 1
c:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = m.G9
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < h {
		goto d
	}
	t = m.G9
	*(*int32)(unsafe.Add(a, uint32(t))) = h + 1
d:
	u = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	v = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i {
		goto e
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = i + 1
e:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	return c
a:
	Fn8745(m, b)
	a = m.M
	j = 0
	Fn8745(m, j)
	a = m.M
	k = m.G1
	Fn8768(m, k+77426, 488, k+2674)
	a = m.M
	return j
}
func Fn8767(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, d, e, n, o, f, p, g, q, r, s, h, t, u, c int32
	var v, i, w, x, j, k int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = o
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	p = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g {
		goto c
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = g + 1
c:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = m.G9
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < h {
		goto d
	}
	t = m.G9
	*(*int32)(unsafe.Add(a, uint32(t))) = h + 1
d:
	u = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	v = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i {
		goto e
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = i + 1
e:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	return c
a:
	Fn8745(m, b)
	a = m.M
	j = 0
	Fn8745(m, j)
	a = m.M
	k = m.G1
	Fn8768(m, k+77426, 500, k+2674)
	a = m.M
	return j
}
func Fn8778(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn8761(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8838(m, c)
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
func Fn8822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, b, g, o, p, q, h, i, r, s, d, j, t, c, u int32
	var v, w, x, e, k, l int32
	_ = x
	f = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if o&4 == f {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+52))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	u = m.G1
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, u+100081, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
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
	r = m.Env.PyArg_ValidateKeywordArguments(m, l1)
	a = m.M
	if r == i {
		goto a
	}
	s = m.Env.PyDict_Next(m, l1, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = t
	goto b
}
func Fn8908(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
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
	Fn8892(m, k)
	a = m.M
	Fn8892(m, j)
	a = m.M
	Fn8892(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn9048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, b, g, o, p, q, h, i, r, s, d, j, t, c, u int32
	var v, w, x, e, k, l int32
	_ = x
	f = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if o&4 == f {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+52))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	u = m.G1
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, u+100081, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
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
	r = m.Env.PyArg_ValidateKeywordArguments(m, l1)
	a = m.M
	if r == i {
		goto a
	}
	s = m.Env.PyDict_Next(m, l1, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = t
	goto b
}
func Fn9222(m *base.Module, l0 int32) {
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
	if q != o+5116 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914932+d<<2+900))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9268(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn9271(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9270(m, c)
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
func Fn9300(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn9305(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn9340(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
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
	Fn9327(m, k)
	a = m.M
	Fn9327(m, j)
	a = m.M
	Fn9327(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn9397(m *base.Module, l0 int32) int32 {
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
func Fn9449(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn9455(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9454(m, c)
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
func Fn9503(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn9619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G11
	if e == p {
		goto c
	}
	h = m.G33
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
	r = m.G32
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
	t = m.G31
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
func Fn9700(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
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
	Fn9688(m, k)
	a = m.M
	Fn9688(m, j)
	a = m.M
	Fn9688(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn9719(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn9837(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9836(m, c)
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
func Fn9815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn9864(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9856(m, k)
	a = m.M
	Fn9856(m, j)
	a = m.M
	Fn9856(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn9869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G11
	if e == p {
		goto c
	}
	h = m.G33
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
	r = m.G32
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
	t = m.G31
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
func Fn9929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, e, s, c, g, h, t, u, v, i, b, j, k, l, w int32
	var x, d, n, o, p, q int32
	f = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	e = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, r, e, s)
	a = m.M
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	b = c
a:
	j = m.Env.PyObject_IsInstance(m, l1, b)
	a = m.M
	if j == -1 {
		o = b
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	w = m.G10
	x = m.G9
	if j != 0 {
		goto f
	}
	d = w
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		q = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	return d
d:
	return q
b:
	Fn9856(m, o)
	a = m.M
	p = m.G1
	Fn9875(m, p+64009, 542, p+1042)
	a = m.M
	q = 0
	goto d
e:
	h = m.Env.PyErr_Occurred(m)
	a = m.M
	if h == 0 {
		goto h
	}
	t = m.G18
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_GivenExceptionMatches(m, h, u)
	a = m.M
	if v == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h:
	i = Fn9877(m, e)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
i:
	o = 0
	goto b
f:
	d = x
	goto g
}
func Fn9930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, e, s, c, g, h, t, u, v, i, b, j, k, l, w int32
	var x, d, n, o, p, q int32
	f = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	e = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, r, e, s)
	a = m.M
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	b = c
a:
	j = m.Env.PyObject_IsInstance(m, l1, b)
	a = m.M
	if j == -1 {
		o = b
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	w = m.G10
	x = m.G9
	if j != 0 {
		goto f
	}
	d = w
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		q = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	return d
d:
	return q
b:
	Fn9856(m, o)
	a = m.M
	p = m.G1
	Fn9875(m, p+64009, 548, p+1042)
	a = m.M
	q = 0
	goto d
e:
	h = m.Env.PyErr_Occurred(m)
	a = m.M
	if h == 0 {
		goto h
	}
	t = m.G18
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_GivenExceptionMatches(m, h, u)
	a = m.M
	if v == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h:
	i = Fn9877(m, e)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
i:
	o = 0
	goto b
f:
	d = x
	goto g
}
func Fn9953(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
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
	Fn9935(m, k)
	a = m.M
	Fn9935(m, j)
	a = m.M
	Fn9935(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn10027(m *base.Module, l0 int32) {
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
	if q != o+5537 {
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
	*(*int32)(unsafe.Add(a, uint32(j+922708+d<<2+2904))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10038(m *base.Module, l0 int32) {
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
	if q != o+5541 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+922708+d<<2+2976))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10049(m *base.Module, l0 int32) {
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
	if q != o+5545 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+922708+d<<2+3048))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10065(m *base.Module, l0 int32) {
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
	if q != o+5551 {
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
	*(*int32)(unsafe.Add(a, uint32(j+922708+d<<2+3156))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn10116(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16818
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, k+100081, b)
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
func Fn10137(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn10203(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn10127(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10207(m, c)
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
func Fn10219(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G12
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn10220(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+64093)
	a = m.M
	return -1
f:
	A = Fn10219(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn10265(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10253(m, k)
	a = m.M
	Fn10253(m, j)
	a = m.M
	Fn10253(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn10331(m *base.Module, l0 int32) {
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
	if q != o+5722 {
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
	*(*int32)(unsafe.Add(a, uint32(j+925972+d<<2+2592))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10341(m *base.Module, l0 int32) {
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
	if q != o+5726 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+925972+d<<2+2664))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10383(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn10408(m, l0, f)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10382(m, c)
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
func Fn10398(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn10477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn10505(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn10527(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10520(m, k)
	a = m.M
	Fn10520(m, j)
	a = m.M
	Fn10520(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn10612(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10594(m, k)
	a = m.M
	Fn10594(m, j)
	a = m.M
	Fn10594(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn10619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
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
	y = m.G11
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
	s = m.G21
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G11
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
func Fn10679(m *base.Module, l0 int32) {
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
	if q != o+5888 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+929236+d<<2+1608))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10777(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn10780(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10779(m, c)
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
func Fn10888(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10863(m, k)
	a = m.M
	Fn10863(m, j)
	a = m.M
	Fn10863(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn10896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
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
	y = m.G11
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
	s = m.G21
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G11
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
func Fn11056(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn11075(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G24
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
	B = m.G25
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+31584, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn11074(m, c)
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
func Fn11060(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn11066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, i, u, c, e, j, k, l, n, o, b, p, f, g, h int32
	var v, w, q, r, x, y, z, A, d, B, C int32
	s = m.G5
	if l0 != s {
		goto c
	}
	t = m.G5
	if l1 != t {
		goto b
	}
	return 1
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(B-C == 0)
a:
	return d
b:
	z = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	A = Fn11058(m, z)
	a = m.M
	d = A
	goto a
c:
	if l0 == l1 {
		d = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = m.G12
	if i != u {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != e {
		goto f
	}
	b = int32(uint32(c) >> 3)
g:
	if b == 0 {
		d = 1
		goto a
	}
	if b == 1 {
		goto d
	}
	p = b<<2 + 8
	f = l0 + p
	g = l1 + p
	h = b
h:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	q = v - w
	if uint32(h) < 2 {
		goto i
	}
	r = -4
	if q == 0 {
		f = f + r
		g = g + r
		h = h + -1
		goto h
	}
i:
	return base.B2i32(q == 0)
e:
	x = m.G34
	if i != x {
		goto b
	}
	y = Fn11069(m, l0, l1)
	a = m.M
	return y
f:
	j = 3
	k = c & j
	if k != e&j {
		return 0
	}
	l = 0
	n = 3
	o = int32(uint32(c) >> (uint(n) % 32))
	if base.B2i32(o-int32(uint32(e)>>(uint(n)%32)) != l)&base.B2i32(k != 1) != 0 {
		d = l
		goto a
	}
	b = o
	goto g
}
func Fn11087(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn11092(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d float64
	var f, i, n, g, j, h, a, o, p, q, r, s, e, k, l, b int32
	d = *(*float64)(unsafe.Add(c, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if 15 < uint32(f) {
		goto c
	}
	i = 1
	n = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if base.F64_ne(d, base.F64_convert_i32_s(n*(i-f&3))) != 0 {
		b = i
		goto a
	}
	return 0
a:
	return b
c:
	g = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		b = g
		goto a
	}
	j = f & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto d
	}
	h = 1
	if uint32(h) < uint32(j) {
		b = h
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = h
		goto a
	}
e:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	c = m.M
	if a != 0 {
		goto f
	}
	return -1
d:
	if j == 0 {
		b = g
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = g
		goto a
	}
	goto e
f:
	o = m.G9
	if a == o {
		goto b
	}
	p = m.G10
	if a == p {
		goto b
	}
	q = m.G5
	if a != q {
		goto g
	}
b:
	r = m.G9
	e = base.B2i32(a == r)
h:
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(c, uint32(a))) = l
	if l != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	c = m.M
	b = e
	goto a
g:
	s = m.Env.PyObject_IsTrue(m, a)
	c = m.M
	e = s
	goto h
}
func Fn11096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, k, w, c, e, l, n, o, p, q, b, r, s, f, g int32
	var h, x, y, i, t, z, A, B, C, d, D, E, j int32
	u = m.G5
	if l0 != u {
		goto d
	}
	v = m.G5
	if l1 != v {
		goto c
	}
	return 0
b:
	return base.B2i32(j != 0)
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = D - E
	goto b
a:
	return d
c:
	B = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	C = Fn11058(m, B)
	a = m.M
	d = C
	goto a
d:
	if l0 == l1 {
		d = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G12
	if k != w {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != e {
		goto g
	}
	b = int32(uint32(c) >> 3)
h:
	r = 0
	if b == r {
		d = r
		goto a
	}
	if b == 1 {
		goto e
	}
	s = b<<2 + 8
	f = l0 + s
	g = l1 + s
	h = b
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	i = x - y
	if uint32(h) < 2 {
		j = i
		goto b
	}
	t = -4
	if i == 0 {
		f = f + t
		g = g + t
		h = h + -1
		goto i
	}
	j = i
	goto b
f:
	z = m.G34
	if k != z {
		goto c
	}
	A = Fn11092(m, l0, l1)
	a = m.M
	return A
g:
	l = 3
	n = c & l
	if n != e&l {
		return 1
	}
	o = 1
	p = 3
	q = int32(uint32(c) >> (uint(p) % 32))
	if base.B2i32(q-int32(uint32(e)>>(uint(p)%32)) != 0)&base.B2i32(n != o) != 0 {
		d = o
		goto a
	}
	b = q
	goto h
}
func Fn11122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, b, e, f, g, p, q, r, s, t, h, c, u, v, i int32
	var w, x, y, j, z, k, A int32
	var B, C, l, d int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = m.G12
	if n != o {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		k = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
	return l0
d:
	A = m.Env.PyLong_FromLong(m, int32(uint32(c)>>(uint(l2)%32)))
	a = m.M
	return A
a:
	return k
b:
	x = m.G82
	y = m.G83
	if l3 != 0 {
		goto e
	}
	j = x
f:
	z = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	k = z
	goto a
c:
	f = b & 2
	g = int32(uint32(b) >> 3)
	if g == 1 {
		goto g
	}
	if g != 2 {
		goto h
	}
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	l = B<<30 | C
	if f != 0 {
		goto i
	}
	d = l
j:
	if !(d < 0) {
		p = m.Env.PyLong_FromLongLong(m, int64(uint64(d)>>(uint(base.I64_extend_i32_u(l2))%64)))
		a = m.M
		return p
	}
k:
	u = m.G82
	v = m.G83
	if l3 != 0 {
		goto l
	}
	i = u
m:
	w = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return w
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto n
	}
	c = h
o:
	if 0 <= c {
		goto d
	}
	goto k
h:
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return t
i:
	d = 0 - l
	goto j
n:
	c = 0 - h
	goto o
l:
	i = v
	goto m
e:
	j = y
	goto f
}
func Fn11160(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn11190(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn11263(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn11279(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11269(m, k)
	a = m.M
	Fn11269(m, j)
	a = m.M
	Fn11269(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn11330(m *base.Module, l0 int32) {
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
	if q != o+6277 {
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
	*(*int32)(unsafe.Add(a, uint32(j+936740+d<<2+1484))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11459(m *base.Module, l0 int32) {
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
	if q != o+6381 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+938372+d<<2+304))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11572(m *base.Module, l0 int32) {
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
	if q != o+6424 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+938756+d<<2+608))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, q, d, e, f, g, h, i, j, k, l, n, o, p int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		c = l1 << 2
		if c == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)+12))
			base.MemoryCopy(m, q, l0, c)
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
		}
		if l1 == 1 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
			}
			if l1 == 2 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				i = *(*int32)(unsafe.Add(a, uint32(h)))
				if 1073741823 < i {
				} else {
					*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
				}
				if l1 == 3 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					k = *(*int32)(unsafe.Add(a, uint32(j)))
					if 1073741823 < k {
					} else {
						*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
					}
					if l1 == 4 {
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						n = *(*int32)(unsafe.Add(a, uint32(l)))
						if 1073741823 < n {
						} else {
							*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
						}
						if l1 == 5 {
						} else {
							o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							p = *(*int32)(unsafe.Add(a, uint32(o)))
							if 1073741823 < p {
							} else {
								*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn11636(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11629(m, k)
	a = m.M
	Fn11629(m, j)
	a = m.M
	Fn11629(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+91830, c)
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
func Fn11820(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G9
	if a == n {
		goto c
	}
	o = m.G10
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G9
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
func Fn11829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, r, s, g, h, t, b, u, v int32
	var w, x, y, d, i, j, c int32
	k = m.G5
	if l1 != k {
		goto e
	}
	l = m.G5
	if l0 != l {
		goto b
	}
	return 1
a:
	return c
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto f
	}
	return -1
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.G34
	if e == n {
		goto b
	}
	o = m.G12
	if e != o {
		goto g
	}
	if l0 != l1 {
		goto b
	}
	return 1
g:
	p = m.G13
	if e != p {
		goto b
	}
	if l0 == l1 {
		return 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != q {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r != s {
		goto c
	}
	g = 1
	if f == g {
		c = g
		goto a
	}
	h = 16
	t = m.Env.Memcmp(m, l0+h, l1+h, f)
	a = m.M
	if t == 0 {
		c = g
		goto a
	}
c:
	return 0
f:
	u = m.G9
	if b == u {
		goto d
	}
	v = m.G10
	if b == v {
		goto d
	}
	w = m.G5
	if b != w {
		goto h
	}
d:
	x = m.G9
	d = base.B2i32(b == x)
i:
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
	goto a
h:
	y = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	d = y
	goto i
}
func Fn11906(m *base.Module, l0 int32) {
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
	if q != o+6598 {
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
	*(*int32)(unsafe.Add(a, uint32(j+940628+d<<2+776))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
