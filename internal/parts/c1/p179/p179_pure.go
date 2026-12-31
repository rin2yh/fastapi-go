//go:build !arm64 && !amd64

package p179

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p178"
	"unsafe"
)

func Fn259(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn278(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn281(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn276(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+711712, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn412(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn473(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d int32
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if f == c {
		k = m.G5
		l = Fn299(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G34
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+58629)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+713328, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn610(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn622(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn644(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+715152, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn740(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn769(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn783(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+721824, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1190(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1199(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+723280, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn1273(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn1274(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1325(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1334(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+725184, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1461(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1469(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+726400, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1536(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1543(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+727680, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1609(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1633(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn1634(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn1568(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn1654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1657(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1665(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+729088, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn1727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn1750(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn1794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+730336, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1838(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1844(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+731216, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1905(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1917(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1939(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn1982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+733216, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2011(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn2012(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn1906(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn2062(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2074(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2095(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+735616, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2176(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, e, f, g, h, n, b, d, i, j, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if l&1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(uint32(e) >> 3)
	switch f {
	case 0:
		c = f
		goto a
	case 1:
		goto c
	default:
	}
	n = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	return n
a:
	return c
b:
	b = m.Env.PyNumber_Index(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	return -1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e&2 != 0 {
		goto e
	}
	h = g
f:
	return h
e:
	h = 0 - g
	goto f
d:
	d = Fn2190(m, b)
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
	goto a
}
func Fn2184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, d, e, f, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		d = m.Env.PyObject_VectorcallMethod(m, i, b+8, int32(-2147483646), int32(0))
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
			c = d
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
				c = d
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
				c = d
			}
		}
	} else {
		c = 0
	}
	m.G0 = b + 16
	return c
}
func Fn2206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn2205(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn2218(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn2219(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn2063(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn2263(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2273(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+738688, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+740864, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2582(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2594(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn2675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+744384, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2695(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn2701(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn2583(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn2713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn2704(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn2804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, d, e, f, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		d = m.Env.PyObject_VectorcallMethod(m, i, b+8, int32(-2147483646), int32(0))
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
			c = d
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
				c = d
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
				c = d
			}
		}
	} else {
		c = 0
	}
	m.G0 = b + 16
	return c
}
func Fn2836(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2847(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+746160, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2917(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2928(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+748000, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3058(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3064(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+750272, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3224(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3233(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+753392, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn3367(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3392(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3399(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+756128, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn3505(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3542(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3555(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+758768, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3717(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3725(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+759952, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3791(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3814(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn3824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn3846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn3848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+764496, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4044(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4054(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn4064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+767104, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4162(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4170(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4236(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4245(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4246(m, l0, a, 1)
	return b
}
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+770016, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn4313(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4334(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4346(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn4356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+772496, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4490(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4500(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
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
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+774544, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4602(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d int32
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if f == c {
		k = m.G5
		l = Fn4515(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G34
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+58629)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn4654(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4666(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l2 != 0 {
		goto b
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68813)
		a = m.M
		return
	}
b:
	if l1 == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	if i != j {
		goto c
	}
	k = m.G63
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetNone(m, l)
	a = m.M
	return
a:
	return
c:
	n = m.G15
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.Env.PyErr_SetNone(m, o)
	a = m.M
	goto a
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4730(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn4803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn4900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+783920, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn4921(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4937(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, c, d, j, k, l, n, e, f, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	j = m.G1
	k = Fn4938(m, j+948428)
	a = m.M
	if k < d {
		g = d
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	o = Fn4655(m, e, b+12, -2147483647, f)
	a = m.M
	g = o
b:
	m.G0 = b + 16
	return g
}
func Fn5070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn5080(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn5073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5077(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5086(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5081(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+785472, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn5206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+787616, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5298(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5309(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn5328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+788592, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5369(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5371(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn5424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+790544, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+791920, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn5609(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5603(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5615(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn5634(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+793504, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5715(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5723(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn5744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn5798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+795824, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5851(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d int32
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if f == c {
		k = m.G5
		l = Fn5736(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G34
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+58629)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn5874(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5889(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+797408, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5963(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5984(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5970(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn6019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn6034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+799424, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6095(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6108(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn6113(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn6114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn6144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+800976, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6228(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6258(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn6295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l2 != 0 {
		goto b
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68813)
		a = m.M
		return
	}
b:
	if l1 == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	if i != j {
		goto c
	}
	k = m.G63
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetNone(m, l)
	a = m.M
	return
a:
	return
c:
	n = m.G15
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.Env.PyErr_SetNone(m, o)
	a = m.M
	goto a
}
func Fn6297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6328(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn6403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn6507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn6557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn6624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn6663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn6678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+818480, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn6732(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn6830(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, c, d, j, k, l, n, e, f, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	j = m.G1
	k = Fn6831(m, j+964088)
	a = m.M
	if k < d {
		g = d
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	o = Fn6235(m, e, b+12, -2147483647, f)
	a = m.M
	g = o
b:
	m.G0 = b + 16
	return g
}
func Fn6951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn6952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn6953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G26
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G26
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if 0 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn6954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn7001(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7011(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn7022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn7042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+823232, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7149(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7158(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn7189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+825856, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7306(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7319(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn7325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn7345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+828448, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7451(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7459(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn7490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+830288, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+831136, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7606(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7618(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7627(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+832032, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7696(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7705(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn7726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+833776, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn7799(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn7822(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7833(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn7867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7869(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+837376, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn7982(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8018(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8022(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8039(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8044(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn8085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+838832, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8158(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8169(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn8179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn8313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn8318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn8352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn8367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+846144, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn8380(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8497(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8505(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn8522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn8571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+848288, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8598(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d int32
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if f == c {
		k = m.G5
		l = Fn8514(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G34
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+58629)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn8622(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8634(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn8661(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn8735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+851360, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn8751(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8899(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8912(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn8921(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn8939(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn9056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+857024, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9113(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, e, f, g, h, n, b, d, i, j, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if l&1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(uint32(e) >> 3)
	switch f {
	case 0:
		c = f
		goto a
	case 1:
		goto c
	default:
	}
	n = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	return n
a:
	return c
b:
	b = m.Env.PyNumber_Index(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	return -1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e&2 != 0 {
		goto e
	}
	h = g
f:
	return h
e:
	h = 0 - g
	goto f
d:
	d = Fn9111(m, b)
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
	goto a
}
func Fn9127(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, e, h, i, j, k, l, f int32
	_ = l
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if d == 0 {
		goto a
	}
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e != 0 {
		f = e
		goto b
	}
	Fn9125(m)
	a = m.M
c:
	f = 0
b:
	m.G0 = b + 16
	return f
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+38654, b)
	a = m.M
	goto c
}
func Fn9175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn9176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn9177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G26
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G26
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if -1 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn9178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn9250(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9265(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn9284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+862576, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn9418(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9472(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn9473(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn9251(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn9502(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9517(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn9522(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+863984, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn9604(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9595(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9607(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn9625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+865696, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9691(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn9692(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn9597(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn9752(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9766(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn9767(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn9792(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+994852+f<<2)+812))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn9816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+994852+f<<2)+848))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn9836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+867936, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9896(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9904(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+868928, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9961(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9965(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9971(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9989(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9997(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+869968, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10063(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10085(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn10080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn10093(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn10100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn10111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn10163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+873232, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10353(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10356(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn10387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+876272, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10530(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10540(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn10541(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn10542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+877424, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10611(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10616(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+878256, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn10687(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn10674(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10689(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+879296, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10788(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10801(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn10806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn10819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn10873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn10884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn10900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn10922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn10943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn10964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+886608, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11009(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, c, d, j, k, l, e, f, n, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	j = Fn11010(m)
	a = m.M
	if j < d {
		g = d
		goto b
	}
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	e = l
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = Fn10786(m, e, b+12, -2147483647, f)
	a = m.M
	g = n
b:
	m.G0 = b + 16
	return g
}
func Fn11015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G26
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 0 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn11018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11152(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11164(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn11189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+888400, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn11246(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11256(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn11282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+889568, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+890992, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn11416(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11425(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+892544, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn11535(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn11586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+894816, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn11618(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn11644(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11653(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+895952, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11725(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11735(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn11750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+896992, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G26
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 0 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn11773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G26
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G26
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if 0 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn11782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11805(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11807(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11846(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11858(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
			if b == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			}
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn11863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn11876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn11921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn12018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn12033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+905072, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn12051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn12049(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn12146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G26
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 0 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn12149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G26
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 1 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn12195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G26
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G26
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if -1 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn12199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12316(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12321(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn12355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+906352, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn12362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn12369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn12398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn12419(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn12403(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12421(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn12456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn12471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+907936, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn12521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn12530(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn12525(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12532(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12531(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn12557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn12572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+909200, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn12607(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12608(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
