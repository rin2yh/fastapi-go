//go:build !arm64 && !amd64

package p168

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p167"
	"unsafe"
)

func Fn237(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 733348
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = d
	f = Fn258(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn249(m *base.Module, l0 int32) int32 {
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
	Fn231(m, b)
	a = m.M
	h = 0
	Fn231(m, h)
	a = m.M
	i = m.G1
	Fn256(m, i+93273, 29, i+3800)
	a = m.M
	return h
}
func Fn251(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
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
func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn480(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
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
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn559(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn641(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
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
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn660(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+902324+f<<2)+1092))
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
func Fn745(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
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
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn764(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+903748+f<<2)+1312))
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
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn868(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn870(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn922(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+905156+f<<2)+1304))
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
func Fn927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn922(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+905156+f<<2)+1340))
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
func Fn1029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn1172(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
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
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn1250(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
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
func Fn1263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn1339(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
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
func Fn1357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn1376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1400(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+908596+f<<2)+1264))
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
func Fn1416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1400(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+908596+f<<2)+1300))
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
func Fn1511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn1568(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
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
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn1597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1700(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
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
func Fn1713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1895(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn1905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn1974(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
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
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn2002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2024(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+913252+f<<2)+704))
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
func Fn2030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn2024(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+913252+f<<2)+740))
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
func Fn2110(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn2135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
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
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn2148(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn2136(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2177(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914132+f<<2)+476))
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
func Fn2188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn2177(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914132+f<<2)+548))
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
func Fn2252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn2254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn2457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2501(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+915796+f<<2)+1460))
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
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2501(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+915796+f<<2)+1496))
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
func Fn2518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2501(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+915796+f<<2)+1568))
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
func Fn2524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2501(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+915796+f<<2)+1604))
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
func Fn2714(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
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
func Fn2731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn2733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 12652
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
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
	e = k + 55209
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 55209
	goto b
}
func Fn2771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn2772(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+917572+f<<2)+3572))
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
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn2772(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+917572+f<<2)+3680))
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
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn3090(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+921476+f<<2)+788))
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
func Fn3154(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3182(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn3374(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn3817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn3812(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+929636+f<<2)+1372))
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
func Fn3909(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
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
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn3929(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+931108+f<<2)+476))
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
func Fn3997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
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
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn4061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn4130(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn4259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4263(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn4320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn4314(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+933828+f<<2)+1928))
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
func Fn4326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn4314(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+933828+f<<2)+1964))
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
func Fn4439(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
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
func Fn4450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn4549(m *base.Module) int32 {
	a := m.M
	var i, b, c, d, e, f, j, k, g, h int32
	var l, n int64
	i = m.G0
	b = i - 16
	m.G0 = b
	c = m.G1
	l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(l, int64(32))
	d = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	n = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = f
	if f == 0 {
		goto a
	}
	j = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = m.G1
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69]))) = g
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
func Fn4556(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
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
func Fn4567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn4649(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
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
func Fn4654(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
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
	Fn4655(m, g+93125, 661, g+2246)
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
func Fn4661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4703(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+937780+f<<2)+2072))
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
func Fn4844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn4934(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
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
func Fn4938(m *base.Module, l0 int32) int32 {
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
	Fn4894(m, b)
	a = m.M
	h = 0
	Fn4894(m, h)
	a = m.M
	i = m.G1
	Fn4944(m, i+93541, 1144, i+3579)
	a = m.M
	return h
}
func Fn4939(m *base.Module, l0 int32) int32 {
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
	Fn4894(m, b)
	a = m.M
	h = 0
	Fn4894(m, h)
	a = m.M
	i = m.G1
	Fn4944(m, i+93541, 1675, i+3579)
	a = m.M
	return h
}
func Fn4941(m *base.Module, l0 int32) int32 {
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
	Fn4894(m, b)
	a = m.M
	h = 0
	Fn4894(m, h)
	a = m.M
	i = m.G1
	Fn4944(m, i+93541, 1756, i+3579)
	a = m.M
	return h
}
func Fn4952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn5000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4994(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+940308+f<<2)+uint32(_consts[78])))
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
func Fn5012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4994(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+940308+f<<2)+uint32(_consts[81])))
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
func Fn5082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4994(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+940308+f<<2)+uint32(_consts[84])))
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
func Fn5099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4994(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+940308+f<<2)+uint32(_consts[87])))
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
func Fn5104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4994(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+940308+f<<2)+uint32(_consts[90])))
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
func Fn5109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn4994(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+940308+f<<2)+uint32(_consts[93])))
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
func Fn5163(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5400(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn5280(m, l0)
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
	x = Fn4931(m, i, c+12, -2147483647)
	a = m.M
	j = x
h:
	m.G0 = c + 16
	return j
e:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	t = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	return t
f:
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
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
func Fn5430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn5499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn5607(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5637(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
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
func Fn5649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn5659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn5660(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+950052+f<<2)+1052))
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
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5660(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+950052+f<<2)+1088))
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
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn5660(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+950052+f<<2)+1124))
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
func Fn5678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn5660(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+950052+f<<2)+1160))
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
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn5660(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+950052+f<<2)+1196))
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
func Fn5690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5660(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+950052+f<<2)+1232))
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
func Fn5781(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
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
func Fn5794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn5851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5836(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+951364+f<<2)+2344))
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
func Fn5857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn5836(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+951364+f<<2)+2380))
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
func Fn5917(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5986(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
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
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn6036(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+953844+f<<2)+724))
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
func Fn6121(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn6124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn6174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn6175(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+954660+f<<2)+756))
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
func Fn6271(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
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
func Fn6280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn6338(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn6341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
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
func Fn6350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn6425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn6479(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn6500(m *base.Module, l0 int32) int32 {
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
	Fn6487(m, b)
	a = m.M
	h = 0
	Fn6487(m, h)
	a = m.M
	i = m.G1
	Fn6502(m, i+93045, 72, i+1981)
	a = m.M
	return h
}
func Fn6501(m *base.Module, l0 int32) int32 {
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
	Fn6487(m, b)
	a = m.M
	h = 0
	Fn6487(m, h)
	a = m.M
	i = m.G1
	Fn6502(m, i+93045, 83, i+1981)
	a = m.M
	return h
}
func Fn6507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn6586(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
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
	Fn6592(m, g+92968, 149, g+1845)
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
func Fn6588(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn6591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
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
func Fn6599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn6671(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn6731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6774(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+959348+f<<2)+1504))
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
func Fn6913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn6921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn6922(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+960980+f<<2)+1408))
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
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn7149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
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
func Fn7155(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn7167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn7170(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn7209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7210(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+963492+f<<2)+3124))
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
func Fn7215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn7210(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+963492+f<<2)+3160))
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
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn7210(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+963492+f<<2)+3196))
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
func Fn7370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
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
func Fn7380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn7388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7389(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+967012+f<<2)+908))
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
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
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
func Fn7455(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn7465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn7542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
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
func Fn7546(m *base.Module, l0 int32) int32 {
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
	Fn7518(m, b)
	a = m.M
	h = 0
	Fn7518(m, h)
	a = m.M
	i = m.G1
	Fn7562(m, i+93165, 462, i+2283)
	a = m.M
	return h
}
func Fn7548(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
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
	Fn7562(m, g+93165, 490, g+2283)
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
func Fn7549(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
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
	Fn7562(m, g+93165, 550, g+2283)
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
func Fn7568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn7644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn7610(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+968836+f<<2)+2472))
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
func Fn7649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7610(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+968836+f<<2)+2508))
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
func Fn7698(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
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
func Fn7804(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn7815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn7869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn7858(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+971476+f<<2)+1736))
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
func Fn7875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7858(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+971476+f<<2)+1772))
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
func Fn7881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7858(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+971476+f<<2)+1808))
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
func Fn7990(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn7992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn8062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8050(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+973380+f<<2)+uint32(_consts[154])))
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
func Fn8078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8050(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+973380+f<<2)+uint32(_consts[157])))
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
func Fn8161(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn8182(m *base.Module, l0 int32) int32 {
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
	Fn7968(m, b)
	a = m.M
	h = 0
	Fn7968(m, h)
	a = m.M
	i = m.G1
	Fn8000(m, i+93507, 534, i+3548)
	a = m.M
	return h
}
func Fn8183(m *base.Module, l0 int32) int32 {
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
	Fn7968(m, b)
	a = m.M
	h = 0
	Fn7968(m, h)
	a = m.M
	i = m.G1
	Fn8000(m, i+93507, 545, i+3548)
	a = m.M
	return h
}
func Fn8260(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn8261(m, l0)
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
	x = Fn7993(m, i, c+12, -2147483647)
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
func Fn8383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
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
func Fn8386(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn8395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn8407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8408(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979364+f<<2)+2644))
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
func Fn8414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8408(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+979364+f<<2)+2680))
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
func Fn8584(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn8586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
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
func Fn8597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn8662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn8878(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn8881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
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
func Fn8896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn8901(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn8943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn8944(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+984164+f<<2)+uint32(_consts[168])))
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
func Fn8950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn8944(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+984164+f<<2)+uint32(_consts[171])))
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
func Fn8956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn8944(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984164+f<<2)+uint32(_consts[174])))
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
func Fn8962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8944(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+984164+f<<2)+uint32(_consts[177])))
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
func Fn9178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn9216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn9217(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989108+f<<2)+436))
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
func Fn9262(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn9297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn9345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn9340(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989636+f<<2)+1384))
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
func Fn9357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn9340(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989636+f<<2)+1456))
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
func Fn9373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn9340(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+989636+f<<2)+1564))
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
func Fn9379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9340(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989636+f<<2)+1600))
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
func Fn9446(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn9502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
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
func Fn9508(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn9520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn9523(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn9562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9563(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+991332+f<<2)+2992))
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
func Fn9568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn9563(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+991332+f<<2)+3028))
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
func Fn9573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9563(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+991332+f<<2)+3064))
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
func Fn9588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9563(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+991332+f<<2)+3172))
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
func Fn9727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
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
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn9841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn9904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9882(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+995652+f<<2)+1600))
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
func Fn9909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn9882(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+995652+f<<2)+1636))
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
func Fn9982(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn10026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn10106(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn10132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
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
func Fn10141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn10151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn10152(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+998084+f<<2)+1072))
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
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10152(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+998084+f<<2)+1108))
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
func Fn10219(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn10245(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn10272(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn10274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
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
func Fn10287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn10338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn10328(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+999316+f<<2)+1396))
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
func Fn10344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn10328(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[211])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+999316+f<<2)+1432))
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
func Fn10417(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn10459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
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
func Fn10471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn10480(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn10488(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn10481(m, l0, c, l1)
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
func Fn10512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10513(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000884+f<<2)+964))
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
func Fn10518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10513(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000884+f<<2)+1000))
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
func Fn10590(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn10614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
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
func Fn10616(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn10624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn10663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn10664(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+1002036+f<<2)+1808))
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
func Fn10669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn10664(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1002036+f<<2)+1844))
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
func Fn10761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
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
func Fn10764(m *base.Module, l0 int32) int32 {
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
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+24229)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn10765(m *base.Module, l0 int32) int32 {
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
	Fn10740(m, b)
	a = m.M
	h = 0
	Fn10740(m, h)
	a = m.M
	i = m.G1
	Fn10771(m, i+93194, 151, i+2309)
	a = m.M
	return h
}
func Fn10777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn10827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn10821(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1003972+f<<2)+2464))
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
func Fn10837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10821(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1003972+f<<2)+2536))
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
func Fn10852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10821(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[228])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1003972+f<<2)+2644))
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
func Fn10857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn10821(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+1003972+f<<2)+2680))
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
func Fn10921(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn11012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn11127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 8621
		o = m.G10
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+27175, b)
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
func Fn11136(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn11144(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn11137(m, l0, c, l1)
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
func Fn11178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11172(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1007444+f<<2)+2808))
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
func Fn11183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11172(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(e+1007444+f<<2)+2844))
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
func Fn11189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11172(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1007444+f<<2)+2880))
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
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11172(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1007444+f<<2)+2952))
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
func Fn11215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn11172(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1007444+f<<2)+3060))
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
func Fn11220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn11172(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 84 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1007444+f<<2)+3096))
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
func Fn11285(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G17
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+122329, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 122704
			} else {
				f = 27185
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+52540, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G10
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+64693)
		a = m.M
	}
	m.G0 = b + 32
	return
}
