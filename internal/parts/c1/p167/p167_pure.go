//go:build !arm64 && !amd64

package p167

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p166"
	"unsafe"
)

func Fn328(m *base.Module, l0 int32) {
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
	if t != r+6 {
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
	*(*int32)(unsafe.Add(a, uint32(n+912244+e<<2+2980))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn354(m *base.Module, l0 int32) {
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
	if t != r+16 {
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
	*(*int32)(unsafe.Add(a, uint32(n+912244+e<<2+3160))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn609(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn669(m *base.Module, l0 int32) {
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
	if t != r+214 {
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
	*(*int32)(unsafe.Add(a, uint32(n+916052+e<<2+772))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn678(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn679(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn679(m, l0, i, b, l2)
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
func Fn835(m *base.Module, l0 int32) {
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
	if t != r+286 {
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
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+916916+e<<2)+uint32(_consts[4]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn860(m *base.Module, l0 int32) {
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
	if t != r+296 {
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
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+916916+e<<2)+uint32(_consts[6]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn865(m *base.Module, l0 int32) {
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
	if t != r+298 {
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
	*(*int32)(unsafe.Add(a, uint32(n+916916+e<<2)+uint32(_consts[8]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn899(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn900(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn900(m, l0, i, b, l2)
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
func Fn1186(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z != 0 {
		goto g
	}
	l = k
h:
	c = k
	e = l
a:
	if e == 1 {
		j = c
		goto b
	}
	if e != -1 {
		goto i
	}
	return 0
b:
	return j
i:
	h = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if c != 0 {
		i = c
		goto c
	}
	if h == 0 {
		i = c
		goto c
	}
	w = 0
	B = m.Env.PyImport_ImportModuleLevelObject(m, l0, y, h, w, w)
	a = m.M
	i = B
c:
	Fn1179(m, h)
	a = m.M
	j = i
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	return 0
f:
	n = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch n + 2 {
	case 0:
		goto d
	case 1:
		j = b
		goto b
	default:
	}
	o = 0
	d = m.Env.PyUnicode_Substring(m, l0, o, n)
	a = m.M
	if d == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyImport_GetModule(m, d)
	a = m.M
	if f != 0 {
		g = 1
		goto k
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto l
	}
	r = 0
m:
	g = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = f
		e = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = f
	e = g
	goto a
g:
	l = -1
	goto h
l:
	r = -1
	goto m
j:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1207(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1208(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1208(m, l0, i, b, l2)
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
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1381(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1382(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1382(m, l0, i, b, l2)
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
func Fn1481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1482(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1483(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1483(m, l0, i, b, l2)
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
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1560(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1561(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1561(m, l0, i, b, l2)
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
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1678(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1679(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1679(m, l0, i, b, l2)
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
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1785(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1786(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1786(m, l0, i, b, l2)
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
func Fn1854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1855(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1856(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1856(m, l0, i, b, l2)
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
func Fn1973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1974(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1975(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1975(m, l0, i, b, l2)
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
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2133(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2134(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2134(m, l0, i, b, l2)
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
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2329(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2330(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2330(m, l0, i, b, l2)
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
func Fn2444(m *base.Module) int32 {
	a := m.M
	var p, b, c, q, d, e, f, g, r, h, s, t, i, u, j, v int32
	var k, w, x, l, y, n, o int32
	var z int64
	p = m.G0
	b = p - 16
	m.G0 = b
	c = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	d = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	z = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = z
	f = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	h = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = h
	if h == 0 {
		goto a
	}
	s = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = m.G1
	i = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16]))) = i
	if i == 0 {
		goto a
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	j = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	k = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))) = k
	if k == 0 {
		goto a
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	l = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	n = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = n
	if n != 0 {
		o = 0
		goto b
	}
a:
	o = -1
b:
	m.G0 = b + 16
	return o
}
func Fn2496(m *base.Module, l0 int32) {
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
	if t != r+1222 {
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
	*(*int32)(unsafe.Add(a, uint32(n+933028+e<<2+428))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2517(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2518(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2518(m, l0, i, b, l2)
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
func Fn2666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2667(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2668(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2668(m, l0, i, b, l2)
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
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2861(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2862(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2862(m, l0, i, b, l2)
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
func Fn2916(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2974(m *base.Module, l0 int32) {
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
	if t != r+1493 {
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
	*(*int32)(unsafe.Add(a, uint32(n+936868+e<<2+744))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2983(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2984(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2984(m, l0, i, b, l2)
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
func Fn3109(m *base.Module, l0 int32) {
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
	if t != r+1561 {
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
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+937716+e<<2+1392))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3123(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3124(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3124(m, l0, i, b, l2)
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
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn3249(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn3250(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn3251(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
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
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3268(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn3288(m *base.Module, l0 int32) {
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
	if t != r+1650 {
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
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+939508+e<<2+600))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3314(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3315(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3315(m, l0, i, b, l2)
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
func Fn3438(m *base.Module, l0 int32) {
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
	if t != r+1744 {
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
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+940532+e<<2+724))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3469(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3470(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3470(m, l0, i, b, l2)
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
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn3609(m *base.Module, l0 int32) {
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
	if t != r+1841 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+941492+e<<2+1856))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3614(m *base.Module, l0 int32) {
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
	if t != r+1843 {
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
	*(*int32)(unsafe.Add(a, uint32(n+941492+e<<2+1892))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3623(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3624(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3624(m, l0, i, b, l2)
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
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3736(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3737(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3737(m, l0, i, b, l2)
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
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn3828(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn3829(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn3830(m, l0, l1, l2, 0)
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
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3847(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn3923(m *base.Module, l0 int32) {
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
	if t != r+2006 {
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
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+943860+e<<2+2600))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3945(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3946(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3946(m, l0, i, b, l2)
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
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = m.G40
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+14747)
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
	v = m.G33
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G33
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
func Fn4039(m *base.Module) int32 {
	a := m.M
	var r, b, i, d, e, s, t, u, v, w, x, j, c, y, z, A int32
	var B, C, D, E, F, k, l, n, g, o, h, p, q, f int32
	r = m.G0
	b = r - 32
	m.G0 = b
	i = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		f = i
		goto a
	}
	e = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	j = Fn4053(m, b+12, b+16, v, w, x, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = j
	if j == 0 {
		goto b
	}
	c = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	k = Fn4053(m, b+8, b+16, D, E, F, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = k
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		f = 0
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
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
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		f = i
		goto a
	}
	h = -1
	p = o + h
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		f = h
		goto a
	}
	q = h
	goto c
}
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn4068(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn4069(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn4070(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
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
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4084(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4112(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4113(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4113(m, l0, i, b, l2)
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
func Fn4187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4205(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = m.G15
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
	x = m.G15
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
	b = Fn4163(m, c, d+12, -2147483647)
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
func Fn4268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4269(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4270(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4270(m, l0, i, b, l2)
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
func Fn4359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn4360(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn4361(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn4362(m, l0, l1, l2, 0)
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
func Fn4362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4377(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4422(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4423(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4423(m, l0, i, b, l2)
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
func Fn4515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn4548(m *base.Module, l0 int32) {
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
	if t != r+2418 {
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
	*(*int32)(unsafe.Add(a, uint32(n+949444+e<<2+916))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4557(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4558(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4558(m, l0, i, b, l2)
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
func Fn4679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4698(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4750(m *base.Module, l0 int32) {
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
	if t != r+2496 {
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
	*(*int32)(unsafe.Add(a, uint32(n+950452+e<<2+3536))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4807(m *base.Module, l0 int32) {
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
	if t != r+2518 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+950452+e<<2+3932))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4818(m *base.Module, l0 int32) {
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
	if t != r+2522 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+950452+e<<2+4004))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4843(m *base.Module, l0 int32) {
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
	if t != r+2532 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+950452+e<<2)+uint32(_consts[56]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4892(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4893(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4893(m, l0, i, b, l2)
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
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5093(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5094(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5094(m, l0, i, b, l2)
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
func Fn5132(m *base.Module, l0 int32) int32 {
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
	t = m.G27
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
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 14626
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+29021, c)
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
func Fn5187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn5188(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn5189(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5190(m, l0, l1, l2, 0)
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
func Fn5190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5205(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5225(m *base.Module, l0 int32) {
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
	if t != r+2833 {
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
	*(*int32)(unsafe.Add(a, uint32(n+956516+e<<2+408))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5246(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5247(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5247(m, l0, i, b, l2)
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
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5320(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5321(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5321(m, l0, i, b, l2)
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
func Fn5357(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = m.G40
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+14747)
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
	v = m.G33
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G33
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
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn5406(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn5407(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5408(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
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
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5423(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5452(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5453(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5453(m, l0, i, b, l2)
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
func Fn5535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5536(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5537(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5537(m, l0, i, b, l2)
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
func Fn5573(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = m.G40
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+14747)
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
	v = m.G33
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G33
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
func Fn5586(m *base.Module) int32 {
	a := m.M
	var o, b, g, p, h, c, q, r, s, t, u, i, d, v, w, j int32
	var e, x, y, k, f, z, A, l, n int32
	var B int64
	o = m.G0
	b = o - 32
	m.G0 = b
	g = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	h = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	B = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = B
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	i = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = j
	if j == 0 {
		goto a
	}
	e = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	k = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))) = k
	if k == 0 {
		goto a
	}
	f = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 32
	return n
}
func Fn5626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn5657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5658(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5659(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5659(m, l0, i, b, l2)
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
func Fn5736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	*(*int32)(unsafe.Add(a, uint32(n+961316+e<<2+1976))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5790(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5791(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5791(m, l0, i, b, l2)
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
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5910(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5911(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5911(m, l0, i, b, l2)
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
func Fn6010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6011(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6012(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6012(m, l0, i, b, l2)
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
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6121(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6122(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6122(m, l0, i, b, l2)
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
func Fn6277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn6296(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn6470(m *base.Module, l0 int32) {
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
	if t != r+3436 {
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
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[79]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6475(m *base.Module, l0 int32) {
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
	if t != r+3438 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[81]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6480(m *base.Module, l0 int32) {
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
	if t != r+3440 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[83]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6485(m *base.Module, l0 int32) {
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
	if t != r+3442 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[85]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6490(m *base.Module, l0 int32) {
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
	if t != r+3444 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[87]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6516(m *base.Module, l0 int32) {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[89]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6606(m *base.Module, l0 int32) {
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
	if t != r+3490 {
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
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[91]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6629(m *base.Module, l0 int32) {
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
	if t != r+3498 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[93]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6635(m *base.Module, l0 int32) {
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
	if t != r+3500 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[95]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6640(m *base.Module, l0 int32) {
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
	if t != r+3502 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+965924+e<<2)+uint32(_consts[97]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6655(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6656(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6656(m, l0, i, b, l2)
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
func Fn6774(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, d, q, r, s, t, f, g, h, i, u, v, j, b int32
	var k, l, n, w, x, y, z, A, B, e int32
	_ = B
	o = m.G0
	c = o - 16
	m.G0 = c
	p = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	if d != q {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if r != 0 {
		goto e
	}
	s = Fn6320(m, l0)
	a = m.M
	if s != 0 {
		goto a
	}
e:
	t = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	if f == 0 {
		goto f
	}
	g = m.G1
	h = f + -1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(g+965924+h<<2)+uint32(_consts[100])))
	m.Env.X_Py_NewReference(m, i)
	a = m.M
	b = i
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	e = b
b:
	m.G0 = c + 16
	return e
a:
	e = 0
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n == 0 {
		goto c
	}
	w = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e = w
	goto b
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101])))
	j = m.Env.X_PyObject_GC_New(m, v)
	a = m.M
	if j == 0 {
		goto a
	}
	b = j
	goto g
c:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = m.G1
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, y+29074, c)
	a = m.M
	goto a
}
func Fn6813(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = m.G40
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+14747)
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
	v = m.G33
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G33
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
func Fn7025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn7026(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn7027(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7028(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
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
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7043(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7061(m *base.Module, l0 int32) {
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
	if t != r+3994 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+975572+e<<2+592))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7068(m *base.Module, l0 int32) {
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
	if t != r+3996 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+975572+e<<2+628))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7073(m *base.Module, l0 int32) {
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
	if t != r+3998 {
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
	*(*int32)(unsafe.Add(a, uint32(n+975572+e<<2+664))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7082(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7083(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7083(m, l0, i, b, l2)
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
func Fn7140(m *base.Module) int32 {
	a := m.M
	var o, b, d, p, q, h, c, r, s, t, i, e, u, v, j, f int32
	var w, x, k, g, y, z, l, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	i = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = i
	if i == 0 {
		goto a
	}
	e = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	j = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = j
	if j == 0 {
		goto a
	}
	f = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	k = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))) = k
	if k == 0 {
		goto a
	}
	g = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	l = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 16
	return n
}
func Fn7172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn7173(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn7174(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7175(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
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
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7190(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7234(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7235(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7235(m, l0, i, b, l2)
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
func Fn7328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn7329(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn7330(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7331(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123])))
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
func Fn7331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7346(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7372(m *base.Module, l0 int32) {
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
	if t != r+4177 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+977444+e<<2+780))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7391(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7392(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7392(m, l0, i, b, l2)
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
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn7474(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn7475(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7476(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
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
func Fn7476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7491(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7509(m *base.Module, l0 int32) {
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
	if t != r+4267 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+978388+e<<2+432))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7518(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7519(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7519(m, l0, i, b, l2)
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
func Fn7571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7572(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7573(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7573(m, l0, i, b, l2)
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
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7638(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7639(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7639(m, l0, i, b, l2)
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
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn7752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7753(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7754(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7754(m, l0, i, b, l2)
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
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 58699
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
	r = Fn7849(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 58727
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
	A = Fn7850(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7851(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[129])))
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
func Fn7851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7868(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7896(m *base.Module, l0 int32) {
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
	if t != r+4471 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+981204+e<<2+1804))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7906(m *base.Module, l0 int32) {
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
	if t != r+4475 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+981204+e<<2+1876))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7930(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7931(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7931(m, l0, i, b, l2)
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
func Fn8041(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, p, e, g, q, r, h, s, c, t, i, u, v, w, f, j int32
	var x, y, k, d, z, l, A, B, n, o int32
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	s = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if c < 1073741824 {
		goto d
	}
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
b:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		k = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133])))
	k = y
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	z = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < l {
		goto f
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = l + 1
f:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	return d
a:
	Fn8030(m, b)
	a = m.M
	n = 0
	Fn8030(m, n)
	a = m.M
	o = m.G1
	Fn8042(m, o+88524, 58, o+1882)
	a = m.M
	return n
d:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 1
	if c == 1073741823 {
		goto b
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = c + 2
	goto b
}
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8061(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8062(m, l0, l0, l1, l2)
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
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8062(m, l0, i, b, l2)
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
func Fn8107(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = m.G40
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+14747)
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
	v = m.G33
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G33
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
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8206(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn8267(m *base.Module, l0 int32) {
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
	if t != r+4640 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+984276+e<<2+2688))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8277(m *base.Module, l0 int32) {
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
	if t != r+4644 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+984276+e<<2+2760))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, e, j, f, k, s, t, g, h, b, u, v, l, w, c, n int32
	var o, x, i, p, q, y, z, A, B, C, D, E, d int32
	_ = C
	r = m.G0
	e = r - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if k == 0 {
		goto d
	}
	if l4 != 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = s
	b = 0
e:
	u = m.G5
	if l3 == 0 {
		l = u
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = v
h:
	w = m.G5
	c = m.Env.PySlice_New(m, h, l, w)
	a = m.M
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if c == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		d = i
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = i
a:
	m.G0 = e + 16
	return d
f:
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, D)
	a = m.M
	d = E
	goto a
c:
	d = 0
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = m.G1
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+72199, e)
	a = m.M
	goto c
g:
	t = m.G5
	if l5 == 0 {
		h = t
		b = 0
		goto e
	}
	g = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if g == 0 {
		goto c
	}
	h = g
	b = g
	goto e
}
func Fn8529(m *base.Module) int32 {
	a := m.M
	var s, b, c, t, u, f, d, v, w, g, h, x, i, j, k, y int32
	var l, n, e, z, A, o, p, B, q, r int32
	s = m.G0
	b = s - 16
	m.G0 = b
	c = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = f
	if f == 0 {
		goto a
	}
	d = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	g = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	i = m.G5
	j = m.Env.PySlice_New(m, i, x, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	l = m.G5
	n = m.Env.PySlice_New(m, y, l, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145]))) = n
	if n == 0 {
		goto a
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	o = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	q = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149]))) = q
	if q != 0 {
		r = 0
		goto b
	}
a:
	r = -1
b:
	m.G0 = b + 16
	return r
}
func Fn8553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn8693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn8725(m *base.Module, l0 int32) {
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
	if t != r+4971 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+989124+e<<2+1980))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8736(m *base.Module, l0 int32) {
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
	if t != r+4975 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+989124+e<<2+2052))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8741(m *base.Module, l0 int32) {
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
	if t != r+4977 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+989124+e<<2+2088))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, e, s, t, u, f, g, v, h, w, i, x, j, y, k int32
	var c, l, z, A, n, B, o, C, D, p int32
	var q, d, E float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = m.G25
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
	v = m.G39
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if v != h {
		p = h
		goto d
	}
	w = m.G39
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i {
		goto a
	}
	x = m.G39
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	if j != 0 {
		goto a
	}
	y = m.G39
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
	Fn8792(m, l0, l1, D+107195, l2)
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
func Fn8847(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = m.G40
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+14747)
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
	v = m.G33
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G33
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
func Fn8865(m *base.Module, l0 int32) int32 {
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
	t = m.G27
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
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 14626
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+29021, c)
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
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn9049(m *base.Module, l0 int32) {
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
	if t != r+5119 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+991316+e<<2+2796))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9054(m *base.Module, l0 int32) {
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
	if t != r+5121 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+991316+e<<2+2832))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9246(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = m.G40
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+14747)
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
	v = m.G33
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G33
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
func Fn9313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn9348(m *base.Module, l0 int32) {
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
	if t != r+5321 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+994404+e<<2+1556))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9368(m *base.Module, l0 int32) {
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
	if t != r+5329 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+994404+e<<2+1700))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9374(m *base.Module, l0 int32) {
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
	if t != r+5331 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+994404+e<<2+1736))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9380(m *base.Module, l0 int32) {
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
	if t != r+5333 {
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
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+994404+e<<2+1772))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9407(m *base.Module, l0 int32) {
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
	if t != r+5343 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+994404+e<<2+1952))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9412(m *base.Module, l0 int32) {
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
	if t != r+5345 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+994404+e<<2+1988))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn9655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn9823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn10117(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, u, v, w, x, e, y int32
	var z, A, B, C, D, E, c, F, d, f, G, H, g, h, i, j int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = m.Env.PyDict_SetItem(m, b, l, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
	w = m.G5
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	e = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	A = m.Env.PyDict_SetItem(m, b, y, z)
	a = m.M
	if A < 0 {
		goto a
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[166])))
	D = m.G5
	E = m.Env.PyDict_SetItem(m, b, C, D)
	a = m.M
	if E < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	F = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[167])))
	g = H
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	return c
b:
	j = m.G1
	Fn10121(m, j+88244, 1521, j+1036)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn10143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn10185(m *base.Module, l0 int32) {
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
	if t != r+5768 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1018500+e<<2+2852))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn10419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn10718(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn10884(m *base.Module, l0 int32) {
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
	if t != r+6127 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1024708+e<<2+3400))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn10927(m *base.Module, l0 int32) {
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
	if t != r+6143 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1024708+e<<2+3688))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn10943(m *base.Module, l0 int32) {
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
	if t != r+6149 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1024708+e<<2+3796))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn10970(m *base.Module, l0 int32) {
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
	if t != r+6159 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1024708+e<<2+3976))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn10986(m *base.Module, l0 int32) {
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
	if t != r+6165 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1024708+e<<2+4084))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn11384(m *base.Module, l0 int32) {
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
	if t != r+6497 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1030116+e<<2+448))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn11563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn11608(m *base.Module, l0 int32) {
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
	if t != r+6614 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1031236+e<<2+572))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn11906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
func Fn11975(m *base.Module, l0 int32) {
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
	if t != r+6795 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1033060+e<<2)+uint32(_consts[177]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn11980(m *base.Module, l0 int32) {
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
	if t != r+6797 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1033060+e<<2)+uint32(_consts[179]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn11991(m *base.Module, l0 int32) {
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
	if t != r+6801 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1033060+e<<2)+uint32(_consts[181]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn11996(m *base.Module, l0 int32) {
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
	if t != r+6803 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1033060+e<<2)+uint32(_consts[183]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn12013(m *base.Module, l0 int32) {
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
	if t != r+6809 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1033060+e<<2)+uint32(_consts[185]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn12024(m *base.Module, l0 int32) {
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
	if t != r+6813 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[186])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1033060+e<<2)+uint32(_consts[187]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn12029(m *base.Module, l0 int32) {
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
	if t != r+6815 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[188])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+1033060+e<<2)+uint32(_consts[189]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn12078(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = m.G40
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+14747)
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
	v = m.G33
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G33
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
