//go:build !arm64 && !amd64

package p174

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p173"
	"unsafe"
)

func Fn242(m *base.Module) {
	a := m.M
	var f, c, b, g, h, i, d, j, k, l, e, n int32
	f = m.G1
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = c
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b < 1073741824 {
		goto b
	}
	g = m.G1
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1]))) = h
a:
	j = m.G1
	k = m.G5
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = k
	return
c:
	l = m.G1
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 2
	if 1073741821 < b {
		goto d
	}
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 3
d:
	return
b:
	i = m.G1
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 1
	if b != 1073741823 {
		goto c
	}
	goto a
	goto a
}
func Fn271(m *base.Module, l0 int32) int32 {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+25330)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn282(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+907940+f<<2)+2944))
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
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+907940+f<<2)+3016))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 120 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+907940+f<<2)+3088))
		base.MemoryFill(m, b, int32(0), int32(120))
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
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+907940+f<<2)+3124))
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
func Fn373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+907940+f<<2)+3268))
		base.MemoryFill(m, b, int32(0), int32(80))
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
func Fn395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn538(m *base.Module, l0 int32) int32 {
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
	if c == 45 {
		j = 1
		goto h
	}
b:
	j = 0
h:
	return j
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
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn614(m *base.Module, l0 int32) int32 {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+25330)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn668(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911748+f<<2)+736))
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
func Fn715(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G49
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99437, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+106721, b)
	a = m.M
	goto b
}
func Fn774(m *base.Module, l0 int32) int32 {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+25330)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[17])))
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
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[20])))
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
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[23])))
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
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[26])))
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
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[29])))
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
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[32])))
		base.MemoryFill(m, b, int32(0), int32(76))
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
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[35])))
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
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[38])))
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
func Fn889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[41])))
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
func Fn894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn829(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912612+f<<2)+uint32(_consts[44])))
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
func Fn1036(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1192(m *base.Module, l0 int32) int32 {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+25330)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn1261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn1418(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn1466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn1467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn1533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, d, e, f, g, h, i, j, k int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, l, l0, c)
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
					}
				}
			}
		}
	}
	return b
}
func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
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
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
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
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn1672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1673(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+922036+f<<2)+1004))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn1739(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn1769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, d, e, f, g, h, i, j, k int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		c = l1 << 2
		if c == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			base.MemoryCopy(m, l, l0, c)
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
				}
			}
		}
	}
	return b
}
func Fn1776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn1835(m *base.Module, l0 int32) int32 {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+25330)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn1908(m *base.Module, l0 int32) int32 {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+25330)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn1920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		o = m.G16
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+29050, b)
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
func Fn1969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1964(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 104 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+924052+f<<2)+1176))
		base.MemoryFill(m, b, int32(0), int32(104))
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
func Fn2069(m *base.Module, l0 int32) int32 {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+25330)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn2118(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+925332+f<<2)+1384))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn2172(m *base.Module, l0 int32, l1 int32) int32 {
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
		j = 1
		goto h
	}
b:
	j = 0
