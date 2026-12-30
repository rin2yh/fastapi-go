//go:build !arm64 && !amd64

package p172

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171"
	"unsafe"
)

func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, e, f, l, g, n, o, p, q, r, h, s, i, t int32
	var c, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b & 32
	e = int32(uint32(b)>>2) & 7
	if e == 1 {
		goto c
	}
	if e != 2 {
		goto d
	}
	if d == 0 {
		goto e
	}
	if b&64 != 0 {
		goto f
	}
	f = 28
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0+f))))
	c = l
a:
	if c == l1 {
		j = 2
		goto h
	}
b:
	j = 3
h:
	return base.B2i32(l2 == j)
d:
	if d == 0 {
		goto i
	}
	if b&64 != 0 {
		goto j
	}
	h = 28
k:
	i = l0 + h
l:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	c = r
	goto a
c:
	if d == 0 {
		goto m
	}
	if b&64 != 0 {
		goto n
	}
	g = 28
o:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	c = n
	goto a
f:
	f = 20
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c = p
	goto a
n:
	g = 20
	goto o
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = s
	goto l
j:
	h = 20
	goto k
}
func Fn444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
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
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn815(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+957812+g<<2)+844))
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
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, d, e, n, o, p, f, q, r, s, g, h, i, j int32
	var c int32
	_ = p
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if d != 0 {
		goto b
	}
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 44266
	n = m.G11
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e+62705, b)
	a = m.M
c:
	j = m.G1
	Fn1387(m, j+45308, 480, j+4222)
	a = m.M
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	f = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	s = m.Env.PyDict_SetItem(m, q, r, d)
	a = m.M
	if s < 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		c = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	c = i
	goto a
}
func Fn1468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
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
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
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
func Fn1770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1827(m *base.Module) int32 {
	a := m.M
	var j, b, e, k, f, c, l, n, g, d, o, p, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = f
	if f == 0 {
		goto a
	}
	c = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	g = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = g
	if g == 0 {
		goto a
	}
	d = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = h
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
func Fn1843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn1960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn2040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn2229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, d, e, n, o, p, f, q, r, s, g, h, i, j int32
	var c int32
	_ = p
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if d != 0 {
		goto b
	}
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 44449
	n = m.G11
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e+62705, b)
	a = m.M
c:
	j = m.G1
	Fn2093(m, j+45070, 579, j+4405)
	a = m.M
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	f = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	s = m.Env.PyDict_SetItem(m, q, r, d)
	a = m.M
	if s < 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		c = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	c = i
	goto a
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn2283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn2322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn2364(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+970068+g<<2)+644))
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
func Fn2393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn2408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, k, d, e, l, n, o, p, q, r, s, t, f, g int32
	var u int32
	var v, w, h, i int64
	var x float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G26
	if c != j {
		r = m.G10
		if c != r {
			t = m.Env.PyNumber_Subtract(m, l0, l1)
			a = m.M
			return t
		}
		x = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		s = m.Env.PyFloat_FromDouble(m, base.F64_add(x, float64(-1)))
		a = m.M
		return s
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		d = b & 2
		e = int32(uint32(b) >> 3)
		if e == 1 {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if d != 0 {
				g = 0 - f
			} else {
				g = f
			}
			u = m.Env.PyLong_FromLong(m, g+-1)
			a = m.M
			return u
		}
		if e != 2 {
			n = m.G26
			o = *(*int32)(unsafe.Add(a, uint32(n)+48))
			p = *(*int32)(unsafe.Add(a, uint32(o)+4))
			q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			a = m.M
			return q
		}
		v = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
		w = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
		h = v<<30 | w
		if d != 0 {
			i = 0 - h
		} else {
			i = h
		}
		l = m.Env.PyLong_FromLongLong(m, i+-1)
		a = m.M
		return l
	}
	k = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	return k
}
func Fn2456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2495(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn2500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+970804+f<<2)+1668))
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
func Fn2529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn2531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn2729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn2770(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+972996+f<<2)+776))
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
func Fn2805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn2807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn2868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2919(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn2998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn3028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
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
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn3141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn3188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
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
func Fn3194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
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
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3244(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3252(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn3249(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+975540+g<<2)+1532))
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
func Fn3263(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3269(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3249(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(f+975540+g<<2)+1640))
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
func Fn3306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3521(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(f+977316+g<<2)+3608))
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
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3521(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(f+977316+g<<2)+3716))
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
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3521(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(f+977316+g<<2)+3752))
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
func Fn3576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn3654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, e, f, l, g, n, o, p, q, r, h, s, i, t int32
	var c, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b & 32
	e = int32(uint32(b)>>2) & 7
	if e == 1 {
		goto c
	}
	if e != 2 {
		goto d
	}
	if d == 0 {
		goto e
	}
	if b&64 != 0 {
		goto f
	}
	f = 28
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0+f))))
	c = l
a:
	if c == l1 {
		j = 2
		goto h
	}
b:
	j = 3
h:
	return base.B2i32(l2 == j)
d:
	if d == 0 {
		goto i
	}
	if b&64 != 0 {
		goto j
	}
	h = 28
k:
	i = l0 + h
l:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	c = r
	goto a
c:
	if d == 0 {
		goto m
	}
	if b&64 != 0 {
		goto n
	}
	g = 28
o:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	c = n
	goto a
