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
func Fn268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906420+f<<2)+2944))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906420+f<<2)+3016))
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
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906420+f<<2)+3124))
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
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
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
func Fn641(m *base.Module, l0 int32) {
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
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+910228+f<<2)+736))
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
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99150, b+16)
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
	s = m.Env.PyErr_Format(m, r, p+106434, b)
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
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[16])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[19])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[22])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[25])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[28])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[31])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[34])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[37])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[40])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911092+f<<2)+uint32(_consts[43])))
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn1189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+920516+f<<2)+1004))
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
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
func Fn1837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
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
func Fn1911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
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
		b = *(*int32)(unsafe.Add(a, uint32(e+922532+f<<2)+1176))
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
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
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
func Fn2077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+923812+f<<2)+1384))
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
func Fn2177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, l, d, h, i, e, j, n, k, o, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < b {
		goto b
	}
	g = b
c:
	if l1 < 0 {
		goto d
	}
	c = g
e:
	if 0 < c {
		goto f
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	return d
a:
	return f
f:
	if c != b {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	return l0
b:
	g = l1
	goto c
d:
	c = b + l1
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&32 == 0 {
		goto h
	}
	if e&64 != 0 {
		goto i
	}
	j = 28
j:
	k = l0 + j
k:
	o = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(e)>>2)&7, k, c)
	a = m.M
	f = o
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = n
	goto k