h:
	return j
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
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn2309(m *base.Module, l0 int32) int32 {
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
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn2314(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+926900+f<<2)+1668))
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
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn2662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn2642(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+929316+f<<2)+2592))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn2771(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn2844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn2973(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+932564+f<<2)+708))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn3118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3108(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+933412+f<<2)+1428))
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
func Fn3189(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G49
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99437, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+106721, b)
	a = m.M
	goto b
}
func Fn3229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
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
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3294(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935204+f<<2)+672))
		base.MemoryFill(m, b, int32(0), int32(68))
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
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3294(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935204+f<<2)+708))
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
func Fn3403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn3449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3444(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+936228+f<<2)+760))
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
func Fn3454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3444(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+936228+f<<2)+796))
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
func Fn3459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn3444(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+936228+f<<2)+832))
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
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3444(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+936228+f<<2)+868))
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
func Fn3557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn3608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3602(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+937188+f<<2)+1820))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn3681(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn3721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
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
func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn3816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn3868(m *base.Module, l0 int32) int32 {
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
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3873(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+939556+f<<2)+2312))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn3900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3873(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+939556+f<<2)+2420))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn3916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3873(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 112 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+939556+f<<2)+2528))
		base.MemoryFill(m, b, int32(0), int32(112))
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
func Fn3934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3873(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+939556+f<<2)+2636))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn3937(m *base.Module, l0 int32) int32 {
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
func Fn3940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3873(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+939556+f<<2)+2672))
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
func Fn4056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn4165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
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
func Fn4172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn4243(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if 79 < d {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+942820+d<<2+1036))) = l0
	return
}
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4254(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+942820+f<<2)+572))
		base.MemoryFill(m, b, int32(0), int32(68))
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
func Fn4264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4254(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+942820+f<<2)+644))
		base.MemoryFill(m, b, int32(0), int32(68))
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
func Fn4348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4402(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944212+f<<2)+728))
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
func Fn4407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4402(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944212+f<<2)+764))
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
func Fn4412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn4402(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944212+f<<2)+800))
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
func Fn4417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4402(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944212+f<<2)+836))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn4494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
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
func Fn4502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn4546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4547(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+945140+f<<2)+880))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn4657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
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
func Fn4663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn4737(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	if 79 < d {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+946148+d<<2)+uint32(_consts[106]))) = l0
	return
}
func Fn4759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+3572))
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
func Fn4769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 196 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+3644))
		base.MemoryFill(m, b, int32(0), int32(196))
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
func Fn4774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+3680))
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
func Fn4785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+3752))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn4801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+3860))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn4817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+3968))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 104 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+uint32(_consts[121])))
		base.MemoryFill(m, b, int32(0), int32(104))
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
func Fn4857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+uint32(_consts[124])))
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
func Fn4862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+uint32(_consts[127])))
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
func Fn4867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+uint32(_consts[130])))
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
func Fn4872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+uint32(_consts[133])))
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
func Fn4877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+uint32(_consts[136])))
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
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+uint32(_consts[139])))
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
func Fn4887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+946148+f<<2)+uint32(_consts[142])))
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
func Fn4960(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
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
func Fn5083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn5145(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn5231(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+952212+f<<2)+444))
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
func Fn5241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn5231(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+952212+f<<2)+480))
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
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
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
func Fn5311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn5574(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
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
func Fn5612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn5653(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+955348+f<<2)+1572))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn5717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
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
func Fn5725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn5769(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+957012+f<<2)+1868))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn5780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn5769(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+957012+f<<2)+1940))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn5818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, k, f, l, e, n, o, p, q, r, s, t, u, c, g int32
	var h, v, w, i, x, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	u = m.G0
	c = u - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	v = Fn5828(m, l0)
	a = m.M
	if v < h {
		j = h
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = Fn5718(m, i, c+12, -2147483647)
	a = m.M
	j = x
h:
	m.G0 = c + 16
	return j
e:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	t = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	return t
f:
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	q = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l1, p, 0)
	a = m.M
	return q
d:
	e = 0
	n = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, e, e, e)
	a = m.M
	return n
c:
	f = 0
	l = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, f)
	a = m.M
	return l
