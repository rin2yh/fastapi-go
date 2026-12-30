//go:build !arm64 && !amd64

package p157

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156"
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
func Fn344(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(n+912676+e<<2+1532))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn351(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(n+912676+e<<2+1568))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn471(m *base.Module, l0 int32) {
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
	if t != r+78 {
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
	*(*int32)(unsafe.Add(a, uint32(n+916500+e<<2)+uint32(_consts[3]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn476(m *base.Module, l0 int32) {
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
	if t != r+80 {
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
	*(*int32)(unsafe.Add(a, uint32(n+916500+e<<2)+uint32(_consts[5]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+182512+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn369(m, b)
	a = m.M
	Fn369(m, i)
	a = m.M
	Fn369(m, j)
	a = m.M
	Fn369(m, h)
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
	w = Fn555(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30796
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+60307, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn558(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 125401
	goto k
}
func Fn577(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = Fn589(m, l0, l1)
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
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn524(m, l0, l1, D+124782, l2)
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
func Fn675(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 20158
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+30535, c)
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
func Fn931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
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
func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn993(m *base.Module, l0 int32) {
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
	if t != r+407 {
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
	*(*int32)(unsafe.Add(a, uint32(n+923540+e<<2+1036))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1009(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(n+923540+e<<2+1144))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1014(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(n+923540+e<<2+1180))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1019(m *base.Module, l0 int32) {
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
	if t != r+417 {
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
	*(*int32)(unsafe.Add(a, uint32(n+923540+e<<2+1216))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+262800+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn1390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1464(m *base.Module, l0 int32) {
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
	if t != r+681 {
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
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+926532+e<<2+2744))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1343(m, b)
	a = m.M
	Fn1343(m, i)
	a = m.M
	Fn1343(m, j)
	a = m.M
	Fn1343(m, h)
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
	w = Fn1525(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30796
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+60307, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn1531(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 125401
	goto k
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+273216+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn1636(m, c, d+12, -2147483647)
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
func Fn1728(m *base.Module, l0 int32) {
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
	if t != r+823 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+929412+e<<2+888))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1763(m *base.Module, l0 int32) {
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
	if t != r+837 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+929412+e<<2+1140))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1939(m *base.Module, l0 int32) {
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
	if t != r+990 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+931444+e<<2+616))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2100(m *base.Module, l0 int32) {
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
	if t != r+1074 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+932180+e<<2+880))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+287200+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn2150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+932180+l<<2)+808))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	g = Fn2146(m, E, D+1078, F, b, r, r, G)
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
	Fn2025(m, u+36703, 102, u+2220)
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
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2231(m *base.Module, l0 int32) {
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
	if t != r+1163 {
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
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+933140+e<<2+640))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+291232+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn2275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2407(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn2378(m, c, d+12, -2147483647)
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
func Fn2548(m *base.Module, l0 int32) {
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
	if t != r+1256 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+933860+e<<2+3964))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2624(m *base.Module, l0 int32) {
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
	if t != r+1286 {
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
	*(*int32)(unsafe.Add(a, uint32(n+933860+e<<2)+uint32(_consts[28]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2659(m *base.Module, l0 int32) {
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
	if t != r+1300 {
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
	*(*int32)(unsafe.Add(a, uint32(n+933860+e<<2)+uint32(_consts[30]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2774(m *base.Module, l0 int32) {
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
	if t != r+1346 {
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
	*(*int32)(unsafe.Add(a, uint32(n+933860+e<<2)+uint32(_consts[32]))) = l0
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
	if t != r+1360 {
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
	*(*int32)(unsafe.Add(a, uint32(n+933860+e<<2)+uint32(_consts[34]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2814(m *base.Module, l0 int32) {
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
	if t != r+1362 {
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
	*(*int32)(unsafe.Add(a, uint32(n+933860+e<<2)+uint32(_consts[36]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2819(m *base.Module, l0 int32) {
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
	if t != r+1364 {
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
	*(*int32)(unsafe.Add(a, uint32(n+933860+e<<2)+uint32(_consts[38]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3559(m *base.Module, l0 int32) {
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
	if t != r+2086 {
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
	*(*int32)(unsafe.Add(a, uint32(n+942068+e<<2+2204))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3579(m *base.Module, l0 int32) {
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
	if t != r+2094 {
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
	*(*int32)(unsafe.Add(a, uint32(n+942068+e<<2+2348))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+314992+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn3949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4126(m *base.Module, l0 int32) {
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
	if t != r+2425 {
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
	*(*int32)(unsafe.Add(a, uint32(n+945828+e<<2+2604))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4762(m *base.Module, l0 int32) {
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
	if t != r+2858 {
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
	*(*int32)(unsafe.Add(a, uint32(n+950436+e<<2+2084))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4787(m *base.Module, l0 int32) {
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
	if t != r+2868 {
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
	*(*int32)(unsafe.Add(a, uint32(n+950436+e<<2+2264))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4802(m *base.Module, l0 int32) {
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
	if t != r+2874 {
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
	*(*int32)(unsafe.Add(a, uint32(n+950436+e<<2+2372))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4837(m *base.Module, l0 int32) {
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
	if t != r+2888 {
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
	*(*int32)(unsafe.Add(a, uint32(n+950436+e<<2+2624))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4842(m *base.Module, l0 int32) {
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
	if t != r+2890 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+950436+e<<2+2660))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4847(m *base.Module, l0 int32) {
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
	if t != r+2892 {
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
	*(*int32)(unsafe.Add(a, uint32(n+950436+e<<2+2696))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+950436+l<<2)+2732))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	g = Fn4903(m, E, D+2930, F, b, r, r, G)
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
	Fn4633(m, u+35853, 602, u+2676)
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
func Fn4988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+950436+l<<2)+2768))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	g = Fn4903(m, E, D+2931, F, b, r, r, G)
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
	Fn4633(m, u+93684, 614, u+2676)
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
func Fn5093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+359840+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn5201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5350(m *base.Module, l0 int32) {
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
	if t != r+3270 {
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
	*(*int32)(unsafe.Add(a, uint32(n+954404+e<<2+2080))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5360(m *base.Module, l0 int32) {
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
	if t != r+3274 {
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
	*(*int32)(unsafe.Add(a, uint32(n+954404+e<<2+2152))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5365(m *base.Module, l0 int32) {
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
	if t != r+3276 {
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
	*(*int32)(unsafe.Add(a, uint32(n+954404+e<<2+2188))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5370(m *base.Module, l0 int32) {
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
	if t != r+3278 {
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
	*(*int32)(unsafe.Add(a, uint32(n+954404+e<<2+2224))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5380(m *base.Module, l0 int32) {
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
	if t != r+3282 {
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
	*(*int32)(unsafe.Add(a, uint32(n+954404+e<<2+2296))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5795(m *base.Module, l0 int32) {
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
	if t != r+3594 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1256))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5800(m *base.Module, l0 int32) {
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
	if t != r+3596 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1292))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5805(m *base.Module, l0 int32) {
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
	if t != r+3598 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1328))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5810(m *base.Module, l0 int32) {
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
	if t != r+3600 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1364))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5815(m *base.Module, l0 int32) {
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
	if t != r+3602 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1400))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5830(m *base.Module, l0 int32) {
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
	if t != r+3608 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1508))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5840(m *base.Module, l0 int32) {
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
	if t != r+3612 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1580))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5845(m *base.Module, l0 int32) {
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
	if t != r+3614 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1616))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5850(m *base.Module, l0 int32) {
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
	if t != r+3616 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1652))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5855(m *base.Module, l0 int32) {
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
	if t != r+3618 {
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
	*(*int32)(unsafe.Add(a, uint32(n+957700+e<<2+1688))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+373328+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn5902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6081(m *base.Module, l0 int32) {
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
	if t != r+3776 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+959476+e<<2+1068))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6886(m *base.Module, l0 int32) {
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
	if t != r+4289 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965044+e<<2+1152))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6896(m *base.Module, l0 int32) {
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
	if t != r+4293 {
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
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965044+e<<2+1224))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6901(m *base.Module, l0 int32) {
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
	if t != r+4295 {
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
	if w != 32 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965044+e<<2+1260))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6906(m *base.Module, l0 int32) {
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
	if t != r+4297 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965044+e<<2+1296))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn7060(m, c, d+12, -2147483647)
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
func Fn7256(m *base.Module, l0 int32) {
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
	if t != r+4461 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+966500+e<<2+2244))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+969684+l<<2)+836))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	g = Fn7552(m, E, D+4702, F, b, r, r, G)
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
	Fn7445(m, u+90482, 43, u+2426)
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
func Fn7559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+969684+l<<2)+872))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	g = Fn7552(m, E, D+4703, F, b, r, r, G)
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
	Fn7445(m, u+10375, 55, u+2426)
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
func Fn7673(m *base.Module, l0 int32) {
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
	if t != r+4788 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+970644+e<<2+840))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+420032+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn7921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8082(m *base.Module, l0 int32) {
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
	if t != r+5020 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+973012+e<<2+1132))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8282(m *base.Module, l0 int32) {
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
	if t != r+5146 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+974228+e<<2+1592))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8742(m *base.Module) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	j = Fn8752(m, b+12, b+16, z, A, B, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = j
	if j == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	f = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	l = Fn8752(m, b+8, b+16, D, E, F, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = l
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
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8950(m *base.Module, l0 int32) {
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
	if t != r+5536 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+978756+e<<2+2052))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8955(m *base.Module, l0 int32) {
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
	if t != r+5538 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+978756+e<<2+2088))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn9029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+450736+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn9194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn9286(m *base.Module, l0 int32) {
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
	if t != r+5693 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+981428+e<<2)+uint32(_consts[109]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+470160+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn9786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+481600+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn9939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn9959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9800(m, b)
	a = m.M
	Fn9800(m, i)
	a = m.M
	Fn9800(m, j)
	a = m.M
	Fn9800(m, h)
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
	w = Fn9957(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30796
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+60307, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn9960(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 125401
	goto k
}
func Fn10066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+486848+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn10157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+489008+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+495392+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn10825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+509040+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn10844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+526336+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn11359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+536256+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn11739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+545760+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn11896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+557184+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn12196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, A, k, l, h, B, C, n, o, p, q, b, D, f int32
	var E, F, r, G, g, s, t, c, u, v, w, x, y, z, d int32
	_ = B
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 8 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111]))) = l
	h = *(*int32)(unsafe.Add(a, uint32(k+1003508+l<<2)+2384))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	B = m.Env.PyObject_Init(m, h, e)
	a = m.M
	b = h
e:
	D = m.G2
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	g = Fn12165(m, E, D+7418, F, b, r, r, G)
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
	Fn11952(m, u+117562, 698, u+1743)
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
func Fn12202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11966(m, l0)
	a = m.M
	goto d
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if v == 0 {
		goto a
	}
	k = m.G1
	Fn12169(m)
	a = m.M
	Fn11952(m, k+82448, d, k+1743)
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
	m.Env.PyErr_SetString(m, t, r+79133)
	a = m.M
	d = f
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = Fn12168(m, l0, u, b+12)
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
func Fn12453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+568688+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn12470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+578816+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn12840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12674(m, b)
	a = m.M
	Fn12674(m, i)
	a = m.M
	Fn12674(m, j)
	a = m.M
	Fn12674(m, h)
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
	w = Fn12861(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30796
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+60307, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn12864(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 125401
	goto k
}
func Fn13020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+595600+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn13083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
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
func Fn13223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13321(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn13294(m, l0, G, F+124782)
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
func Fn13406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+627664+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn13760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+631264+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn13884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn14088(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn14063(m, c, d+12, -2147483647)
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
func Fn14334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn14551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14452(m, b)
	a = m.M
	Fn14452(m, i)
	a = m.M
	Fn14452(m, j)
	a = m.M
	Fn14452(m, h)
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
	w = Fn14544(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 30796
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+60307, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn14543(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 125401
	goto k
}
func Fn14631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+653328+g<<2)))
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
	m.Env.PyErr_SetString(m, F, D+63804)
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
func Fn14633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn14662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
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
func Fn14666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
