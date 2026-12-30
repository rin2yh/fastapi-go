//go:build !arm64 && !amd64

package p148

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p147"
	"unsafe"
)

func Fn266(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn281(m *base.Module, l0 int32) {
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
	if n != k+4 {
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
	*(*int32)(unsafe.Add(a, uint32(g+783188+c<<2+3572))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn299(m *base.Module, l0 int32) {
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
	if n != k+10 {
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
	*(*int32)(unsafe.Add(a, uint32(g+783188+c<<2+3680))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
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
func Fn365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn236(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn419(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn263(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn547(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = b + 787764
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b + 787668
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b + 787604
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn588(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn600(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn728(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn740(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn786(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn724(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn701(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G12
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		goto b
	}
	j = m.G12
	if b == 1 {
		c = j
		goto a
	}
	k = m.G12
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G11
	c = n
a:
	return c
}
func Fn884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, f, c, g, n, o, p, q, d, h, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G37
	if k != l {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= c {
		goto b
	}
	if c <= f>>1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n+c<<2))) = l1
a:
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, q, b+8, int32(-2147483646), int32(0))
	a = m.M
	if d != 0 {
		goto f
	}
	e = -1
	goto c
b:
	o = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	if 0 <= o {
		goto a
	}
	e = -1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn927(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn940(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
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
func Fn1011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, k, h, a, l, n, o, p, q, d, i, j, e int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_eq(c, base.F64_convert_i32_s(k*(g-f&3))) != 0 {
		e = g
		goto b
	}
a:
	return 0
b:
	return e
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto e
	}
	if 1 < uint32(h) {
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto a
	}
f:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto g
	}
	return -1
e:
	if h == 0 {
		goto a
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto f
g:
	l = m.G12
	if a == l {
		goto c
	}
	n = m.G11
	if a == n {
		goto c
	}
	o = m.G5
	if a != o {
		goto h
	}
c:
	p = m.G12
	d = base.B2i32(a == p)
i:
	i = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < i {
		e = d
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	if j != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	e = d
	goto b
h:
	q = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = q
	goto i
}
func Fn1032(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn924(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1039(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, k, h, a, l, n, o, p, q, d, i, j, e int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_eq(c, base.F64_convert_i32_s(k*(g-f&3))) != 0 {
		e = g
		goto b
	}
a:
	return 0
b:
	return e
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto e
	}
	if 1 < uint32(h) {
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto a
	}
f:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto g
	}
	return -1
e:
	if h == 0 {
		goto a
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto f
g:
	l = m.G12
	if a == l {
		goto c
	}
	n = m.G11
	if a == n {
		goto c
	}
	o = m.G5
	if a != o {
		goto h
	}
c:
	p = m.G12
	d = base.B2i32(a == p)
i:
	i = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < i {
		e = d
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	if j != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	e = d
	goto b
h:
	q = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = q
	goto i
}
func Fn1070(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 5554
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G13
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21043, c)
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
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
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
func Fn1253(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1259(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1261(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1268(m *base.Module) int32 {
	a := m.M
	var j, c, e, k, f, l, g, n, o, p, q, r, s, b, t, d int32
	var h, i int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		t = m.G37
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = t
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
		h = b + 796288
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b + 796520
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b + 796180
		i = 0
	} else {
		n = m.Env.PyErr_Occurred(m)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			o = m.G1
			p = m.G14
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+56908, c)
			a = m.M
		}
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25]))) = 0
		i = -1
	}
	m.G0 = c + 16
	return i
}
func Fn1308(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1320(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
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
func Fn1373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn1281(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn1433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn1422(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn1440(m *base.Module, l0 int32) {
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
	if n != k+679 {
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
	*(*int32)(unsafe.Add(a, uint32(g+796724+c<<2+476))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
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
func Fn1489(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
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
func Fn1564(m *base.Module) int32 {
	a := m.M
	var k, b, l, d, n, e, f, o, g, c, p, q, h, r, s, i int32
	var j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = h
	if h == 0 {
		goto a
	}
	r = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = m.G1
	i = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43]))) = i
	if i != 0 {
		j = 0
		goto b
	}
a:
	j = -1
b:
	m.G0 = b + 16
	return j
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn1631(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn1652(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn1681(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1692(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn1698(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+798372+g<<2)+996))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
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
func Fn1725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn1753(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1677(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn1776(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn1810(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1822(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1837(m *base.Module, l0 int32) {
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
	if n != k+857 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+799444+c<<2+1964))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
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
func Fn1913(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1806(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1947(m *base.Module) int32 {
	a := m.M
	var j, c, e, k, f, l, g, n, o, p, q, r, s, b, t, d int32
	var h, i int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		t = m.G37
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = t
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = g
		h = b + 802456
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = b + 802592
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b + 802404
		i = 0
	} else {
		n = m.Env.PyErr_Occurred(m)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			o = m.G1
			p = m.G14
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+56908, c)
			a = m.M
		}
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58]))) = 0
		i = -1
	}
	m.G0 = c + 16
	return i
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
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
func Fn2016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn1963(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn2026(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2064(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = b + 803260
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = b + 803192
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = b + 803164
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn2113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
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
func Fn2132(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2140(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn2144(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2197(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2210(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2236(m *base.Module, l0 int32) {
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
	if n != k+1054 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+803396+c<<2+2072))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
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
func Fn2292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn2168(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn2298(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2193(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn2346(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = b + 805852
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = b + 805820
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = b + 805808
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn2391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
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
func Fn2403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn2355(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn2465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn2447(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn2488(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2501(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2511(m *base.Module, l0 int32) {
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
	if n != k+1190 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+805924+c<<2)+uint32(_consts[91]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2535(m *base.Module, l0 int32) {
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
	if n != k+1198 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+805924+c<<2)+uint32(_consts[93]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2567(m *base.Module, l0 int32) {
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
	if n != k+1210 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+805924+c<<2)+uint32(_consts[95]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn2681(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2484(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn2914(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, e, u, i, v, f, w, x, y, z, A, B, C, g int32
	var D, c, j, k, E, F, l, G, n, h, H, d, o, p, I, J int32
	var q, K, r int32
	s = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	if b == 0 {
		goto a
	}
	t = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	if e == 4 {
		goto b
	}
	switch e + -128 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	switch e + -1 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
d:
	g = m.G1
	D = m.G0
	c = D - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	if j != 0 {
		l = j
		goto h
	}
	k = 0
	E = Fn2796(m, g+806184)
	a = m.M
	if E < k {
		n = k
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	l = F
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = Fn2447(m, l, c+12, -2147483647)
	a = m.M
	n = G
i:
	m.G0 = c + 16
	return n
a:
	h = m.G1
	H = m.G0
	d = H - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	if o != 0 {
		q = o
		goto j
	}
	p = 0
	I = Fn2796(m, h+806184)
	a = m.M
	if I < p {
		r = p
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	q = J
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	K = Fn2447(m, q, d+12, -2147483647)
	a = m.M
	r = K
k:
	m.G0 = d + 16
	return r
f:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	C = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	return C
g:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	z = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, y, 0)
	a = m.M
	return z
e:
	f = 0
	w = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, f, f)
	a = m.M
	return w
c:
	i = 0
	v = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, i)
	a = m.M
	return v
b:
	u = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return u
}
func Fn3001(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2999(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3010(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn2997(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn3046(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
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
func Fn3162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn3150(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn3169(m *base.Module, l0 int32) {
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
	if n != k+1661 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+815668+c<<2+1052))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3183(m *base.Module, l0 int32) {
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
	if n != k+1665 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+815668+c<<2+1124))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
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
func Fn3330(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3343(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3368(m *base.Module, l0 int32) {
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
	if n != k+1765 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+816980+c<<2+2380))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn3415(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3326(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn3295(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn3492(m *base.Module) int32 {
	a := m.M
	var j, c, e, k, f, l, g, n, o, p, q, r, s, b, t, d int32
	var h, i int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		t = m.G37
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = t
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = g
		h = b + 820056
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = b + 820132
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = b + 819996
		i = 0
	} else {
		n = m.Env.PyErr_Occurred(m)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			o = m.G1
			p = m.G14
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+56908, c)
			a = m.M
		}
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = 0
		i = -1
	}
	m.G0 = c + 16
	return i
}
func Fn3493(m *base.Module) int32 {
	a := m.M
	var k, b, c, l, n, d, o, e, p, f, q, r, g, h, i, j int32
	var s int64
	k = m.G0
	b = k - 16
	m.G0 = b
	c = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = d
	if d == 0 {
		goto a
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = f
	if f == 0 {
		goto a
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = m.G1
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	s = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	i = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))) = i
	if i != 0 {
		j = 0
		goto b
	}
a:
	j = -1
b:
	m.G0 = b + 16
	return j
}
func Fn3511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn3506(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn3534(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3546(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn3647(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn3671(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3682(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3684(m *base.Module, l0 int32) {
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
	if n != k+1930 {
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
	*(*int32)(unsafe.Add(a, uint32(g+820276+c<<2+756))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn3754(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3667(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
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
func Fn3833(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3837(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3839(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3845(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = b + 822140
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = b + 822080
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = b + 822060
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn3858(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn3896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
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
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn3991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn3935(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn3993(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4006(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = b + 823332
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = b + 823276
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = b + 823256
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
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
func Fn4072(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn4101(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn4151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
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
func Fn4178(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4189(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn4179(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn4228(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = b + 826256
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = b + 826116
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = b + 825976
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4268(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4281(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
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
func Fn4348(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn4264(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn4395(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 5554
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G13
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21043, c)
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
func Fn4405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn4239(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn4418(m *base.Module) int32 {
	a := m.M
	var h, b, d, i, j, e, c, k, l, n, o, p, q, r, s, t int32
	var f, g int32
	var u int64
	h = m.G0
	b = h - 48
	m.G0 = b
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173]))) = e
	if e == 0 {
		goto a
	}
	c = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	u = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_rotl(u, int64(32))
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	f = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = f
	if f != 0 {
		g = 0
		goto b
	}
a:
	g = -1
b:
	m.G0 = b + 48
	return g
}
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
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
func Fn4485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn4451(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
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
func Fn4553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn4503(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn4558(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4574(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = b + 829028
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = b + 828988
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = b + 828968
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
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
func Fn4644(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = b + 831520
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = b + 831276
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = b + 830968
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn4668(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn4706(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4719(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4721(m *base.Module, l0 int32) {
	a := m.M
	var c, j, k, l, n, e, o, p, q, b, f, g, r, h, d, s int32
	var i, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if j == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&64 == 0 {
		e = c
		goto e
	}
	l = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = n
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p != o+2458 {
		goto a
	}
	q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if q != 0 {
		goto c
	}
a:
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
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	if 7 < d {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if s != 12 {
		goto d
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+829108+d<<2+3124))) = l0
	return
c:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)+160))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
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
func Fn4827(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn4702(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn4893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn4887(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[211])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn4900(m *base.Module, l0 int32) {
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
	if n != k+2582 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+832628+c<<2+908))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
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
func Fn4957(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = b + 834364
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = b + 834308
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = b + 834288
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn4964(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[224])))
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
func Fn5074(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, d, h, i, j int32
	var k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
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
	l = m.G1
	Fn5078(m, l+77754, 1575, l+1639)
	a = m.M
	return 0
b:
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
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn5105(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5117(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5161(m *base.Module, l0 int32) {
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
	if n != k+2693 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+834452+c<<2+2508))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[227])))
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
func Fn5217(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn5101(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn5237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn5063(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[228])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn5323(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, i, j, k, l, n, o, p, q, r, s, t, u, c, v int32
	var e, w, x, f, g, h int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	v = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e {
		goto c
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	return c
a:
	h = m.G1
	Fn5325(m, h+77513, 410, h+878)
	a = m.M
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn5334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn5318(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn5353(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5365(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn5509(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn5544(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5557(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, k, h, a, l, n, o, p, q, d, i, j, e int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_eq(c, base.F64_convert_i32_s(k*(g-f&3))) != 0 {
		e = g
		goto b
	}
a:
	return 0
b:
	return e
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto e
	}
	if 1 < uint32(h) {
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto a
	}
f:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto g
	}
	return -1
e:
	if h == 0 {
		goto a
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto f
g:
	l = m.G12
	if a == l {
		goto c
	}
	n = m.G11
	if a == n {
		goto c
	}
	o = m.G5
	if a != o {
		goto h
	}
c:
	p = m.G12
	d = base.B2i32(a == p)
i:
	i = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < i {
		e = d
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	if j != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	e = d
	goto b
h:
	q = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = q
	goto i
}
func Fn5680(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn5540(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn5701(m *base.Module, l0 int32) int32 {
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
	Fn5484(m, b)
	a = m.M
	k = 0
	Fn5484(m, k)
	a = m.M
	l = m.G1
	Fn5516(m, l+77876, 579, l+2659)
	a = m.M
	return k
}
func Fn5702(m *base.Module, l0 int32) int32 {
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
	Fn5484(m, b)
	a = m.M
	k = 0
	Fn5484(m, k)
	a = m.M
	l = m.G1
	Fn5516(m, l+77876, 561, l+2659)
	a = m.M
	return k
}
func Fn5753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, b, d, e, f, o, p, q, r, s, t, u, v, w, g int32
	var x, h, i, j, y int32
	var z, A, k, l int64
	var B float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.G24
	if c != n {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		h = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto e
	}
	j = i
f:
	y = m.Env.PyLong_FromLong(m, j+1)
	a = m.M
	return y
a:
	return h
b:
	t = m.G23
	if c != t {
		goto g
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	u = m.Env.PyFloat_FromDouble(m, base.F64_add(B, float64(1)))
	a = m.M
	return u
c:
	e = b & 2
	f = int32(uint32(b) >> 3)
	if f == 1 {
		goto d
	}
	if f != 2 {
		goto h
	}
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	k = z<<30 | A
	if e != 0 {
		goto i
	}
	l = k
j:
	o = m.Env.PyLong_FromLongLong(m, l+1)
	a = m.M
	return o
h:
	p = m.G24
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return s
i:
	l = 0 - k
	goto j
g:
	v = m.G67
	w = m.G68
	if l2 != 0 {
		goto k
	}
	g = v
l:
	x = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	h = x
	goto a
k:
	g = w
	goto l
e:
	j = 0 - i
	goto f
}
func Fn5774(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, e, u, i, v, f, w, x, y, z, A, B, C, g int32
	var D, c, j, k, E, F, l, G, n, h, H, d, o, p, I, J int32
	var q, K, r int32
	s = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235])))
	if b == 0 {
		goto a
	}
	t = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[237])))
	if e == 4 {
		goto b
	}
	switch e + -128 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	switch e + -1 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
d:
	g = m.G1
	D = m.G0
	c = D - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	if j != 0 {
		l = j
		goto h
	}
	k = 0
	E = Fn5777(m, g+839160)
	a = m.M
	if E < k {
		n = k
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	l = F
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = Fn5509(m, l, c+12, -2147483647)
	a = m.M
	n = G
i:
	m.G0 = c + 16
	return n
a:
	h = m.G1
	H = m.G0
	d = H - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	if o != 0 {
		q = o
		goto j
	}
	p = 0
	I = Fn5777(m, h+839160)
	a = m.M
	if I < p {
		r = p
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	q = J
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	K = Fn5509(m, q, d+12, -2147483647)
	a = m.M
	r = K
k:
	m.G0 = d + 16
	return r
f:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238])))
	C = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	return C
g:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[238])))
	z = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, y, 0)
	a = m.M
	return z
e:
	f = 0
	w = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, f, f)
	a = m.M
	return w
c:
	i = 0
	v = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, i)
	a = m.M
	return v
b:
	u = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return u
}
func Fn5914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn5898(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[239])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn5970(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5976(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn5968(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn6093(m *base.Module) int32 {
	a := m.M
	var h, b, c, i, j, k, l, n, o, e, d, p, q, r, s, t int32
	var f, g int32
	var u int64
	h = m.G0
	b = h - 32
	m.G0 = b
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	u = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(u, int64(32))
	e = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247]))) = e
	if e == 0 {
		goto a
	}
	d = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	f = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253]))) = f
	if f != 0 {
		g = 0
		goto b
	}
a:
	g = -1
b:
	m.G0 = b + 32
	return g
}
func Fn6110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn6108(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn6225(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6231(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = b + 849496
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = b + 849392
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = b + 849284
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[260]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn6253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn6243(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[264])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn6276(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6288(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6358(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn6272(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn6415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn6392(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[265])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn6440(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6452(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6601(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn6436(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn6715(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6727(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn6806(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn6835(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6847(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6960(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn6831(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn6969(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, s, g, b, e, h, i, t, c, j, k, l, n, o, f, p int32
	var q, r int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(1 < d) {
		s = m.Env.PyList_New(m, int32(0))
		a = m.M
		return s
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = d + -1
	e = m.Env.PyList_New(m, b)
	a = m.M
	if e == 0 {
		return 0
	}
	h = g + 4
	i = b << 2
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, t, h, i)
b:
	if d == 2 {
		p = 0
		goto c
	}
	c = g + 8
	j = 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
f:
	f = j + 2
	if b&-2 != f {
		c = c + 8
		j = f
		goto d
	}
	if b&1 == 0 {
		goto a
	}
	p = f
c:
	q = *(*int32)(unsafe.Add(a, uint32(h+p<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
a:
	return e
}
func Fn6997(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G10
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = b + 859240
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = b + 859000
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = b + 858692
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G14
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+56908, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn7033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn7021(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[276])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn7059(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7072(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7074(m *base.Module, l0 int32) {
	a := m.M
	var c, j, k, l, n, e, o, p, q, b, f, g, r, h, d, s int32
	var i, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if j == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&64 == 0 {
		e = c
		goto e
	}
	l = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = n
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p != o+3858 {
		goto a
	}
	q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if q != 0 {
		goto c
	}
a:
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
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	if 7 < d {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if s != 12 {
		goto d
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+856948+d<<2+2992))) = l0
	return
c:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)+160))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn7185(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7055(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn7255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn7242(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn7307(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn7343(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn7376(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7389(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn7500(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7374(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn7539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn7530(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[280])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn7600(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7635(m *base.Module) int32 {
	a := m.M
	var k, b, c, l, n, d, e, o, f, g, p, h, q, r, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	f = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	h = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287]))) = h
	if h == 0 {
		goto a
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = m.G1
	i = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288]))) = i
	if i != 0 {
		j = 0
		goto b
	}
a:
	j = -1
b:
	m.G0 = b + 16
	return j
}
func Fn7654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn7646(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn7743(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7744(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7741(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn7800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn7783(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[290])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn7823(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7835(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn7929(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7819(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn7983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn7984(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn8009(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8021(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn8109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn8004(m, r, l2)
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
	Fn8110(m, c)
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
func Fn8161(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8172(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn8285(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, d, h, i, j int32
	var k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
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
	l = m.G1
	Fn8287(m, l+77783, 1207, l+1665)
	a = m.M
	return 0
b:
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
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn8286(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, d, h, i, j int32
	var k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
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
	l = m.G1
	Fn8287(m, l+77783, 1221, l+1665)
	a = m.M
	return 0
b:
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
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn8296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn8274(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn8315(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8328(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn8424(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8311(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, f, c, g, n, o, p, q, d, h, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G37
	if k != l {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= c {
		goto b
	}
	if c <= f>>1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n+c<<2))) = l1
a:
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, q, b+8, int32(-2147483646), int32(0))
	a = m.M
	if d != 0 {
		goto f
	}
	e = -1
	goto c
b:
	o = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	if 0 <= o {
		goto a
	}
	e = -1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn8586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn8545(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[295])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn8591(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8598(m *base.Module, l0 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8582(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8665(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8679(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8792(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8661(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn8827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn8623(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn8859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn8660(m, r, l2)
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
	Fn8860(m, c)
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
func Fn8915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn8906(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+52517, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[297])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn8938(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8951(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9059(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8934(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn9239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn9244(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[298])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn9263(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G19
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn9276(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9381(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G27
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn9259(m, k, u)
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
		q = m.G26
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+104471, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