b:
	k = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	return k
}
func Fn5835(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn5986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn6053(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn6090(m *base.Module) int32 {
	a := m.M
	var j, b, d, k, e, f, l, g, c, n, o, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = h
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
func Fn6110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn6342(m *base.Module, l0 int32) int32 {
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
func Fn6364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[168])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn6370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[171])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn6380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 88 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[174])))
		base.MemoryFill(m, b, int32(0), int32(88))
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
func Fn6386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[177])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn6396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[180])))
		base.MemoryFill(m, b, int32(0), int32(80))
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
func Fn6401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[183])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[186])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn6415(m *base.Module, l0 int32) int32 {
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
func Fn6418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[189])))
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
func Fn6423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[192])))
		base.MemoryFill(m, b, int32(0), int32(72))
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
func Fn6428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[195])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn6433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[198])))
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
func Fn6438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[201])))
		base.MemoryFill(m, b, int32(0), int32(68))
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
func Fn6449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 92 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[204])))
		base.MemoryFill(m, b, int32(0), int32(92))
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
func Fn6454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 176 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[207])))
		base.MemoryFill(m, b, int32(0), int32(176))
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
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[210])))
		base.MemoryFill(m, b, int32(0), int32(72))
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
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 88 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[213])))
		base.MemoryFill(m, b, int32(0), int32(88))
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
func Fn6540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[216])))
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
func Fn6580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[218])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 96 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[219])))
		base.MemoryFill(m, b, int32(0), int32(96))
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
func Fn6585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[221])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 108 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[222])))
		base.MemoryFill(m, b, int32(0), int32(108))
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
func Fn6600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 112 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[225])))
		base.MemoryFill(m, b, int32(0), int32(112))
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
func Fn6622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 116 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[228])))
		base.MemoryFill(m, b, int32(0), int32(116))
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
func Fn6647(m *base.Module, l0 int32) int32 {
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
func Fn6650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[230])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961620+f<<2)+uint32(_consts[231])))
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
func Fn6739(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn6883(m *base.Module, l0 int32, l1 int32) int32 {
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
	if c == 47 {
		j = 2
		goto h
	}
b:
	j = 3
h:
	return base.B2i32(l1 == j)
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
func Fn7014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn7161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn7316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn7462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn7563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn7613(m *base.Module) int32 {
	a := m.M
	var j, b, c, k, l, d, e, f, g, n, h, i int32
	var o int64
	j = m.G0
	b = j - 16
	m.G0 = b
	c = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	o = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(o, int64(32))
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	h = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237]))) = h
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
func Fn7629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn7701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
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
func Fn7707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn7747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7748(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+975636+f<<2)+1164))
		base.MemoryFill(m, b, int32(0), int32(68))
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
func Fn7837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn7894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7895(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+976900+f<<2)+1768))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7895(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 196 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+976900+f<<2)+1912))
		base.MemoryFill(m, b, int32(0), int32(196))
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
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn7895(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+976900+f<<2)+1948))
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
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn7895(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+976900+f<<2)+1984))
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
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn8112(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn8168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8225(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979972+f<<2)+2372))
		base.MemoryFill(m, b, int32(0), int32(72))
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
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8225(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979972+f<<2)+2408))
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
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8225(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979972+f<<2)+2588))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn8278(m *base.Module, l0 int32) int32 {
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
func Fn8281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8225(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[256])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979972+f<<2)+2732))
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
func Fn8289(m *base.Module, l0 int32) int32 {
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
func Fn8292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8225(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979972+f<<2)+2804))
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
func Fn8309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8225(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[260])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979972+f<<2)+2912))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8225(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979972+f<<2)+2948))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn8320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8225(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979972+f<<2)+2984))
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
func Fn8416(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8511(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+983044+f<<2)+628))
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
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn8656(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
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
func Fn8736(m *base.Module, l0 int32, l1 int32) int32 {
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
		j = 1
		goto h
	}
b:
	j = 0
h:
	return j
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
func Fn8886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn8925(m *base.Module, l0 int32) int32 {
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
func Fn8948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[267])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8930(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985956+f<<2)+2580))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8930(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985956+f<<2)+2652))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn8962(m *base.Module, l0 int32) int32 {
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
func Fn8965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[271])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8930(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985956+f<<2)+2688))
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
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8930(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985956+f<<2)+2724))
		base.MemoryFill(m, b, int32(0), int32(80))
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
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8930(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[276])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985956+f<<2)+2760))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn8999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8930(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[278])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985956+f<<2)+2904))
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
func Fn9002(m *base.Module, l0 int32) int32 {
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
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8930(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[280])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985956+f<<2)+2940))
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
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8930(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[282])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985956+f<<2)+2976))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn9111(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn9230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn9275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9276(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[284])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989044+f<<2)+1520))
		base.MemoryFill(m, b, int32(0), int32(76))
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
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9276(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[286])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 92 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989044+f<<2)+1628))
		base.MemoryFill(m, b, int32(0), int32(92))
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
func Fn9335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9276(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[288])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989044+f<<2)+1916))
		base.MemoryFill(m, b, int32(0), int32(72))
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
func Fn9487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn9569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9613(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+991748+f<<2)+728))
		base.MemoryFill(m, b, int32(0), int32(80))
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
func Fn9731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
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
func Fn9741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn9782(m *base.Module, l0 int32) {
	a := m.M
	var c, h, i, j, f, d, k, l, n, o, b, p, e, q, g, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if h == 0 {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if i&64 == 0 {
		d = c
		goto d
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		b = f
		goto a
	}
	d = f
d:
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != k+5544 {
		b = d
		goto a
	}
	n = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = o
a:
	p = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[292])))
	if 7 < e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 16 {
		goto c
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(g+992596+e<<2+848))) = l0
	return
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto b
}
func Fn9791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9781(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+992596+f<<2)+884))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn9869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn9922(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G49
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99437, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+106721, b)
	a = m.M
	goto b
}
func Fn9935(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn9941(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G49
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99437, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+106721, b)
	a = m.M
	goto b
}
func Fn9958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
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
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn10055(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn10058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn10108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10103(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[297])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1013140+f<<2)+2780))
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
func Fn10262(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G49
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99437, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+106721, b)
	a = m.M
	goto b
}
func Fn10337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn10372(m *base.Module, l0 int32) int32 {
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
func Fn10388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10377(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[299])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1016116+f<<2)+1644))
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
func Fn10434(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G49
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99437, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+106721, b)
	a = m.M
	goto b
}
func Fn10460(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn10495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, d, e, f, g, h, i, j, k int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, l, l0, c)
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
					}
				}
			}
		}
	}
	return b
}
func Fn10512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn10586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn10659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn10766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn10828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10812(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[301])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1019348+f<<2)+3472))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn10839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10812(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1019348+f<<2)+3544))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn10850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10812(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1019348+f<<2)+3616))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn10866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[306])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10812(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1019348+f<<2)+3724))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn10879(m *base.Module, l0 int32) int32 {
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
func Fn10882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[308])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10812(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1019348+f<<2)+3832))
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
func Fn10885(m *base.Module, l0 int32) int32 {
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
func Fn10888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[310])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10812(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1019348+f<<2)+3868))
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
func Fn10909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10812(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[313])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1019348+f<<2)+4012))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11114(m *base.Module) int32 {
	a := m.M
	var j, b, d, e, f, k, g, c, l, n, h, i int32
	var o int64
	j = m.G0
	b = j - 16
	m.G0 = b
	d = m.G1
	o = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(o, int64(32))
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[317]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[320]))) = h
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
func Fn11134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn11143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[321])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11144(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[322])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1023540+f<<2)+680))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn11236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[323])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11237(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[324])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1024308+f<<2)+364))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11293(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	n = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	return c
a:
	g = m.G1
	Fn11295(m, g+87727, 72, g+896)
	a = m.M
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn11294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[326])))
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
func Fn11299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn11390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn11398(m *base.Module, l0 int32) int32 {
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
func Fn11402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[327])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11403(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[328])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[328]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1025284+f<<2)+444))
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
func Fn11409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[329])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11403(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[330])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1025284+f<<2)+480))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[331])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11403(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[332])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1025284+f<<2)+516))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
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
func Fn11481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn11623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn11700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn11823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn11903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11867(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[335])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1027700+f<<2)+4072))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11867(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[337])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1027700+f<<2)+uint32(_consts[338])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[339])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11867(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[340])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[340]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1027700+f<<2)+uint32(_consts[341])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[342])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11867(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[343])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1027700+f<<2)+uint32(_consts[344])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[345])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11867(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[346])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1027700+f<<2)+uint32(_consts[347])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[348])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11867(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[349])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[349]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1027700+f<<2)+uint32(_consts[350])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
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
func Fn11997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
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
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+14196)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G36
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+21814, int32(1))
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
func Fn11999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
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
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+13945)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G36
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+21717, int32(1))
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
func Fn12073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, k, f, l, e, n, o, p, q, r, s, t, u, c, g int32
	var h, v, w, i, x, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	u = m.G0
	c = u - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	v = Fn12077(m, l0)
	a = m.M
	if v < h {
		j = h
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = Fn11812(m, i, c+12, -2147483647)
	a = m.M
	j = x
h:
	m.G0 = c + 16
	return j
e:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[351])))
	t = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	return t
