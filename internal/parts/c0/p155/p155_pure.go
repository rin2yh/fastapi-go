//go:build !arm64 && !amd64

package p155

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p154"
	"unsafe"
)

func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G22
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
func Fn343(m *base.Module, l0 int32) {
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
	if t != r+38 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+896628+e<<2+1532))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn350(m *base.Module, l0 int32) {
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
	if t != r+40 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+896628+e<<2+1568))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G22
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
func Fn469(m *base.Module, l0 int32) {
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
	if t != r+77 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+900452+e<<2)+uint32(_consts[3]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn474(m *base.Module, l0 int32) {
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
	if t != r+79 {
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
	*(*int32)(unsafe.Add(a, uint32(n+900452+e<<2)+uint32(_consts[5]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn368(m, b)
	a = m.M
	Fn368(m, i)
	a = m.M
	Fn368(m, j)
	a = m.M
	Fn368(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn553(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30434
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+59554, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn556(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 123923
	goto k
}
func Fn575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, n, A, c, f, B, o, g, p, q, r, s, d, C, t int32
	var h, i, j, D, E, k, u, F, G, H, I, J, e, K, v, w int32
	var L, N, b, x, l int32
	y = m.G5
	if l0 == y {
		goto c
	}
	z = m.G31
	if l0 == l1 {
		l = z
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G36
	if n != A {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != f {
		goto f
	}
	d = int32(uint32(c) >> 3)
g:
	C = m.G31
	if d == 0 {
		b = C
		goto a
	}
	if d == 1 {
		goto h
	}
	t = d<<2 + 8
	h = l1 + t
	i = l0 + t
	j = d
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	k = D - E
	if uint32(j) < 2 {
		e = k
		goto d
	}
	u = -4
	if k == 0 {
		h = h + u
		i = i + u
		j = j + -1
		goto i
	}
	e = k
d:
	K = m.G31
	if e == 0 {
		b = K
		goto a
	}
	if c&2 != 0 {
		goto j
	}
	v = e
k:
	w = v
l:
	L = m.G31
	if w < 1 {
		b = L
		goto a
	}
m:
	N = m.G30
	b = N
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		l = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	return b
b:
	return l
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = I - J
	goto d
c:
	H = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	l = H
	goto b
e:
	F = m.G35
	if n != F {
		goto c
	}
	G = Fn587(m, l0, l1)
	a = m.M
	return G
f:
	B = m.G31
	o = 3
	g = c & o
	p = f & o
	if uint32(p) < uint32(g) {
		b = B
		goto a
	}
	if uint32(g) < uint32(p) {
		goto m
	}
	q = 3
	r = int32(uint32(c) >> (uint(q) % 32))
	s = (r - int32(uint32(f)>>(uint(q)%32))) * (1 - g)
	if s != 0 {
		w = s
		goto l
	}
	d = r
	goto g
j:
	v = 0 - e
	goto k
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, e, s, t, u, f, g, v, h, w, i, x, j, y, k int32
	var c, l, z, A, n, B, o, C, D, p int32
	var q, d, E float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = m.G35
	if b != r {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = base.F64_convert_i32_s(s * (1 - e&3))
c:
	E = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = m.Env.PyFloat_FromDouble(m, base.F64_mul(d, E))
	a = m.M
	return u
d:
	return p
b:
	p = 0
	goto d
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		goto a
	}
	v = m.G41
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if v != h {
		p = h
		goto d
	}
	w = m.G41
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i {
		goto a
	}
	x = m.G41
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	if j != 0 {
		goto a
	}
	y = m.G41
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if k == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(l) {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l1, z*(1-l&3))
	a = m.M
	return A
g:
	q = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(q, float64(-1)) != 0 {
		d = q
		goto c
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		goto b
	}
	d = float64(-1)
	goto c
e:
	D = m.G1
	Fn522(m, l0, l1, D+123304, l2)
	a = m.M
	goto b
h:
	n = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if n != -1 {
		o = n
		goto i
	}
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B != 0 {
		goto b
	}
	o = -1
i:
	C = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l1, o)
	a = m.M
	return C
}
func Fn673(m *base.Module, l0 int32) int32 {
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
	t = m.G36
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
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 20001
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+30179, c)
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
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G22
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
func Fn990(m *base.Module, l0 int32) {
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
	if t != r+405 {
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
	*(*int32)(unsafe.Add(a, uint32(n+907492+e<<2+1036))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1006(m *base.Module, l0 int32) {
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
	if t != r+411 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+907492+e<<2+1144))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1011(m *base.Module, l0 int32) {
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
	if t != r+413 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+907492+e<<2+1180))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1016(m *base.Module, l0 int32) {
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
	if t != r+415 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+907492+e<<2+1216))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G22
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
func Fn1331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+261328+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn1386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G22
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
func Fn1459(m *base.Module, l0 int32) {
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
	if t != r+677 {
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
	*(*int32)(unsafe.Add(a, uint32(n+910484+e<<2+2744))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn1339(m, b)
	a = m.M
	Fn1339(m, i)
	a = m.M
	Fn1339(m, j)
	a = m.M
	Fn1339(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn1520(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30434
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+59554, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn1526(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 123923
	goto k
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+271744+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn1655(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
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
	return
}
func Fn1657(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = m.G22
	v = m.G63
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
	x = m.G22
	y = m.G63
	if l1 != 0 {
		goto h
	}
	h = x
i:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	b = Fn1631(m, c, d+12, -2147483647)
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
func Fn1722(m *base.Module, l0 int32) {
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
	if t != r+818 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+913364+e<<2+888))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1757(m *base.Module, l0 int32) {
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
	if t != r+832 {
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
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+913364+e<<2+1140))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1932(m *base.Module, l0 int32) {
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
	if t != r+984 {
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
	*(*int32)(unsafe.Add(a, uint32(n+915396+e<<2+616))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2092(m *base.Module, l0 int32) {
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
	if t != r+1067 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+916132+e<<2+880))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+285728+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn2142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+916132+l<<2)+808))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	g = Fn2138(m, E, D+1071, F, b, r, r, G)
	a = m.M
	if g == 0 {
		c = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = b
		z = g
		goto d
	}
	d = g
a:
	return d
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
b:
	u = m.G1
	Fn2018(m, u+36341, 102, u+2191)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 0
	if w != 0 {
		d = x
		goto a
	}
	y = c
	z = x
	goto d
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)+152))
	n = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	c = q
	goto b
}
func Fn2198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G22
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
func Fn2222(m *base.Module, l0 int32) {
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
	if t != r+1155 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+917092+e<<2+640))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+289760+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn2266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = m.G22
	v = m.G63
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
	x = m.G22
	y = m.G63
	if l1 != 0 {
		goto h
	}
	h = x
i:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	b = Fn2369(m, c, d+12, -2147483647)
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
func Fn2538(m *base.Module, l0 int32) {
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
	if t != r+1247 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+917812+e<<2+3964))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2614(m *base.Module, l0 int32) {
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
	if t != r+1277 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+917812+e<<2)+uint32(_consts[24]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2649(m *base.Module, l0 int32) {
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
	if t != r+1291 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+917812+e<<2)+uint32(_consts[26]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2764(m *base.Module, l0 int32) {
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
	if t != r+1337 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+917812+e<<2)+uint32(_consts[28]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2799(m *base.Module, l0 int32) {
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
	if t != r+1351 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+917812+e<<2)+uint32(_consts[30]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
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
	if t != r+1353 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+917812+e<<2)+uint32(_consts[32]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2809(m *base.Module, l0 int32) {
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
	if t != r+1355 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+917812+e<<2)+uint32(_consts[34]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, B, k, b, C, l, n, o, p, q, g, r, s, D, h, f int32
	var d, E, i, t, j, u, v, e, w, x, y, z, c int32
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	if l2 != 0 {
		goto e
	}
	k = l0
f:
	b = m.Env.PyImport_GetModule(m, k)
	a = m.M
	if b == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = m.Env.PyObject_HasAttrWithError(m, b, C)
	a = m.M
	if l != 0 {
		goto h
	}
	n = 6
i:
	if l == -1 {
		goto j
	}
	o = n
k:
	switch o {
	default:
		c = b
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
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
		goto o
	}
	e = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = e
		goto a
	}
	y = f
	z = e
	goto d
g:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D != 0 {
		c = 0
		goto a
	}
	goto b
e:
	k = l2
	goto f
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = 0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = 0
	if q == g {
		y = b
		z = g
		goto d
	}
	c = g
	goto a
h:
	n = 0
	goto i
j:
	o = 5
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
p:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, B, f, d, l3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = j
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn3339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, B, k, b, C, l, n, o, p, q, g, r, s, D, h, f int32
	var d, E, i, t, j, u, v, e, w, x, y, z, c int32
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[36])))
	if l2 != 0 {
		goto e
	}
	k = l0
f:
	b = m.Env.PyImport_GetModule(m, k)
	a = m.M
	if b == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = m.Env.PyObject_HasAttrWithError(m, b, C)
	a = m.M
	if l != 0 {
		goto h
	}
	n = 6
i:
	if l == -1 {
		goto j
	}
	o = n
k:
	switch o {
	default:
		c = b
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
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
		goto o
	}
	e = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = e
		goto a
	}
	y = f
	z = e
	goto d
g:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D != 0 {
		c = 0
		goto a
	}
	goto b
e:
	k = l2
	goto f
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = 0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = 0
	if q == g {
		y = b
		z = g
		goto d
	}
	c = g
	goto a
h:
	n = 0
	goto i
j:
	o = 5
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
p:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, B, f, d, l3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = j
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn3546(m *base.Module, l0 int32) {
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
	if t != r+2074 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+926020+e<<2+2204))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3566(m *base.Module, l0 int32) {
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
	if t != r+2082 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+926020+e<<2+2348))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+313520+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn3935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4111(m *base.Module, l0 int32) {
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
	if t != r+2411 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+929780+e<<2+2604))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4535(m *base.Module, l0 int32) {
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
	if t != r+2718 {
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
	*(*int32)(unsafe.Add(a, uint32(n+932916+e<<2+2084))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4560(m *base.Module, l0 int32) {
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
	if t != r+2728 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+932916+e<<2+2264))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4575(m *base.Module, l0 int32) {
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
	if t != r+2734 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+932916+e<<2+2372))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4610(m *base.Module, l0 int32) {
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
	if t != r+2748 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+932916+e<<2+2624))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4615(m *base.Module, l0 int32) {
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
	if t != r+2750 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+932916+e<<2+2660))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4620(m *base.Module, l0 int32) {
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
	if t != r+2752 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+932916+e<<2+2696))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+932916+l<<2)+2732))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	g = Fn4676(m, E, D+2790, F, b, r, r, G)
	a = m.M
	if g == 0 {
		c = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = b
		z = g
		goto d
	}
	d = g