i:
	j = 20
	goto j
}
func Fn2258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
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
func Fn2260(m *base.Module, l0 int32) int32 {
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
func Fn2271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2314(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+925380+f<<2)+1668))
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
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2589(m *base.Module, l0 int32) int32 {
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
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+927796+f<<2)+2592))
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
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
func Fn2840(m *base.Module, l0 int32) int32 {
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
func Fn2845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2920(m *base.Module, l0 int32) int32 {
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
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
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
func Fn2931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+931044+f<<2)+708))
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
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+931892+f<<2)+1428))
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
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99150, b+16)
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
	s = m.Env.PyErr_Format(m, r, p+106434, b)
	a = m.M
	goto b
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+933684+f<<2)+672))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+933684+f<<2)+708))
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
func Fn3404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+934708+f<<2)+760))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+934708+f<<2)+796))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+934708+f<<2)+832))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+934708+f<<2)+868))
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
func Fn3545(m *base.Module, l0 int32) int32 {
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
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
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
func Fn3558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935668+f<<2)+1820))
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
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
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3793(m *base.Module, l0 int32) int32 {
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
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938036+f<<2)+2312))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938036+f<<2)+2420))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 112 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938036+f<<2)+2528))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938036+f<<2)+2636))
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
func Fn3940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938036+f<<2)+2672))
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
func Fn4047(m *base.Module, l0 int32) int32 {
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
func Fn4050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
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
func Fn4057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+941300+f<<2)+572))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+941300+f<<2)+644))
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
func Fn4336(m *base.Module, l0 int32) int32 {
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
func Fn4340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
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
func Fn4349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+942692+f<<2)+728))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+942692+f<<2)+764))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+942692+f<<2)+800))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+942692+f<<2)+836))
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
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+943620+f<<2)+880))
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
func Fn4664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+3572))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 196 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+3644))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+3680))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+3752))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+3860))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+3968))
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
func Fn4826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944628+g<<2)+4040))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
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
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 104 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+uint32(_consts[125])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+uint32(_consts[128])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+uint32(_consts[131])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+uint32(_consts[134])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+uint32(_consts[137])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+uint32(_consts[140])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+uint32(_consts[143])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944628+f<<2)+uint32(_consts[146])))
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn5231(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+950692+f<<2)+444))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+950692+f<<2)+480))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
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
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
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
func Fn5613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+953828+f<<2)+1572))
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
func Fn5726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+955492+f<<2)+1868))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+955492+f<<2)+1940))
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	t = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	return t
f:
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5965(m *base.Module, l0 int32) int32 {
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
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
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
func Fn5987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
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
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))) = h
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
func Fn6097(m *base.Module, l0 int32) int32 {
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
func Fn6100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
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
func Fn6111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6231(m *base.Module, l0 int32) int32 {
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
func Fn6234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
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
func Fn6263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[172])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[175])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 88 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[178])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[179])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[181])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[184])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[187])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[190])))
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
func Fn6418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[193])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[196])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[199])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[202])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[205])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 92 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[208])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 176 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[211])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[214])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 88 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[217])))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[220])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 96 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[223])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 108 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[226])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 112 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[229])))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 116 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[232])))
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
func Fn6650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[234])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+960100+f<<2)+uint32(_consts[235])))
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn7003(m *base.Module, l0 int32) int32 {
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
func Fn7006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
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
func Fn7015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7151(m *base.Module, l0 int32) int32 {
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
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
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
func Fn7162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7308(m *base.Module, l0 int32) int32 {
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
func Fn7317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7453(m *base.Module, l0 int32) int32 {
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
func Fn7456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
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
func Fn7463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7620(m *base.Module, l0 int32) int32 {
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
func Fn7622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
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
func Fn7630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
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
func Fn7708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+974116+f<<2)+1164))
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
func Fn7825(m *base.Module, l0 int32) int32 {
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
func Fn7828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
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
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+975380+f<<2)+1768))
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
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
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 196 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+975380+f<<2)+1912))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[250])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+975380+f<<2)+1948))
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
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
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+975380+f<<2)+1984))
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
func Fn8047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn8157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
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
func Fn8159(m *base.Module, l0 int32) int32 {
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
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8223(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+978452+f<<2)+2196))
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
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8223(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+978452+f<<2)+2232))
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
func Fn8258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8223(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[259])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+978452+f<<2)+2412))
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
func Fn8279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8223(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+978452+f<<2)+2556))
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
func Fn8296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8223(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+978452+f<<2)+2664))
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
func Fn8302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8223(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+978452+f<<2)+2700))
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
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8223(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[267])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+978452+f<<2)+2736))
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
func Fn8409(m *base.Module, l0 int32) {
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn8451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8491(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[269])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+981284+f<<2)+628))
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
func Fn8575(m *base.Module, l0 int32) int32 {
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
func Fn8584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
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
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8716(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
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
func Fn8867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8910(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984196+f<<2)+2580))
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
func Fn8939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8910(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[275])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984196+f<<2)+2652))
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
func Fn8945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8910(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[277])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984196+f<<2)+2688))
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
func Fn8951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8910(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[279])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984196+f<<2)+2724))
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
func Fn8957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8910(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[281])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984196+f<<2)+2760))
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
func Fn8979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8910(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[283])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984196+f<<2)+2904))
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
func Fn8985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[284])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8910(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984196+f<<2)+2940))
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
func Fn8991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8910(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[287])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984196+f<<2)+2976))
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
func Fn9091(m *base.Module, l0 int32) {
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn9203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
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
func Fn9205(m *base.Module, l0 int32) int32 {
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
func Fn9211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn9256(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+987284+f<<2)+1520))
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
func Fn9271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9256(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 92 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+987284+f<<2)+1628))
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
func Fn9275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[293])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+987284+g<<2)+1664))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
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
func Fn9315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9256(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[295])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+987284+f<<2)+1916))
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
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9593(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[297])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989988+f<<2)+728))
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
func Fn9722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9762(m *base.Module, l0 int32) {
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
	if l != k+5526 {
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
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[298])))
	if 7 < e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 16 {
		goto c
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(g+990836+e<<2+848))) = l0
	return
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto b
}
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9761(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[300])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+990836+f<<2)+884))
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
func Fn9850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9902(m *base.Module, l0 int32) int32 {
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
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99150, b+16)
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
	s = m.Env.PyErr_Format(m, r, p+106434, b)
	a = m.M
	goto b
}
func Fn9915(m *base.Module, l0 int32) {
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn9921(m *base.Module, l0 int32) int32 {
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
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99150, b+16)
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
	s = m.Env.PyErr_Format(m, r, p+106434, b)
	a = m.M
	goto b
}
func Fn9943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10017(m *base.Module, l0 int32) int32 {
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
func Fn10019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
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
func Fn10035(m *base.Module, l0 int32) {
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn10039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10083(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[303])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1011380+f<<2)+2780))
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
func Fn10242(m *base.Module, l0 int32) int32 {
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
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99150, b+16)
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
	s = m.Env.PyErr_Format(m, r, p+106434, b)
	a = m.M
	goto b
}
func Fn10298(m *base.Module, l0 int32) int32 {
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
func Fn10300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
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
func Fn10318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[305])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10357(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[306])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1014356+f<<2)+1644))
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
func Fn10414(m *base.Module, l0 int32) int32 {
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
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99150, b+16)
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
	s = m.Env.PyErr_Format(m, r, p+106434, b)
	a = m.M
	goto b
}
func Fn10440(m *base.Module, l0 int32) {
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn10475(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10792(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[308])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1017588+f<<2)+3472))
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
func Fn10819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10792(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[310])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1017588+f<<2)+3544))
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
func Fn10830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10792(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[312])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1017588+f<<2)+3616))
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
func Fn10846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10792(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[314])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1017588+f<<2)+3724))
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
func Fn10862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10792(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[316])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1017588+f<<2)+3832))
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
func Fn10868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10792(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[318])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1017588+f<<2)+3868))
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
func Fn10889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10792(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[320])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1017588+f<<2)+4012))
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
func Fn11102(m *base.Module, l0 int32) int32 {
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
func Fn11105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[321])))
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
func Fn11115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11124(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[323])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1021780+f<<2)+680))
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
func Fn11196(m *base.Module, l0 int32) int32 {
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
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[324])))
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
func Fn11208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[325])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11217(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[326])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1022548+f<<2)+364))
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
func Fn11273(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[327])))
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
	Fn11275(m, g+87440, 72, g+896)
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
func Fn11280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[328])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11383(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[329])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[329]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1023524+f<<2)+444))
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
func Fn11389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[330])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11383(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[331])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[331]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1023524+f<<2)+480))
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
func Fn11395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[332])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11383(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[333])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1023524+f<<2)+516))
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
func Fn11437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, k, l, n, d, g, h, o, i, p, q, e, r, j, s int32
	var t, b int32
	if l2 == 0 {
		goto b
	}
	c = 0
	f = m.Env.PyDict_Size(m, l2)
	a = m.M
	if f < c {
		b = c
		goto a
	}
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if l&4 != 0 {
		goto b
	}
	n = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if n == 0 {
		b = c
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		h = d
		goto c
	}
	g = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = g