f:
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[351])))
	q = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l1, p, 0)
	a = m.M
	return q
d:
	e = 0
	n = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, e, e, e)
	a = m.M
	return n
c:
	f = 0
	l = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, f)
	a = m.M
	return l
b:
	k = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	return k
}
func Fn12128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12131(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G49
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99437, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+106721, b)
	a = m.M
	goto b
}
func Fn12291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn12319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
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
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+14196)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G36
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+21814, int32(1))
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
func Fn12321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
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
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+13945)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G36
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+21717, int32(1))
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
func Fn12340(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G34
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+106887, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107423
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55889, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71605)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn12393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn12408(m *base.Module, l0 int32) int32 {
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
func Fn12435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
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
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+14196)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G36
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+21814, int32(1))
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
func Fn12437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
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
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+13945)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G36
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+21717, int32(1))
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
func Fn12447(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G49
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99437, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+106721, b)
	a = m.M
	goto b
}
func Fn12466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10443
		p = m.G16
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+29050, b)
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
func Fn12536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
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
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+14196)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G36
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+21814, int32(1))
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
func Fn12538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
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
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+13945)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G36
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+21717, int32(1))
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
func Fn12558(m *base.Module, l0 int32, l1 int32) int32 {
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
		j = 1
		goto h
	}
b:
	j = 0
h:
	return j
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
func Fn12560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, g, e, k, l, n, o, b, p, f, h, i, q, r, s int32
	var t, u, d int32
	_ = u
	j = m.G0
	c = j - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = m.G5
	b = m.Env.PySlice_New(m, l, n, o)
	a = m.M
	if b == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		d = f
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = f
a:
	m.G0 = c + 16
	return d
c:
	d = 0
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = m.G1
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, r+71830, c)
	a = m.M
	goto c
}