a:
	return d
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
b:
	u = m.G1
	Fn4407(m, u+35491, 602, u+2647)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 0
	if w != 0 {
		d = x
		goto a
	}
	y = c
	z = x
	goto d
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)+152))
	n = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	c = q
	goto b
}
func Fn4761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+932916+l<<2)+2768))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	g = Fn4676(m, E, D+2791, F, b, r, r, G)
	a = m.M
	if g == 0 {
		c = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = b
		z = g
		goto d
	}
	d = g
a:
	return d
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
b:
	u = m.G1
	Fn4407(m, u+92569, 614, u+2647)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 0
	if w != 0 {
		d = x
		goto a
	}
	y = c
	z = x
	goto d
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)+152))
	n = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	c = q
	goto b
}
func Fn4865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+348720+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5121(m *base.Module, l0 int32) {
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
	if t != r+3128 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+936884+e<<2+2080))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5131(m *base.Module, l0 int32) {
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
	if t != r+3132 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+936884+e<<2+2152))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5136(m *base.Module, l0 int32) {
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
	if t != r+3134 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+936884+e<<2+2188))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5141(m *base.Module, l0 int32) {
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
	if t != r+3136 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+936884+e<<2+2224))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5151(m *base.Module, l0 int32) {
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
	if t != r+3140 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+936884+e<<2+2296))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5564(m *base.Module, l0 int32) {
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
	if t != r+3450 {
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
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1256))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5569(m *base.Module, l0 int32) {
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
	if t != r+3452 {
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
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1292))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5574(m *base.Module, l0 int32) {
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
	if t != r+3454 {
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
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1328))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5579(m *base.Module, l0 int32) {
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
	if t != r+3456 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1364))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5584(m *base.Module, l0 int32) {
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
	if t != r+3458 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1400))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5599(m *base.Module, l0 int32) {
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
	if t != r+3464 {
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
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1508))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5609(m *base.Module, l0 int32) {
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
	if t != r+3468 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1580))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5614(m *base.Module, l0 int32) {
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
	if t != r+3470 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1616))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5619(m *base.Module, l0 int32) {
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
	if t != r+3472 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1652))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5624(m *base.Module, l0 int32) {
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
	if t != r+3474 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+940180+e<<2+1688))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+362208+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn5671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5849(m *base.Module, l0 int32) {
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
	if t != r+3631 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+941956+e<<2+1068))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, p, c, h, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l2 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+374560+g<<2)))
	b = m.Env.PyUnicode_New(m, l1, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l1 {
		goto c
	}
	p = 0
	c = p
	h = p
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = h + 4
	if v != 24 {
		c = u
		h = v
		goto k
	}
	return b
a:
	return 0
e:
	g = l2
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn6211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6650(m *base.Module, l0 int32) {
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
	if t != r+4140 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+947524+e<<2+1152))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6660(m *base.Module, l0 int32) {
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
	if t != r+4144 {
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
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+947524+e<<2+1224))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6665(m *base.Module, l0 int32) {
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
	if t != r+4146 {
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
	if w != 32 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+947524+e<<2+1260))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6670(m *base.Module, l0 int32) {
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
	if t != r+4148 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+947524+e<<2+1296))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6858(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = m.G22
	v = m.G63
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
	x = m.G22
	y = m.G63
	if l1 != 0 {
		goto h
	}
	h = x
i:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	b = Fn6824(m, c, d+12, -2147483647)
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
func Fn7019(m *base.Module, l0 int32) {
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
	if t != r+4311 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+948980+e<<2+2244))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+952164+l<<2)+800))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	g = Fn7314(m, E, D+4550, F, b, r, r, G)
	a = m.M
	if g == 0 {
		c = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = b
		z = g
		goto d
	}
	d = g