c:
	o = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i {
		e = h
		goto d
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = i + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = q
d:
	r = m.G5
	if 1073741823 < e {
		b = r
		goto a
	}
	j = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	s = m.G5
	if j != 0 {
		b = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	t = m.G5
	b = t
a:
	return b
}
func Fn11462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11595(m *base.Module, l0 int32) int32 {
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
func Fn11598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334])))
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
func Fn11604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11670(m *base.Module, l0 int32) int32 {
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
func Fn11675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[335])))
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
func Fn11681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11788(m *base.Module, l0 int32) int32 {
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
func Fn11790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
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
func Fn11804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[337])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11847(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[338])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1025940+f<<2)+4072))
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
func Fn11899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn11847(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+1025940+f<<2)+uint32(_consts[341])))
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
func Fn11915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn11847(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+1025940+f<<2)+uint32(_consts[344])))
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
func Fn11921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn11847(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+1025940+f<<2)+uint32(_consts[347])))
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
func Fn11932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn11847(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+1025940+f<<2)+uint32(_consts[350])))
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
func Fn11948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[351])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11847(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[352])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1025940+f<<2)+uint32(_consts[353])))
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
func Fn12053(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn12057(m, l0)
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
	x = Fn11792(m, i, c+12, -2147483647)
	a = m.M
	j = x
h:
	m.G0 = c + 16
	return j
e:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[354])))
	t = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	return t
f:
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[354])))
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
func Fn12111(m *base.Module, l0 int32) int32 {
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
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99150, b+16)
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
	s = m.Env.PyErr_Format(m, r, p+106434, b)
	a = m.M
	goto b
}
func Fn12272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn12320(m *base.Module, l0 int32) {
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
			p = m.Env.PyErr_Format(m, d, o+106600, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 107136
			} else {
				f = 29060
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+55638, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G16
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+71354)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn12355(m *base.Module, l0 int32) int32 {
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
func Fn12358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[355])))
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
func Fn12374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn12427(m *base.Module, l0 int32) int32 {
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
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+99150, b+16)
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
	s = m.Env.PyErr_Format(m, r, p+106434, b)
	a = m.M
	goto b
}
func Fn12482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn12483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn12538(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = m.Env.PyErr_Format(m, t, r+71579, c)
	a = m.M
	goto c
}