f:
	f = 20
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c = p
	goto a
n:
	g = 20
	goto o
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = s
	goto l
j:
	h = 20
	goto k
}
func Fn3799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn3940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3983(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+982100+g<<2)+1504))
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
func Fn4012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn4014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn4138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4182(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+983748+f<<2)+uint32(_consts[38])))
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
func Fn4206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn4288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, g, k, f, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn4451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn4481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn4516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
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
func Fn4523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4565(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989380+f<<2)+1336))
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
func Fn4594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn4596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn4708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn4756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn4786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn4844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn4894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5072(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5069(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+993572+g<<2)+2000))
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
func Fn5110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn5112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn5204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn5321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn5459(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+997524+f<<2)+1964))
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
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn5459(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+997524+g<<2)+2000))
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
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5459(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+997524+g<<2)+2036))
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
func Fn5486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5459(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+997524+g<<2)+2108))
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
func Fn5510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn5512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn5593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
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
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn5630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn5707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5751(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1000052+g<<2)+uint32(_consts[55])))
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
func Fn5766(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn5751(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[58])))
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
func Fn5794(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5821(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5751(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[61])))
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
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn5892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn6186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn6255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6296(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1008372+g<<2)+1312))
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
func Fn6302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn6296(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1008372+g<<2)+1348))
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
func Fn6326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn6328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn6406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8942
		p = m.G15
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+27625, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn6474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn6594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn6595(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1011108+f<<2)+2236))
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
func Fn6600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn6595(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1011108+f<<2)+2272))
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
func Fn6605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6595(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1011108+g<<2)+2308))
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
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn6642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn6822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6936(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1014404+g<<2)+792))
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
func Fn6946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6936(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1014404+g<<2)+828))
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
func Fn6948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6936(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1014404+g<<2)+900))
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
func Fn6980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn6982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn7070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn7140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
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
func Fn7213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn7215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn7303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn7395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7536(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1019092+f<<2)+1468))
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
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7536(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1019092+g<<2)+1540))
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
func Fn7571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn7573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn7711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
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
func Fn7782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn7784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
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
func Fn7864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn7866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn7988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7973(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1023236+f<<2)+3232))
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
func Fn7993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7973(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1023236+g<<2)+3268))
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
func Fn7998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7973(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1023236+g<<2)+3304))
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
func Fn8003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn7973(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(f+1023236+g<<2)+3340))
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
func Fn8008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn7973(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1023236+g<<2)+3376))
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
func Fn8013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn7973(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1023236+g<<2)+3412))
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
func Fn8037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn8039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn8255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn8257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn8403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn8374(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(f+1028580+g<<2)+2436))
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
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn8629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn8623(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(f+1031220+g<<2)+1700))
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
func Fn8670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn8672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn8816(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1033124+g<<2)+uint32(_consts[103])))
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
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8816(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1033124+g<<2)+uint32(_consts[106])))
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
func Fn8850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8816(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1033124+f<<2)+uint32(_consts[109])))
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
func Fn8855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn8816(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1033124+g<<2)+uint32(_consts[112])))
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
func Fn8860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8816(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1033124+f<<2)+uint32(_consts[115])))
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
func Fn8865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn8816(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1033124+g<<2)+uint32(_consts[118])))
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
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn9204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn9206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn9390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn9458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn9497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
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
func Fn9547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn9548(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1042852+g<<2)+832))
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
func Fn9553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn9548(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1042852+g<<2)+868))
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
func Fn9558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn9548(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1042852+g<<2)+904))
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
func Fn9563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn9548(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1042852+g<<2)+940))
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
func Fn9568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn9548(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1042852+g<<2)+976))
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
func Fn9592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn9594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn9754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn9756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn10010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn10012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn10056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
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
func Fn10104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10110(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1049380+g<<2)+1348))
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
func Fn10121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10110(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1049380+f<<2)+1420))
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
func Fn10137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10110(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1049380+g<<2)+1528))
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
func Fn10173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn10175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn10349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10334(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1051076+f<<2)+3100))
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
func Fn10354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10334(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1051076+g<<2)+3136))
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
func Fn10364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10334(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1051076+g<<2)+3208))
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
func Fn10369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10334(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1051076+g<<2)+3244))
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
func Fn10374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10334(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1051076+g<<2)+3280))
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
func Fn10379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10334(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1051076+g<<2)+3316))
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
func Fn10403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn10405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn10536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn10538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn10596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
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
func Fn10665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn10654(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1055396+f<<2)+1528))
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
func Fn10671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn10654(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1055396+g<<2)+1564))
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
func Fn10705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn10707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn10825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn10827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn10936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn10924(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1057828+f<<2)+1144))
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
func Fn10960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn10962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn11106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11101(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(f+1059060+g<<2)+1360))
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
func Fn11122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11101(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+1059060+f<<2)+1468))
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
func Fn11146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn11148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn11297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn11287(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1060628+f<<2)+1036))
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
func Fn11299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn11328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn11468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn11470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn11608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn11597(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1063716+g<<2)+2500))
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
func Fn11618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11597(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1063716+g<<2)+2572))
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
func Fn11623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11597(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1063716+g<<2)+2608))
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
func Fn11657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn11659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
func Fn11817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12944)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20443, int32(1))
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
func Fn11819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+12693)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+20346, int32(1))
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