a:
	return d
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
b:
	u = m.G1
	Fn7208(m, u+10547, 28, u+2397)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 0
	if w != 0 {
		d = x
		goto a
	}
	y = c
	z = x
	goto d
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)+152))
	n = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	c = q
	goto b
}
func Fn7318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+952164+l<<2)+836))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	g = Fn7314(m, E, D+4551, F, b, r, r, G)
	a = m.M
	if g == 0 {
		c = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = b
		z = g
		goto d
	}
	d = g
a:
	return d
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
b:
	u = m.G1
	Fn7208(m, u+89412, 43, u+2397)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 0
	if w != 0 {
		d = x
		goto a
	}
	y = c
	z = x
	goto d
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)+152))
	n = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	c = q
	goto b
}
func Fn7321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+952164+l<<2)+872))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	g = Fn7314(m, E, D+4552, F, b, r, r, G)
	a = m.M
	if g == 0 {
		c = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = b
		z = g
		goto d
	}
	d = g
a:
	return d
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
b:
	u = m.G1
	Fn7208(m, u+10346, 55, u+2397)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 0
	if w != 0 {
		d = x
		goto a
	}
	y = c
	z = x
	goto d
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)+152))
	n = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	c = q
	goto b
}
func Fn7505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+408912+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn7681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8498(m *base.Module) int32 {
	a := m.M
	var s, b, i, d, c, t, u, v, w, x, y, z, A, B, j, k int32
	var f, C, D, E, F, l, n, o, g, p, h, q, r, e int32
	s = m.G0
	b = s - 48
	m.G0 = b
	i = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		e = i
		goto a
	}
	c = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	j = Fn8508(m, b+12, b+16, z, A, B, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = j
	if j == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	f = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	l = Fn8508(m, b+8, b+16, D, E, F, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = l
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		e = 0
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	g = 0
	if o == g {
		r = g
		goto c
	}
	e = g
a:
	m.G0 = b + 48
	return e
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		e = i
		goto a
	}
	h = -1
	q = p + h
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		e = h
		goto a
	}
	r = h
	goto c
}
func Fn8644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G22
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
func Fn8781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+439616+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn8948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn9300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+459040+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn9331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn8899(m, b)
	a = m.M
	Fn8899(m, i)
	a = m.M
	Fn8899(m, j)
	a = m.M
	Fn8899(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn9329(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30434
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+59554, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn9332(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 123923
	goto k
}
func Fn9539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+470480+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn9691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn9711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn9553(m, b)
	a = m.M
	Fn9553(m, i)
	a = m.M
	Fn9553(m, j)
	a = m.M
	Fn9553(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn9709(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30434
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+59554, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn9712(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 123923
	goto k
}
func Fn9818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+475728+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn9909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+477888+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+484272+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn10575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+497920+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn10594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+515216+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn11107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+525136+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn11486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn11306(m, b)
	a = m.M
	Fn11306(m, i)
	a = m.M
	Fn11306(m, j)
	a = m.M
	Fn11306(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn11501(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30434
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+59554, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn11500(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 123923
	goto k
}
func Fn11522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, k, b, C, l, n, o, p, q, g, r, s, D, h, f int32
	var d, E, i, t, j, u, v, e, w, x, y, z, c int32
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	if l2 != 0 {
		goto e
	}
	k = l0
f:
	b = m.Env.PyImport_GetModule(m, k)
	a = m.M
	if b == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = m.Env.PyObject_HasAttrWithError(m, b, C)
	a = m.M
	if l != 0 {
		goto h
	}
	n = 6
i:
	if l == -1 {
		goto j
	}
	o = n
k:
	switch o {
	default:
		c = b
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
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
		goto o
	}
	e = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = e
		goto a
	}
	y = f
	z = e
	goto d
g:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D != 0 {
		c = 0
		goto a
	}
	goto b
e:
	k = l2
	goto f
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = 0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = 0
	if q == g {
		y = b
		z = g
		goto d
	}
	c = g
	goto a
h:
	n = 0
	goto i
j:
	o = 5
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
p:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, B, f, d, int32(1))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = j
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn11635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+534640+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn11642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+546064+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn11941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+985988+l<<2)+2384))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	g = Fn11910(m, E, D+7250, F, b, r, r, G)
	a = m.M
	if g == 0 {
		c = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = b
		z = g
		goto d
	}
	d = g
a:
	return d
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
b:
	u = m.G1
	Fn11698(m, u+116084, 698, u+1714)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 0
	if w != 0 {
		d = x
		goto a
	}
	y = c
	z = x
	goto d
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)+152))
	n = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	c = q
	goto b
}
func Fn11947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, b, o, p, q, f, r, s, t, u, g, c, h, i, j int32
	var d, v, k, w, l int32
	e = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch p {
	case 0:
		goto e
	case 1:
		goto f
	default:
		l = e
	}
