//go:build !arm64 && !amd64

package p140

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p139"
	"unsafe"
)

func Fn234(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn271(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn272(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn272(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn546(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn547(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn547(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G23
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+10099)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G10
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G10
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn833(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn834(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn834(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn1038(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+455 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+759572+e<<2+2868))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1043(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+457 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+759572+e<<2+2904))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1048(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+459 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+759572+e<<2+2940))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1062(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1063(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1063(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn1245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn1310(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+625 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+762676+e<<2+2416))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1324(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1325(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1325(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn1376(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, b, s, t, h, u, v, w, x, y, z, e, i, j, f int32
	var k, A, B, C, D, E, g, l, n, o, d int32
	var p, q float64
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = m.G26
	if s != t {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(h) {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(u*(1-h&3)))
	a = m.M
	e = v
c:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i <= 1073741823 {
		goto g
	}
	d = 0
a:
	m.G0 = c + 16
	return d
d:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		d = g
		goto a
	}
	o = g
	goto d
h:
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 9865
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G13
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+18373, c)
	a = m.M
	goto b
e:
	y = m.Env.PyNumber_Check(m, b)
	a = m.M
	if y == 0 {
		goto h
	}
	z = m.Env.PyNumber_Float(m, b)
	a = m.M
	e = z
	goto c
f:
	p = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(p, float64(-1)) != 0 {
		q = p
		goto i
	}
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w != 0 {
		goto b
	}
	q = float64(-1)
i:
	x = m.Env.PyFloat_FromDouble(m, q)
	a = m.M
	e = x
	goto c
g:
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = 0
	if j == f {
		o = f
		goto d
	}
	d = f
	goto a
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn1500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn1524(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+768 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+765220+e<<2+364))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1533(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1534(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1534(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn1618(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+821 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+765668+e<<2+624))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1627(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1628(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1628(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1707(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1708(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1708(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn1816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn1847(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+924 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+767428+e<<2)+uint32(_consts[7]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1856(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1857(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1857(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2070(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2071(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2071(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2150(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2151(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2151(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2212(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, f, p, q, r, e, g, s, t, h, b, u, v, w, x int32
	var y, z, A, B, C, D, d, i, j, k, l, n int32
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	o = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f {
		goto d
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = f + 1
d:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = t
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.Env.PyDict_SetItem(m, b, v, x)
	a = m.M
	if y < 0 {
		goto b
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
a:
	n = m.G1
	Fn2215(m, n+68628, 1074, n+741)
	a = m.M
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn2280(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1197 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+773492+e<<2+3424))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2295(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2296(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2296(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn2504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn2528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2529(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2530(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2530(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn2655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2656(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2657(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2657(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn2804(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1462 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+778756+e<<2+2164))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2813(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2814(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2814(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn2966(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, b, s, t, h, u, v, w, x, y, z, e, i, j, f int32
	var k, A, B, C, D, E, g, l, n, o, d int32
	var p, q float64
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = m.G26
	if s != t {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(h) {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(u*(1-h&3)))
	a = m.M
	e = v
c:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i <= 1073741823 {
		goto g
	}
	d = 0
a:
	m.G0 = c + 16
	return d
d:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		d = g
		goto a
	}
	o = g
	goto d
h:
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 9865
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G13
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+18373, c)
	a = m.M
	goto b
e:
	y = m.Env.PyNumber_Check(m, b)
	a = m.M
	if y == 0 {
		goto h
	}
	z = m.Env.PyNumber_Float(m, b)
	a = m.M
	e = z
	goto c
f:
	p = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(p, float64(-1)) != 0 {
		q = p
		goto i
	}
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w != 0 {
		goto b
	}
	q = float64(-1)
i:
	x = m.Env.PyFloat_FromDouble(m, q)
	a = m.M
	e = x
	goto c
g:
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = 0
	if j == f {
		o = f
		goto d
	}
	d = f
	goto a
}
func Fn3008(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1560 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+781044+e<<2+1020))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3018(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3019(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3019(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn3109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, u, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, u, l0, c)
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
								if l1 == 6 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
									r = *(*int32)(unsafe.Add(a, uint32(q)))
									if 1073741823 < r {
									} else {
										*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
									}
									if l1 == 7 {
									} else {
										s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
										t = *(*int32)(unsafe.Add(a, uint32(s)))
										if 1073741823 < t {
										} else {
											*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn3127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3128(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3129(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3129(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3198(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3199(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3199(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn3291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, s, t, u, v, e, f, g, w, x, h, y, i, z, j int32
	var A, k, l, n, B, o, C, b, D, E, F, G, p int32
	var q, c, H float64
	r = m.G5
	if l1 == r {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = base.F64_convert_i32_s(s * (1 - d&3))
c:
	H = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = m.Env.PyFloat_FromDouble(m, base.F64_mul(c, H))
	a = m.M
	return u
d:
	return p
b:
	p = 0
	goto d
g:
	v = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		goto a
	}
	w = m.G43
	x = m.G5
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, x)
	a = m.M
	if w != h {
		p = h
		goto d
	}
	y = m.G43
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i {
		goto a
	}
	z = m.G43
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	if j != 0 {
		goto a
	}
	A = m.G43
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(n) {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = B * (1 - n&3)
f:
	D = m.G5
	E = m.T0[l].(func(*base.Module, int32, int32) int32)(m, D, b)
	a = m.M
	return E
h:
	q = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(q, float64(-1)) != 0 {
		c = q
		goto c
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		goto b
	}
	c = float64(-1)
	goto c
e:
	F = m.G1
	G = m.G5
	Fn3266(m, l0, G, F+88804)
	a = m.M
	goto b
i:
	o = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if o != -1 {
		b = o
		goto f
	}
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		goto b
	}
	b = -1
	goto f
}
func Fn3333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn3352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3384(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3385(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3385(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn3515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn3583(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1819 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+784916+e<<2+3252))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3592(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3593(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3593(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn3831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3832(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3833(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3833(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn3943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3944(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3945(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3945(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G23
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+10099)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G10
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G10
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn4078(m *base.Module) int32 {
	a := m.M
	var r, b, i, c, d, s, t, u, v, w, x, y, j, e, z, A int32
	var B, C, D, E, k, l, n, g, o, h, p, q, f int32
	r = m.G0
	b = r - 32
	m.G0 = b
	i = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		f = i
		goto a
	}
	d = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	j = Fn4087(m, b+16, b+20, w, x, y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = j
	if j == 0 {
		goto b
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	k = Fn4087(m, b+12, b+20, C, D, E, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = k
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		f = 0
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	g = 0
	if n == g {
		q = g
		goto c
	}
	f = g
a:
	m.G0 = b + 32
	return f
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = q
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		f = i
		goto a
	}
	h = -1
	p = o + h
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		f = h
		goto a
	}
	q = h
	goto c
}
func Fn4099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4100(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4101(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4101(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn4170(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn4171(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn4172(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn4172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn4188(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4228(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4229(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4229(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn4313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn4314(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn4315(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn4316(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn4316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn4331(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4358(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4359(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4359(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn4439(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn4440(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn4441(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn4441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn4455(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4480(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2330 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+793764+e<<2+460))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4489(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4490(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4490(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn4563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4564(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4565(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4565(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4611(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, b, s, t, h, u, v, w, x, y, z, e, i, j, f int32
	var k, A, B, C, D, E, g, l, n, o, d int32
	var p, q float64
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = m.G26
	if s != t {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(h) {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(u*(1-h&3)))
	a = m.M
	e = v
c:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i <= 1073741823 {
		goto g
	}
	d = 0
a:
	m.G0 = c + 16
	return d
d:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		d = g
		goto a
	}
	o = g
	goto d
h:
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 9865
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G13
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+18373, c)
	a = m.M
	goto b
e:
	y = m.Env.PyNumber_Check(m, b)
	a = m.M
	if y == 0 {
		goto h
	}
	z = m.Env.PyNumber_Float(m, b)
	a = m.M
	e = z
	goto c
f:
	p = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(p, float64(-1)) != 0 {
		q = p
		goto i
	}
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w != 0 {
		goto b
	}
	q = float64(-1)
i:
	x = m.Env.PyFloat_FromDouble(m, q)
	a = m.M
	e = x
	goto c
g:
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = 0
	if j == f {
		o = f
		goto d
	}
	d = f
	goto a
}
func Fn4667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn4668(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn4669(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn4670(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn4670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn4685(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4711(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2449 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+794900+e<<2+2760))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4740(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4741(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4741(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn4953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4954(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4955(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4955(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn5037(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn5038(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5039(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn5039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn5053(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5087(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5088(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5088(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5194(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5195(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5195(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn5279(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn5280(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5281(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn5281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn5297(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5332(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2809 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+800052+e<<2+772))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5341(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5342(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5342(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn5438(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn5439(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5440(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn5440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn5455(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5495(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5496(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5496(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn5580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn5581(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn5582(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5583(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn5600(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5647(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5648(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5648(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn5736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn5737(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn5738(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5739(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn5739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn5755(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5781(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3071 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+803012+e<<2+600))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5786(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3073 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+803012+e<<2+636))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5795(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5796(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5796(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn5891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn5892(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn5893(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5894(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn5894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn5911(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5953(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3160 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+803732+e<<2+1144))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5968(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3166 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+803732+e<<2+1252))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5977(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5978(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5978(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn6005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn6082(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn6083(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn6084(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn6084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn6100(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn6127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn6128(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6129(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6129(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn6196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn6197(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn6198(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn6199(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn6199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn6216(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn6244(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6245(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6245(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn6346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn6347(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn6348(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn6349(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn6349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn6366(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn6498(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6499(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6499(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn6539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 39158
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn6697(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 39186
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn6698(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn6699(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn6699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn6715(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn6753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn6754(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6755(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6755(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn6804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn6956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn6974(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn6960(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, g, w, x, y, h, c, i, b, f, z, A int32
	var j, B, C, e, k, l, n, o, p, q, r int32
	_ = C
	s = m.G0
	d = s - 16
	m.G0 = d
	t = m.G5
	if l0 != t {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	if l2 != 0 {
		goto a
	}
e:
	u = m.G37
	v = m.G76
	if l1 != 0 {
		goto f
	}
	g = u
g:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	m.Env.PyErr_SetNone(m, w)
	a = m.M
a:
	m.G0 = d + 16
	return
d:
	x = m.G37
	y = m.G76
	if l1 != 0 {
		goto h
	}
	h = x
i:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	b = Fn6937(m, c, d+12, -2147483647)
	a = m.M
	if b == i {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)+92))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B == 0 {
		goto l
	}
	C = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
l:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		r = c
		goto c
	}
	goto a
f:
	g = v
	goto g
h:
	h = y
	goto i
c:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
j:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto a
	}
	r = b
	goto c
}
func Fn7016(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3765 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+811844+e<<2+1048))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7028(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3769 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+811844+e<<2+1120))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7078(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3789 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+811844+e<<2+1480))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn7299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn7322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyObject_HasAttrWithError(m, b, B)
	a = m.M
	if k != 0 {
		goto f
	}
	l = 6
g:
	if k == -1 {
		goto h
	}
	n = l
i:
	switch n {
	default:
		c = b
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto m
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = f
	y = e
	goto d
e:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		x = b
		y = g
		goto d
	}
	c = g
	goto a
f:
	l = 0
	goto g
h:
	n = 5
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, A, f, d, int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = j
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn7345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G23
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+10099)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G10
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G10
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn7422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn7500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn7527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn7570(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4106 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+817380+e<<2+2384))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn7869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn7926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn7977(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4345 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+820964+e<<2+3260))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G23
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+10099)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G10
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G10
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn8344(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4559 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+825380+e<<2+972))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G23
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+10099)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G10
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G10
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn8406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn8571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn8861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn8881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn8918(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4877 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+830996+e<<2+2628))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn9222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn9335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn9501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn9562(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+5225 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+836212+e<<2)+uint32(_consts[70]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9567(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+5227 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+836212+e<<2)+uint32(_consts[72]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn9919(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+5432 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+841764+e<<2+1520))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn10121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn10205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn10222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn10311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn10391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
func Fn10456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G37
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn10493(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+5753 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+845652+e<<2+812))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn10538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return
}
