//go:build !arm64 && !amd64

package p171

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p170"
	"unsafe"
)

func Fn333(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+15 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+872340+c<<2+2880))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn344(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+19 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+872340+c<<2+2952))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn360(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+25 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+872340+c<<2+3060))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn293(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, f, c, o, g, b, p, q, h, r, s, d, i, j, t, k int32
	var l, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if f == 0 {
		goto d
	}
	c = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+112))
	h = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != 0 {
		goto f
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	s = Fn292(m, r, l2)
	a = m.M
	if s != 0 {
		goto g
	}
	d = 0
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= i {
		e = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
d:
	g = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if g != 0 {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
e:
	o = m.Env.PyIter_Check(m, c)
	a = m.M
	if o != 0 {
		b = c
		goto b
	}
	Fn493(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
a:
	return e
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	e = 1
	goto a
g:
	d = -1
	goto h
}
func Fn584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn587(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+159 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+875540+c<<2+2060))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn594(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+161 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+875540+c<<2+2096))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn605(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+165 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+875540+c<<2+2168))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn610(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+167 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+875540+c<<2+2204))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn615(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+169 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+875540+c<<2+2240))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn620(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+171 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+875540+c<<2+2276))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn625(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+173 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+875540+c<<2+2312))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn567(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn1016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn893(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn1268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn1271(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+539 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3272))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1278(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+541 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3308))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1283(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+543 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3344))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1288(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+545 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3380))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1293(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+547 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3416))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1298(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+549 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3452))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1303(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+551 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3488))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1309(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+553 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3524))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1314(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+555 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3560))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1320(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+557 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3596))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1325(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+559 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3632))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1341(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+565 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3740))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1347(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+567 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3776))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1352(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+569 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3812))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1357(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+571 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3848))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1362(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+573 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3884))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1367(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+575 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3920))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1372(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+577 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3956))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1377(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+579 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+3992))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1382(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+581 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+4028))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1387(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+583 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2+4064))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1392(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+585 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2)+uint32(_consts[37]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1397(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+587 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+881604+c<<2)+uint32(_consts[39]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn1496(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1252(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1565(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 7329
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21659, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn1669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn1672(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+828 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+885844+c<<2+1476))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn1858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn1874(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+936 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+887492+c<<2+2688))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn1957(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1842(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn2132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn2143(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+1107 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+890596+c<<2+2236))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2149(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+1109 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+890596+c<<2+2272))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2161(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+1113 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+890596+c<<2+2344))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn2323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, f, c, o, g, b, p, q, h, r, s, d, i, j, t, k int32
	var l, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if f == 0 {
		goto d
	}
	c = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+112))
	h = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != 0 {
		goto f
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	s = Fn2114(m, r, l2)
	a = m.M
	if s != 0 {
		goto g
	}
	d = 0
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= i {
		e = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
d:
	g = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if g != 0 {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
e:
	o = m.Env.PyIter_Check(m, c)
	a = m.M
	if o != 0 {
		b = c
		goto b
	}
	Fn2332(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
a:
	return e
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	e = 1
	goto a
g:
	d = -1
	goto h
}
func Fn2326(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2115(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn2385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn2419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn2434(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = b + 894156
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = b + 894072
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = b + 894008
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn2480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn2545(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = b + 894784
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = b + 894748
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = b + 894736
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn2594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn2659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, o, d, e, f, g, h, i, j, k, l, n int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, o, l0, c)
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
						}
					}
				}
			}
		}
	}
	return b
}
func Fn2702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn2976(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 7329
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21659, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn2993(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = b + 901352
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = b + 901324
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = b + 901312
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn3111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn3202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3107(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3279(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 7329
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21659, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn3418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn3549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3582(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 7329
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21659, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn3590(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3550(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn3730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3644(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, d, o, p, e, f, q, g, r, h, s, i, t, j, u int32
	var k, v int32
	var l, b, w float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = m.G29
	if c != n {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = base.F64_convert_i32_s(o * (1 - d&3))
b:
	w = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	v = m.Env.PyFloat_FromDouble(m, base.F64_sub(b, w))
	a = m.M
	return v
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	q = m.G37
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if q != g {
		k = g
		goto e
	}
	r = m.G37
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto a
	}
	s = m.G37
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i != 0 {
		goto a
	}
	t = m.G37
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a:
	j = 0
	u = m.G1
	Fn3727(m, l0, l1, u+104199, j)
	a = m.M
	k = j
e:
	return k
d:
	l = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(l, float64(-1)) != 0 {
		b = l
		goto b
	}
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p == 0 {
		b = float64(-1)
		goto b
	}
	return 0
}
func Fn3775(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 7329
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21659, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn3844(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = b + 909816
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = b + 909676
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = b + 909552
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn3868(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+2056 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+908964+c<<2+984))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn3949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn4037(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = b + 911484
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = b + 911420
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = b + 911360
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn4105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn4106(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn4229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn4275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn4292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn4226(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn4393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn4417(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+2306 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+912836+c<<2+3036))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4423(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+2308 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+912836+c<<2+3072))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4429(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+2310 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+912836+c<<2+3108))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4447(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+2316 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+912836+c<<2+3216))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn4560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn4390(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn4671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn4686(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+2467 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+916180+c<<2+516))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn4837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn4841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn4842(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn4883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, d, o, p, e, f, q, g, r, h, s, i, t, j, u int32
	var k, v int32
	var l, b, w float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = m.G29
	if c != n {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = base.F64_convert_i32_s(o * (1 - d&3))
b:
	w = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	v = m.Env.PyFloat_FromDouble(m, base.F64_sub(b, w))
	a = m.M
	return v
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	q = m.G37
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if q != g {
		k = g
		goto e
	}
	r = m.G37
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto a
	}
	s = m.G37
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i != 0 {
		goto a
	}
	t = m.G37
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a:
	j = 0
	u = m.G1
	Fn4888(m, l0, l1, u+104199, j)
	a = m.M
	k = j
e:
	return k
d:
	l = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(l, float64(-1)) != 0 {
		b = l
		goto b
	}
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p == 0 {
		b = float64(-1)
		goto b
	}
	return 0
}
func Fn4993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn5122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5138(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn5058(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn5154(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = b + 921456
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = b + 921372
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = b + 921336
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn5205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn5256(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+2756 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+920676+c<<2+864))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5263(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+2758 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+920676+c<<2+900))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn5449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn5398(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn5520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn5543(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+2948 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[132])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+923412+c<<2+424))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn5708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn5709(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+923956+g<<2)+512))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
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
func Fn5751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5761(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn5657(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn5835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn5976(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+3185 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+925908+c<<2+2868))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn5933(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn6129(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 7329
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21659, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn6226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn6360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6403(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn6302(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn6467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn6684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6712(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn6559(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn6789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn6824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6819(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933124+g<<2)+700))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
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
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn7016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn7094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn7169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn7250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn7318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn7406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn7465(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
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
	if n != k+4053 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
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
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+936804+c<<2+1216))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+11020)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn7598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn7714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn7828(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, d, f, o, p, g, q, e, h, r, s, i, c, t, j int32
	var u, v, k, l int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto d
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = j + 1
d:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	return c
a:
	Fn7793(m, b)
	a = m.M
	k = 0
	Fn7793(m, k)
	a = m.M
	l = m.G1
	Fn7816(m, l+80670, 218, l+1028)
	a = m.M
	return k
}
func Fn7863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn7957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	b = 0
a:
	return b
}
func Fn8003(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7867(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn8334(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8142(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn8709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8514(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8811(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = b + 949880
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = b + 949712
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = b + 949644
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn8861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn8886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	b = 0
a:
	return b
}
func Fn8939(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8865(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn9135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn9455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn9461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn9456(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn9583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn9571(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, e, k, l, n, f, g, o, a, p, q, r, s, t, c, h int32
	var i, d int32
	j = m.G5
	if l1 == j {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = m.G29
	if e == k {
		goto a
	}
	l = m.G28
	if e != l {
		goto d
	}
	if l0 != l1 {
		goto a
	}
	return 1
b:
	return d
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	n = m.G27
	if e != n {
		goto a
	}
	if l0 == l1 {
		return 1
	}
	f = -1
	g = m.Env.PyUnicode_Compare(m, l0, l1)
	b = m.M
	if g != f {
		goto f
	}
	o = m.Env.PyErr_Occurred(m)
	b = m.M
	if o != 0 {
		d = f
		goto b
	}
f:
	return int32(uint32(g^-1) >> 31)
e:
	p = m.G9
	if a == p {
		goto c
	}
	q = m.G10
	if a == q {
		goto c
	}
	r = m.G5
	if a != r {
		goto g
	}
c:
	s = m.G9
	c = base.B2i32(a == s)
h:
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < h {
		d = c
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	if i != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = c
	goto b
g:
	t = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	c = t
	goto h
}
func Fn9657(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, d, f, o, p, g, q, e, h, r, s, i, c, t, j int32
	var u, v, k, l int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto d
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = j + 1
d:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	return c
a:
	Fn9627(m, b)
	a = m.M
	k = 0
	Fn9627(m, k)
	a = m.M
	l = m.G1
	Fn9652(m, l+81067, 509, l+2501)
	a = m.M
	return k
}
func Fn9689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn9701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn9819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn9686(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9912(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p int32
	var q, r, s int64
	b = m.Env.PyList_New(m, int32(6))
	a = m.M
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
		r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(c))) = s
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
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < p {
		} else {
			*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
		}
	}
	return b
}
func Fn9944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn9956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn10094(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, d, f, o, p, g, q, e, h, r, s, i, c, t, j int32
	var u, v, k, l int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto d
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = j + 1
d:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	return c
a:
	Fn10064(m, b)
	a = m.M
	k = 0
	Fn10064(m, k)
	a = m.M
	l = m.G1
	Fn10080(m, l+80943, 1562, l+2360)
	a = m.M
	return k
}
func Fn10168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10214(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn10169(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn10405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10428(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = b + 965704
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = b + 965600
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = b + 965572
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn10478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn10558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, f, c, o, g, b, p, q, h, r, s, d, i, j, t, k int32
	var l, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if f == 0 {
		goto d
	}
	c = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+112))
	h = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != 0 {
		goto f
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	s = Fn10473(m, r, l2)
	a = m.M
	if s != 0 {
		goto g
	}
	d = 0
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= i {
		e = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
d:
	g = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if g != 0 {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
e:
	o = m.Env.PyIter_Check(m, c)
	a = m.M
	if o != 0 {
		b = c
		goto b
	}
	Fn10569(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
a:
	return e
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	e = 1
	goto a
g:
	d = -1
	goto h
}
func Fn10572(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn10474(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn10597(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = b + 967092
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = b + 967036
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = b + 967020
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn10611(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn10622(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn10665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, d, e, f, p, q, g, h, i, r, s, j, t, u, b int32
	var k, l, c int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if o < 0 {
		goto c
	}
	d = m.G10
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		c = d
		goto a
	}
	f = m.G10
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 1
	return f
a:
	return c
c:
	p = m.G31
	q = m.Env.PyObject_IsSubclass(m, l1, p)
	a = m.M
	switch q + 1 {
	case 0:
		goto b
	case 1:
		goto d
	default:
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179])))
	j = m.Env.PyObject_HasAttrWithError(m, l1, s)
	a = m.M
	if j == -1 {
		goto b
	}
	t = m.G10
	u = m.G9
	if j != 0 {
		goto e
	}
	b = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	return b
b:
	l = m.G1
	Fn10613(m, l+59363, 332, l+1106)
	a = m.M
	c = 0
	goto a
d:
	g = m.G10
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		c = g
		goto a
	}
	i = m.G10
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
e:
	b = u
	goto f
}
func Fn10670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10695(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, d, f, o, p, g, q, e, h, r, s, i, c, t, j int32
	var u, v, k, l int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto d
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = j + 1
d:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	return c
a:
	Fn10673(m, b)
	a = m.M
	k = 0
	Fn10673(m, k)
	a = m.M
	l = m.G1
	Fn10711(m, l+81010, 109, l+2414)
	a = m.M
	return k
}
func Fn10696(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, d, f, o, p, g, q, e, h, r, s, i, c, t, j int32
	var u, v, k, l int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto d
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = j + 1
d:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	return c
a:
	Fn10673(m, b)
	a = m.M
	k = 0
	Fn10673(m, k)
	a = m.M
	l = m.G1
	Fn10711(m, l+81010, 113, l+2414)
	a = m.M
	return k
}
func Fn10737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn10872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn10733(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn11020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, o, d, e, f, g, h, i, j, k, l, n int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, o, l0, c)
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
						}
					}
				}
			}
		}
	}
	return b
}
func Fn11047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn11060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn11126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn11044(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn11328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn11391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn11403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn11515(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, d, f, o, p, g, q, e, h, r, s, i, c, t, j int32
	var u, v, k, l int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto d
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = j + 1
d:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	return c
a:
	Fn11334(m, b)
	a = m.M
	k = 0
	Fn11334(m, k)
	a = m.M
	l = m.G1
	Fn11364(m, l+80989, 105, l+2380)
	a = m.M
	return k
}
func Fn11535(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn11387(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn11669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn11683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn11787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn11666(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn11828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, o, p, e, f, q, g, r, h, s, i, t, u int32
	var j int32
	var k, b, v float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G29
	if c != l {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = base.F64_convert_i32_s(n * (1 - d&3))
b:
	v = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = m.Env.PyFloat_FromDouble(m, base.F64_sub(b, v))
	a = m.M
	return p
c:
	return j
d:
	j = 0
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	q = m.G37
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if q != g {
		j = g
		goto c
	}
	r = m.G37
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto a
	}
	s = m.G37
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i != 0 {
		goto a
	}
	t = m.G37
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a:
	u = m.G1
	Fn11830(m, l0, l1, u+104199, l2)
	a = m.M
	goto d
f:
	k = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(k, float64(-1)) != 0 {
		b = k
		goto b
	}
	o = m.Env.PyErr_Occurred(m)
	a = m.M
	if o != 0 {
		goto d
	}
	b = float64(-1)
	goto b
}
func Fn11971(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 47858
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, e+57119, b)
	a = m.M
b:
	h = m.G1
	Fn11626(m, h+96846, 1765, h+2932)
	a = m.M
	i = 0
c:
	m.G0 = b + 16
	return i
a:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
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
func Fn12058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn12070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn12125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn12054(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn12254(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = b + 983796
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = b + 983708
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = b + 983676
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G13
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+67487, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn12293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn12305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn12484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn12496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn12572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn12479(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn12629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn12641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, q, r, c, i, s, t, b, j, k, u, l, n, v, f int32
	var o, p, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < 1073741824 {
		p = h
		g = e
		goto b
	}
	d = e
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = g
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = m.G5
	if q == 0 {
		d = r
		goto a
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		return 0
	}
	i = 0
	s = m.Env.PyThreadState_Get(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = m.Env.PyFrame_New(m, s, t, c, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = v
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o
	g = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	f = b
	goto g
}
func Fn12714(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, i, p, q, r, s, f, g, j, k, t, u, v, e int32
	var c, l, n, b int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		f = 0
		g = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(g)+88))
		if j == f {
			b = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+4))
			if k == 0 {
				b = f
			} else {
				t = m.G23
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn12625(m, k, u)
				a = m.M
				if v != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(g)+88))
					c = 0
					*(*int32)(unsafe.Add(a, uint32(g)+88)) = c
					if e == c {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < l {
							b = c
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(e))) = n
							if n != 0 {
								b = c
							} else {
								m.Env.X_Py_Dealloc(m, e)
								a = m.M
								b = c
							}
						}
					}
				} else {
					b = -1
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = 3
		p = m.G1
		q = m.G22
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104371, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
