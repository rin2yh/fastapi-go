//go:build !arm64 && !amd64

package p176

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175"
	"unsafe"
)

func Fn248(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn267(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn258(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn283(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn342(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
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
	p = m.Env.PyCMethod_New(m, o+773360, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn348(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G18
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G17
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
	p = m.G18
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
func Fn355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn434(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn450(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn447(m *base.Module, l0 int32) int32 {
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
		l = Fn459(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G9
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+54900)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn470(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+953204+f<<2)+2820))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+953204+f<<2)+2892))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn535(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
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
	p = m.Env.PyCMethod_New(m, o+775888, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn645(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+777904, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn785(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn800(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+957812+f<<2)+808))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn848(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+780048, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn909(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn946(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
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
	p = m.Env.PyCMethod_New(m, o+781168, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn1015(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1091(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+783664, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1144(m *base.Module) int32 {
	a := m.M
	var g, b, c, h, i, d, j, k, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = d
	if d == 0 {
		goto a
	}
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = m.G1
	e = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12]))) = e
	if e != 0 {
		f = 0
		goto b
	}
a:
	f = -1
b:
	m.G0 = b + 16
	return f
}
func Fn1189(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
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
	p = m.Env.PyCMethod_New(m, o+784752, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1266(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+785792, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1342(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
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
	p = m.Env.PyCMethod_New(m, o+786736, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1386(m *base.Module, l0 int32, l1 int32) {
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
func Fn1429(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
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
	p = m.Env.PyCMethod_New(m, o+788368, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1490(m *base.Module, l0 int32, l1 int32) {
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
func Fn1533(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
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
	p = m.Env.PyCMethod_New(m, o+790400, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn1541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1614(m *base.Module, l0 int32, l1 int32) {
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
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn1636(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+964900+f<<2)+1304))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+964900+f<<2)+1340))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn1697(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+792960, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1803(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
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
	p = m.Env.PyCMethod_New(m, o+794144, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1883(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+795264, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1905(m *base.Module) int32 {
	a := m.M
	var h, b, c, i, d, e, j, f, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = f
	if f != 0 {
		g = 0
		goto b
	}
a:
	g = -1
b:
	m.G0 = b + 16
	return g
}
func Fn1962(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+796368, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2042(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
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
	p = m.Env.PyCMethod_New(m, o+797600, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2085(m *base.Module, l0 int32, l1 int32) {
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
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2114(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+968340+f<<2)+1264))
		base.MemoryFill(m, b, int32(0), int32(76))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+968340+f<<2)+1300))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn2192(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+800416, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2241(m *base.Module) int32 {
	a := m.M
	var g, b, c, h, d, i, j, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = d
	if d == 0 {
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = m.G1
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = e
	if e != 0 {
		f = 0
		goto b
	}
a:
	f = -1
b:
	m.G0 = b + 16
	return f
}
func Fn2285(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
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
	p = m.Env.PyCMethod_New(m, o+801488, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2336(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2397(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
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
	p = m.Env.PyCMethod_New(m, o+803200, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2472(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2533(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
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
	p = m.Env.PyCMethod_New(m, o+805824, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2687(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+807232, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2723(m *base.Module, l0 int32, l1 int32) {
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
func Fn2736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2743(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+972996+f<<2)+704))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+972996+f<<2)+740))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn2809(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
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
	p = m.Env.PyCMethod_New(m, o+809168, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2860(m *base.Module, l0 int32, l1 int32) {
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
func Fn2876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2878(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn2916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn2878(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+973876+f<<2)+476))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn2934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+973876+f<<2)+548))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn2963(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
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
	p = m.Env.PyCMethod_New(m, o+811296, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2972(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn2979(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn2977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2983(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G15
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+27557, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn3030(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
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
	p = m.Env.PyCMethod_New(m, o+812176, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3082(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+813008, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3105(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn3143(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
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
	p = m.Env.PyCMethod_New(m, o+813840, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3197(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn3207(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3221(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+975540+f<<2)+1460))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+975540+f<<2)+1496))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+975540+f<<2)+1568))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+975540+f<<2)+1604))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3310(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+817680, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3337(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G18
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G17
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
	p = m.G18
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
func Fn3341(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G18
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G17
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
	p = m.G18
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
func Fn3456(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn3474(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3492(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+977316+f<<2)+3572))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+977316+f<<2)+3680))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3580(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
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
	p = m.Env.PyCMethod_New(m, o+822560, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3639(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G18
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G17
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
	p = m.G18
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
func Fn3644(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G18
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G17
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
	p = m.G18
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
func Fn3789(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn3796(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3814(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3868(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+824912, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3955(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4016(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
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
	p = m.Env.PyCMethod_New(m, o+827424, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn4135(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4156(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4210(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+831328, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, d, e, f, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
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
func Fn4483(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+832784, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4537(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989380+f<<2)+1372))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn4598(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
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
	p = m.Env.PyCMethod_New(m, o+834608, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4611(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn4617(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4710(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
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
	p = m.Env.PyCMethod_New(m, o+835792, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4788(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+836672, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4846(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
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
	p = m.Env.PyCMethod_New(m, o+837616, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4910(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4964(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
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
	p = m.Env.PyCMethod_New(m, o+839184, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5041(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+993572+f<<2)+1928))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+993572+f<<2)+1964))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5114(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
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
	p = m.Env.PyCMethod_New(m, o+841792, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5132(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn5130(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5198(m *base.Module, l0 int32, l1 int32) {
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
func Fn5236(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+843184, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5315(m *base.Module, l0 int32, l1 int32) {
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
func Fn5353(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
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
	p = m.Env.PyCMethod_New(m, o+844320, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5429(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5444(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn5467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+997524+f<<2)+2072))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5514(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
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
	p = m.Env.PyCMethod_New(m, o+847136, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5562(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn5569(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5632(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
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
	p = m.Env.PyCMethod_New(m, o+848256, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5699(m *base.Module, l0 int32, l1 int32) {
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
func Fn5714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5721(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5736(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn5756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[76])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[78])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[82])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[84])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[86])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[88])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[90])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[92])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[94])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[96])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[98])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1000052+f<<2)+uint32(_consts[100])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5894(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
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
	p = m.Env.PyCMethod_New(m, o+856928, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6013(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn6010(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn6066(m *base.Module, l0 int32) int32 {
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
		l = Fn5718(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G9
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+54900)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn6218(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+859232, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6269(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6330(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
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
	p = m.Env.PyCMethod_New(m, o+860976, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1009796+f<<2)+1052))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1009796+f<<2)+1088))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1009796+f<<2)+1124))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1009796+f<<2)+1160))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1009796+f<<2)+1196))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1009796+f<<2)+1232))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6476(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+863392, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6543(m *base.Module, l0 int32, l1 int32) {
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
func Fn6558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6565(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1011108+f<<2)+2344))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1011108+f<<2)+2380))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6644(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+866512, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6662(m *base.Module, l0 int32) int32 {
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
		l = Fn6562(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G9
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+54900)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn6763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6770(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6784(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6824(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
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
	p = m.Env.PyCMethod_New(m, o+868528, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6834(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn6841(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn6839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6907(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1014404+f<<2)+756))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6984(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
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
	p = m.Env.PyCMethod_New(m, o+871024, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7018(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7019(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn7072(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+871888, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7142(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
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
	p = m.Env.PyCMethod_New(m, o+872832, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7217(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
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
	p = m.Env.PyCMethod_New(m, o+873776, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7252(m *base.Module) int32 {
	a := m.M
	var g, b, c, d, h, i, e, f int32
	var j int64
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	d = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = d
	if d == 0 {
		goto a
	}
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = m.G1
	e = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))) = e
	if e != 0 {
		f = 0
		goto b
	}
a:
	f = -1
b:
	m.G0 = b + 16
	return f
}
func Fn7305(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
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
	p = m.Env.PyCMethod_New(m, o+874992, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7319(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7323(m, b, l1)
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
	x = m.G24
	c = base.B2i32(l1 == x)
	goto a
}
func Fn7397(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+876544, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7418(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7420(m, b, l1)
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
	x = m.G24
	c = base.B2i32(l1 == x)
	goto a
}
func Fn7499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn7506(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7521(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1019092+f<<2)+1504))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn7544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7575(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+879200, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7588(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7585(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn7713(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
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
	p = m.Env.PyCMethod_New(m, o+880464, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7786(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+881408, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7800(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7805(m, b, l1)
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
	x = m.G24
	c = base.B2i32(l1 == x)
	goto a
}
func Fn7868(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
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
	p = m.Env.PyCMethod_New(m, o+882400, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn7945(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7960(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1023236+f<<2)+3124))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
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
func Fn7977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1023236+f<<2)+3160))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn7982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1023236+f<<2)+3196))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8041(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+885984, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8060(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8064(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, d, e, g, h, i, j, k, l, n, o int32
	var p float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G26
	if b != f {
		l = m.G10
		if b != l {
			o = m.Env.PyNumber_TrueDivide(m, l0, l1)
			a = m.M
			return o
		}
		p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		n = m.Env.PyFloat_FromDouble(m, base.F64_div(p, base.F64_convert_i32_u(l2)))
		a = m.M
		return n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c&-8 != 8 {
		h = m.G26
		i = *(*int32)(unsafe.Add(a, uint32(h)+48))
		j = *(*int32)(unsafe.Add(a, uint32(i)+120))
		k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c&3 != 0 {
		e = 0 - d
	} else {
		e = d
	}
	g = m.Env.PyFloat_FromDouble(m, base.F64_div(base.F64_convert_i32_s(e), base.F64_convert_i32_u(l2)))
	a = m.M
	return g
}
func Fn8180(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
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
	p = m.Env.PyCMethod_New(m, o+887296, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8220(m *base.Module, l0 int32, l1 int32) {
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
func Fn8259(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+888240, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn8344(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1028580+f<<2)+2472))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1028580+f<<2)+2508))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8447(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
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
	p = m.Env.PyCMethod_New(m, o+892224, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8479(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, c, d, j, k, l, n, e, f, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	j = m.G1
	k = Fn8464(m, j+1028736)
	a = m.M
	if k < d {
		g = d
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	o = Fn8310(m, e, b+12, -2147483647, f)
	a = m.M
	g = o
b:
	m.G0 = b + 16
	return g
}
func Fn8480(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8478(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn8594(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1031220+f<<2)+1736))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1031220+f<<2)+1772))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1031220+f<<2)+1808))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8674(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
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
	p = m.Env.PyCMethod_New(m, o+896480, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn8786(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8801(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1033124+f<<2)+uint32(_consts[145])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1033124+f<<2)+uint32(_consts[147])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8893(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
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
	p = m.Env.PyCMethod_New(m, o+902272, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8898(m *base.Module, l0 int32) int32 {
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
	d = Fn8896(m, b)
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
func Fn8910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8936(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8942(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1039108+f<<2)+2644))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1039108+f<<2)+2680))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9208(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+905648, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9259(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G18
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G17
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
	p = m.G18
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
func Fn9269(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G18
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G17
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
	p = m.G18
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
func Fn9394(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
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
	p = m.Env.PyCMethod_New(m, o+906928, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9417(m *base.Module) int32 {
	a := m.M
	var h, b, c, i, d, e, j, f, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))) = f
	if f != 0 {
		g = 0
		goto b
	}
a:
	g = -1
b:
	m.G0 = b + 16
	return g
}
func Fn9460(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+907952, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn9519(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9596(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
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
	p = m.Env.PyCMethod_New(m, o+910320, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9613(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn9611(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, d, e, g, h, i, j, k, l, n, o int32
	var p float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G26
	if b != f {
		l = m.G10
		if b != l {
			o = m.Env.PyNumber_TrueDivide(m, l0, l1)
			a = m.M
			return o
		}
		p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		n = m.Env.PyFloat_FromDouble(m, base.F64_mul(p, float64(0.125)))
		a = m.M
		return n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c&-8 != 8 {
		h = m.G26
		i = *(*int32)(unsafe.Add(a, uint32(h)+48))
		j = *(*int32)(unsafe.Add(a, uint32(i)+120))
		k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c&3 != 0 {
		e = 0 - d
	} else {
		e = d
	}
	g = m.Env.PyFloat_FromDouble(m, base.F64_mul(base.F64_convert_i32_s(e), float64(0.125)))
	a = m.M
	return g
}
func Fn9655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn9684(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1043908+f<<2)+uint32(_consts[160])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1043908+f<<2)+uint32(_consts[162])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1043908+f<<2)+uint32(_consts[164])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1043908+f<<2)+uint32(_consts[166])))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9758(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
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
	p = m.Env.PyCMethod_New(m, o+914208, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, c, k, l, n, d, o, e int32
	var p float64
	f = m.G18
	if l0 == l1 {
		e = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = m.G26
	if b != g {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	i = m.G17
	j = m.G18
	if h&1 != 0 {
		goto c
	}
	c = i
d:
	return c
a:
	return e
b:
	k = m.G10
	if b != k {
		goto e
	}
	p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = m.G17
	n = m.G18
	if base.F64_eq(p, float64(0)) != 0 {
		goto f
	}
	d = l
g:
	return d
c:
	c = j
	goto d
e:
	o = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	e = o
	goto a
f:
	d = n
	goto g
}
func Fn9858(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn9856(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn9959(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10014(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+916576, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn10081(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1049380+f<<2)+1384))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1049380+f<<2)+1456))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1049380+f<<2)+1564))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1049380+f<<2)+1600))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10177(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+919808, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn10306(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10321(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12782)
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
	k = m.G20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+51519)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1051076+f<<2)+2992))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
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
func Fn10338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1051076+f<<2)+3028))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1051076+f<<2)+3064))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1051076+f<<2)+3172))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10407(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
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
	p = m.Env.PyCMethod_New(m, o+924192, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10426(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn10430(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn10460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, d, e, g, h, i, j, k, l, n, o int32
	var p float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G26
	if b != f {
		l = m.G10
		if b != l {
			o = m.Env.PyNumber_TrueDivide(m, l0, l1)
			a = m.M
			return o
		}
		p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		n = m.Env.PyFloat_FromDouble(m, base.F64_div(p, base.F64_convert_i32_u(l2)))
		a = m.M
		return n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c&-8 != 8 {
		h = m.G26
		i = *(*int32)(unsafe.Add(a, uint32(h)+48))
		j = *(*int32)(unsafe.Add(a, uint32(i)+120))
		k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c&3 != 0 {
		e = 0 - d
	} else {
		e = d
	}
	g = m.Env.PyFloat_FromDouble(m, base.F64_div(base.F64_convert_i32_s(e), base.F64_convert_i32_u(l2)))
	a = m.M
	return g
}
func Fn10540(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+925328, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10588(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn10604(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn10618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn10625(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1055396+f<<2)+1600))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1055396+f<<2)+1636))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10709(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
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
	p = m.Env.PyCMethod_New(m, o+928320, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10829(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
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
	p = m.Env.PyCMethod_New(m, o+929728, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10842(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn10841(m, b, l1)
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
	x = m.G24
	c = base.B2i32(l1 == x)
	goto a
}
func Fn10848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1057828+f<<2)+1072))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1057828+f<<2)+1108))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn10964(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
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
	p = m.Env.PyCMethod_New(m, o+931344, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11050(m *base.Module, l0 int32, l1 int32) {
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
func Fn11065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11072(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1059060+f<<2)+1396))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1059060+f<<2)+1432))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11150(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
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
	p = m.Env.PyCMethod_New(m, o+934176, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11197(m *base.Module, l0 int32) int32 {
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
		l = Fn11069(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G9
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+54900)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn11250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11257(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1060628+f<<2)+964))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1060628+f<<2)+1000))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11330(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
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
	p = m.Env.PyCMethod_New(m, o+936768, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11346(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11349(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn11391(m *base.Module, l0 int32, l1 int32) {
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
func Fn11405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11412(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1061780+f<<2)+1808))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1061780+f<<2)+1844))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12857)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12813)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11472(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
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
	p = m.Env.PyCMethod_New(m, o+938960, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11567(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12857)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12813)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1063716+f<<2)+2464))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1063716+f<<2)+2536))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1063716+f<<2)+2644))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1063716+f<<2)+2680))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn11649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12857)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12813)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11661(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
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
	p = m.Env.PyCMethod_New(m, o+942704, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11700(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11703(m, b, l1)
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
	w = m.G24
	c = base.B2i32(l1 == w)
	goto a
}
func Fn11809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12857)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12813)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11821(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[201])))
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
	p = m.Env.PyCMethod_New(m, o+944080, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11847(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11852(m, b, l1)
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
	x = m.G24
	c = base.B2i32(l1 == x)
	goto a
}
