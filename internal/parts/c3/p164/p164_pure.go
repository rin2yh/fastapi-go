//go:build !arm64 && !amd64

package p164

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p163"
	"unsafe"
)

func Fn259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn314(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+834468+f<<2)+2132))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn385(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn640(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2212))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn640(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2248))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn640(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2284))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn640(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+837332+f<<2)+2320))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn640(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2428))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn640(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2464))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn640(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2500))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn640(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2536))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&62 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn1059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn996(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+840532+g<<2)+3704))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1397(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+844772+g<<2)+1512))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1585(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2724))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1585(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2760))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1585(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2832))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1585(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2868))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1585(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2904))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn1631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1585(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2940))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn1805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn1893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1858(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+849524+f<<2)+2416))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn1922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2107(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+852068+f<<2)+364))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2201(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+852516+f<<2)+624))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn2430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2425(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+854276+g<<2)+uint32(_consts[43])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn2454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	b = 0
a:
	return b
}
func Fn2863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2846(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+860340+g<<2)+3424))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn2893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3150(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a float64
	var d, f, g, h, e, i, j, k, b, l int32
	a = *(*float64)(unsafe.Add(c, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if 15 < uint32(d) {
		goto d
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	g = m.G9
	if base.F64_gt(a, base.F64_convert_i32_s(f*(1-d&3))) != 0 {
		b = g
		goto a
	}
b:
	l = m.G10
	return l
a:
	return b
d:
	if uint64(base.I64_reinterpret_f64(a)<<1) < 18437736874454810624 {
		goto e
	}
	h = m.G9
	if base.F64_gt(a, float64(0)) == 0 {
		goto b
	}
	b = h
	goto a
e:
	e = d & 3
	if base.F64_ge(a, float64(0)) == 0 {
		goto f
	}
	i = m.G9
	if 1 < uint32(e) {
		b = i
		goto a
	}
	if base.F64_lt(a, float64(1.073741824e+09)) != 0 {
		goto b
	}
c:
	k = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	c = m.M
	b = k
	goto a
f:
	if e == 0 {
		goto b
	}
	j = m.G9
	if base.F64_gt(a, float64(-1.073741824e+09)) != 0 {
		b = j
		goto a
	}
	goto c
	goto c
}
func Fn3254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn3387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3382(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+865604+g<<2)+2164))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn3411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn3566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn3592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3586(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+867892+f<<2)+1020))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn3616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn4155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4125(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+871764+g<<2)+3180))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4125(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+871764+f<<2)+3252))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn4430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4513(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+2378 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn4542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4792(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+878964+g<<2)+488))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4957(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, j, d, i int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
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
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	if 79 < d {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+879604+d<<2+1364))) = l0
	return
}
func Fn5007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn5126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5127(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+881444+g<<2)+800))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5253(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+882340+g<<2)+460))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5484(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883476+f<<2)+2760))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5484(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+883476+g<<2)+2904))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn5533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5851(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+886932+g<<2)+1112))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6095(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+888628+g<<2)+664))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6095(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+888628+f<<2)+772))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn6134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn6195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn6259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6254(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+889492+g<<2)+872))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn6264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6254(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+889492+g<<2)+908))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn6416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6400(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+890484+g<<2)+1008))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6484(m *base.Module) int32 {
	a := m.M
	var j, b, c, k, l, e, d, n, o, f, g, h, i int32
	var p int64
	j = m.G0
	b = j - 16
	m.G0 = b
	c = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = e
	if e == 0 {
		goto a
	}
	d = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	p = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89]))) = h
	if h != 0 {
		i = 0
		goto b
	}
a:
	i = -1
b:
	m.G0 = b + 16
	return i
}
func Fn6494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn6553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6554(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+891588+g<<2)+564))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6554(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+891588+f<<2)+600))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn6564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6554(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+891588+f<<2)+636))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn6588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn6716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6711(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+892308+g<<2)+1036))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6711(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+892308+g<<2)+1072))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6711(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+892308+f<<2)+1144))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6711(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+892308+g<<2)+1180))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6711(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+892308+g<<2)+1252))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn6921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn7037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7178(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, j, d, i int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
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
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	if 79 < d {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+894756+d<<2+2352))) = l0
	return
}
func Fn7183(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3849 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn7204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7190(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+894756+f<<2)+1708))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7190(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+894756+g<<2)+1924))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7190(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+894756+g<<2)+1960))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7465(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897476+f<<2)+2332))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7465(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2368))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7465(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897476+f<<2)+2404))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7465(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2440))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7465(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2656))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7465(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2800))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7465(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897476+f<<2)+2836))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7465(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2872))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn7811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn7814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2504))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2540))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2612))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2648))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2684))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn7850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2756))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2792))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2828))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2864))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2936))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+3080))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7809(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+3152))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8157(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+904436+g<<2)+1108))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&126 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn8285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906820+f<<2)+1048))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn8442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1084))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906820+f<<2)+1120))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn8465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1228))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1264))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1300))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1336))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1444))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906820+f<<2)+1480))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8440(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1552))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn8682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn8906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn8976(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+4949 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn8992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8975(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+912356+g<<2)+2384))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn8998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8975(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+912356+g<<2)+2420))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8975(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+912356+g<<2)+2456))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8975(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+912356+g<<2)+2492))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn9250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn9369(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5184 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn9394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9376(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+915940+g<<2)+3224))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9376(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+915940+f<<2)+3260))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn9424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn9618(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, o, d, e, f, g, h, i, j, k, l, n int32
	var p, q int64
	b = m.Env.PyList_New(m, int32(5))
	a = m.M
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
		q = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(c))) = q
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
		}
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
		}
	}
	return b
}
func Fn9659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9761(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+920356+g<<2)+972))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9761(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+920356+g<<2)+1008))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn9776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9761(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+920356+g<<2)+1044))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn10013(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5533 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn10037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10020(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+922708+g<<2)+2940))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10020(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+922708+g<<2)+3012))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10020(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+922708+g<<2)+3084))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn10340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10330(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+925972+g<<2)+2628))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn10369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10513(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn10516(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn10268(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn10514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn10526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&62 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn10574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn10665(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5884 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn10689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10672(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929236+g<<2)+1644))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10672(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929236+g<<2)+1680))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10672(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929236+g<<2)+1752))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10672(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929236+g<<2)+1788))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10672(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929236+g<<2)+1824))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10672(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929236+g<<2)+1860))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn10956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10951(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[222])))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn10967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10951(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[225])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn10973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10951(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[228])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10951(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[230])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[231])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn10989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10951(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[234])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn11000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10951(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[237])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, c, e, l, n, o, p, f, q, g, r, s, d, h int32
	var i int32
	_ = o
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c != 0 {
		goto a
	}
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 45245
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, e+54049, b)
	a = m.M
b:
	h = m.G1
	Fn10885(m, h+92472, 1765, h+2805)
	a = m.M
	i = 0
c:
	m.G0 = b + 16
	return i
a:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if g == 0 {
		goto d
	}
	r = m.T0[g].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	d = r
e:
	if d != 0 {
		i = d
		goto c
	}
	goto b
d:
	s = m.Env.PyObject_GetAttr(m, c, f)
	a = m.M
	d = s
	goto e
}
func Fn11341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11336(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+936740+g<<2)+1520))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn11365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[241])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11761(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+939764+g<<2)+696))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn11766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11761(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+939764+g<<2)+732))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn11771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11761(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+939764+g<<2)+768))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11905(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+940628+g<<2)+812))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn11939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10592)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16241, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+10341)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+16144, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