g:
	m.G0 = b + 16
	return l
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = w
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11712(m, l0)
	a = m.M
	goto d
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if v == 0 {
		goto a
	}
	k = m.G1
	Fn11914(m)
	a = m.M
	Fn11698(m, k+81462, d, k+1714)
	a = m.M
	goto a
f:
	if l2 != 0 {
		goto h
	}
	d = 744
	goto b
e:
	q = m.G5
	if l2 == q {
		goto i
	}
	f = 743
	if l2 == 0 {
		d = f
		goto b
	}
	r = m.G1
	s = m.G10
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+78268)
	a = m.M
	d = f
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = Fn11913(m, l0, u, b+12)
	a = m.M
	if g == 1 {
		goto j
	}
	if g == 0 {
		goto a
	}
	d = 744
	goto b
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < j {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto a
}
func Fn12196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+557568+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn12213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+567696+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn12582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn12417(m, b)
	a = m.M
	Fn12417(m, i)
	a = m.M
	Fn12417(m, j)
	a = m.M
	Fn12417(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn12603(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30434
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+59554, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn12606(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 123923
	goto k
}
func Fn12762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+584480+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn12825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112])))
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
func Fn12965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13063(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = m.G41
	x = m.G5
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, x)
	a = m.M
	if w != h {
		p = h
		goto d
	}
	y = m.G41
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i {
		goto a
	}
	z = m.G41
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	if j != 0 {
		goto a
	}
	A = m.G41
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
	Fn13036(m, l0, G, F+123304)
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
func Fn13148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G22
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
func Fn13334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+616544+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn13501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+620144+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn13625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13829(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = m.G22
	v = m.G63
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
	x = m.G22
	y = m.G63
	if l1 != 0 {
		goto h
	}
	h = x
i:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	b = Fn13804(m, c, d+12, -2147483647)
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
func Fn13942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, b int32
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	b = 0
a:
	return b
}
func Fn14074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn14149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, p, c, h, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l2 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+634064+g<<2)))
	b = m.Env.PyUnicode_New(m, l1, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l1 {
		goto c
	}
	p = 0
	c = p
	h = p
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = h + 4
	if v != 20 {
		c = u
		h = v
		goto k
	}
	return b
a:
	return 0
e:
	g = l2
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn14291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn14192(m, b)
	a = m.M
	Fn14192(m, i)
	a = m.M
	Fn14192(m, j)
	a = m.M
	Fn14192(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn14284(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30434
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+59554, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn14283(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 123923
	goto k
}
func Fn14371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+642208+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+63051)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn14373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn14402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[113])))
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
func Fn14406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
