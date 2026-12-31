//go:build !arm64 && !amd64

package p171

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170"
	"unsafe"
)

func Fn318(m *base.Module, l0 int32, l1 int32) int32 {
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
	if n != k+8 {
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
	*(*int32)(unsafe.Add(a, uint32(g+905156+c<<2+3016))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
func Fn365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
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
func Fn409(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn276(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn439(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, o, p, e, f, q, g, r, h, s, i, t, u int32
	var j int32
	var k, b, v float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G25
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
	q = m.G39
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if q != g {
		j = g
		goto c
	}
	r = m.G39
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto a
	}
	s = m.G39
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i != 0 {
		goto a
	}
	t = m.G39
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a:
	u = m.G1
	Fn426(m, l0, l1, u+106362, l2)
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
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn601(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = b + 909600
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = b + 909532
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b + 909476
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn659(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn728(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn733(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn642(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn820(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn1038(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn804(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1066(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn1229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn1257(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1272(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1369(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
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
func Fn1420(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1353(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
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
func Fn1511(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn1606(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1608(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1668(m *base.Module, l0 int32) {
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
	if n != k+795 {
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
	*(*int32)(unsafe.Add(a, uint32(g+919252+c<<2+1004))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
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
func Fn1741(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1726(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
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
func Fn1831(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b + 921188
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b + 921172
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b + 921156
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn1954(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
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
func Fn2040(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn2109(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2112(m *base.Module, l0 int32) {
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
	if n != k+1006 {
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
	*(*int32)(unsafe.Add(a, uint32(g+922548+c<<2+1384))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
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
func Fn2166(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2093(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn2174(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn2304(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn2357(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2288(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn2443(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = b + 926324
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = b + 926268
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b + 926244
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn2493(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn2551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn2475(m, r, l2)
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
	Fn2553(m, c)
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
func Fn2632(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2642(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+926532+g<<2)+2556))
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
func Fn2658(m *base.Module, l0 int32) {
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
	if n != k+1301 {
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
	*(*int32)(unsafe.Add(a, uint32(g+926532+c<<2+2592))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn2728(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2615(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn2798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn2614(m, r, l2)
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
	Fn2799(m, c)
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
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn2963(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2966(m *base.Module, l0 int32) {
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
	if n != k+1491 {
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
	*(*int32)(unsafe.Add(a, uint32(g+929780+c<<2+708))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn3025(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2947(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3099(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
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
func Fn3159(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3083(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3274(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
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
func Fn3352(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3267(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3381(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = b + 934072
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = b + 934000
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b + 933972
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn3435(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn3592(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3603(m *base.Module, l0 int32) {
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
	if n != k+1839 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+934404+c<<2+1820))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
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
func Fn3683(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3576(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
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
func Fn3853(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3880(m *base.Module, l0 int32) {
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
	if n != k+1990 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+936772+c<<2+2312))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3896(m *base.Module, l0 int32) {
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
	if n != k+1996 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+936772+c<<2+2420))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3929(m *base.Module, l0 int32) {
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
	if n != k+2008 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+936772+c<<2+2636))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn3980(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3845(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn4037(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = b + 939924
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = b + 939872
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = b + 939856
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[76]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4090(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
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
func Fn4214(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn4325(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = b + 942084
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = b + 942016
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = b + 941996
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4383(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4413(m *base.Module, l0 int32) {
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
	if n != k+2329 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+941428+c<<2+836))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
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
func Fn4482(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = b + 943144
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = b + 943048
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = b + 943000
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4537(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4540(m *base.Module, l0 int32) {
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
	if n != k+2416 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+942356+c<<2+880))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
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
func Fn4707(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4780(m *base.Module, l0 int32) {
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
	if n != k+2508 {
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
	*(*int32)(unsafe.Add(a, uint32(g+943364+c<<2+3752))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4796(m *base.Module, l0 int32) {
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
	if n != k+2514 {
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
	*(*int32)(unsafe.Add(a, uint32(g+943364+c<<2+3860))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4812(m *base.Module, l0 int32) {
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
	if n != k+2520 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+943364+c<<2+3968))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+943364+g<<2)+uint32(_consts[109])))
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
func Fn4914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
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
func Fn4919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, e, k, l, n, f, g, o, a, p, q, r, s, t, c, h int32
	var i, d int32
	j = m.G5
	if l1 == j {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = m.G25
	if e == k {
		goto a
	}
	l = m.G27
	if e != l {
		goto d
	}
	if l0 != l1 {
		goto a
	}
	return 0
b:
	return d
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	n = m.G33
	if e != n {
		goto a
	}
	if l0 == l1 {
		return 0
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
	return base.B2i32(0 < g)
e:
	p = m.G26
	if a == p {
		goto c
	}
	q = m.G14
	if a == q {
		goto c
	}
	r = m.G5
	if a != r {
		goto g
	}
c:
	s = m.G26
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
func Fn4934(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn4694(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn5063(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = b + 949320
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = b + 949228
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = b + 949180
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn5115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120])))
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
func Fn5211(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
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
func Fn5292(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = b + 950612
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = b + 950556
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = b + 950536
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[127]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn5429(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn5447(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+950932+g<<2)+352))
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
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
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
func Fn5646(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5649(m *base.Module, l0 int32) {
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
	if n != k+3068 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+952564+c<<2+1572))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn5759(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5762(m *base.Module, l0 int32) {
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
	if n != k+3126 {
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
	*(*int32)(unsafe.Add(a, uint32(g+954228+c<<2+1868))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5775(m *base.Module, l0 int32) {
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
	if n != k+3130 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+954228+c<<2+1940))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn5819(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn5742(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn6033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn6143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn6305(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6360(m *base.Module, l0 int32) {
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
	if n != k+3394 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+958836+c<<2)+uint32(_consts[145]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6365(m *base.Module, l0 int32) {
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
	if n != k+3396 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+958836+c<<2)+uint32(_consts[147]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6381(m *base.Module, l0 int32) {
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
	if n != k+3402 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+958836+c<<2)+uint32(_consts[149]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6397(m *base.Module, l0 int32) {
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
	if n != k+3408 {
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
	*(*int32)(unsafe.Add(a, uint32(g+958836+c<<2)+uint32(_consts[151]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6407(m *base.Module, l0 int32) {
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
	if n != k+3412 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+958836+c<<2)+uint32(_consts[153]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6424(m *base.Module, l0 int32) {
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
	if n != k+3418 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+958836+c<<2)+uint32(_consts[155]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+958836+g<<2)+uint32(_consts[158])))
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
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn6741(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn6292(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn6779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, g, p, q, r, b, s, t, d, h, i, j, k int32
	var l, e int32
	_ = r
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if f != 0 {
		goto b
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 80694
	p = m.G17
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_Format(m, q, g+67446, c)
	a = m.M
c:
	j = 0
d:
	Fn6160(m, j)
	a = m.M
	k = 0
	Fn6160(m, k)
	a = m.M
	l = m.G1
	Fn6255(m, l+51502, 735, l+2714)
	a = m.M
	e = k
a:
	m.G0 = c + 16
	return e
b:
	b = Fn6767(m, f, l1)
	a = m.M
	if b == 0 {
		goto c
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	d = m.Env.PyNumber_Add(m, b, t)
	a = m.M
	if d == 0 {
		j = b
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		e = d
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = d
	goto a
}
func Fn6992(m *base.Module) int32 {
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
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = b + 969048
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = b + 968976
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = b + 968952
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn7048(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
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
func Fn7195(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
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
func Fn7271(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7188(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn7293(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = b + 971100
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = b + 971008
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = b + 970980
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn7351(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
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
func Fn7434(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7344(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn7496(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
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
func Fn7601(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7605(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn7660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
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
func Fn7741(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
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
func Fn7874(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7888(m *base.Module, l0 int32) {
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
	if n != k+4469 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+974116+c<<2+1768))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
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
func Fn7980(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7866(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn8201(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8251(m *base.Module, l0 int32) {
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
	if n != k+4648 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+977188+c<<2+2356))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8271(m *base.Module, l0 int32) {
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
	if n != k+4656 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+977188+c<<2+2500))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8220(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+977188+g<<2)+2536))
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
func Fn8287(m *base.Module, l0 int32) {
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
	if n != k+4662 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+977188+c<<2+2608))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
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
func Fn8337(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn8359(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8194(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8477(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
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
func Fn8526(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8461(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8573(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8586(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8616(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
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
func Fn8747(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn8841(m *base.Module, l0 int32) int32 {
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
	Fn8814(m, b)
	a = m.M
	k = 0
	Fn8814(m, k)
	a = m.M
	l = m.G1
	Fn8855(m, l+87632, 35, l+1770)
	a = m.M
	return k
}
func Fn8842(m *base.Module, l0 int32) int32 {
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
	Fn8814(m, b)
	a = m.M
	k = 0
	Fn8814(m, k)
	a = m.M
	l = m.G1
	Fn8855(m, l+87632, 65, l+1770)
	a = m.M
	return k
}
func Fn8893(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8916(m *base.Module, l0 int32) {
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
	if n != k+5027 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+982836+c<<2+2580))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8927(m *base.Module, l0 int32) {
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
	if n != k+5031 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+982836+c<<2+2652))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8945(m *base.Module, l0 int32) {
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
	if n != k+5037 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[198])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+982836+c<<2+2760))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8979(m *base.Module, l0 int32) {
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
	if n != k+5049 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+982836+c<<2+2976))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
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
func Fn9049(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8879(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9075(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn9240(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9249(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985924+g<<2)+1664))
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
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9249(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985924+g<<2)+1808))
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
func Fn9345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[205])))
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
func Fn9363(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn9223(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn9222(m, r, l2)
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
	Fn9368(m, c)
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
func Fn9439(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = b + 988528
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = b + 988448
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = b + 988412
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[211]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn9496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215])))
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
func Fn9579(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[216])))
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
func Fn9645(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn9666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn9564(m, r, l2)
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
	Fn9672(m, c)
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
func Fn9668(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn9565(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9684(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = b + 990164
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = b + 990108
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = b + 990064
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn9746(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9759(m *base.Module, l0 int32) {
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
	if n != k+5523 {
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
	*(*int32)(unsafe.Add(a, uint32(g+989476+c<<2+884))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn9791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn9874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[228])))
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
func Fn9920(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = b + 1009684
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = b + 1009664
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = b + 1009652
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[234]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn9967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[238])))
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
func Fn10066(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[239])))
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
func Fn10122(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn10051(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn10188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, o, p, e, f, q, g, r, h, s, i, t, u int32
	var j int32
	var k, b, v float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G25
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
	q = m.G39
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if q != g {
		j = g
		goto c
	}
	r = m.G39
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto a
	}
	s = m.G39
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i != 0 {
		goto a
	}
	t = m.G39
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a:
	u = m.G1
	Fn10184(m, l0, l1, u+106362, l2)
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
func Fn10213(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn10214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, n, e, f, o, p, q, g, r, h, i, s int32
	var t, u, v, b int32
	j = m.G5
	if l0 == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G27
	if k != l {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(c) {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(d) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = n * (1 - d&3)
	if e != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		b = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
b:
	return b
d:
	u = m.G5
	v = m.Env.PyNumber_Subtract(m, u, l1)
	a = m.M
	b = v
	goto b
a:
	t = Fn10188(m, l0, l1, 0)
	a = m.M
	return t
c:
	r = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto a
	}
	s = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return s
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q&1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		b = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	return l0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = m.Env.PyLong_FromSsize_t(m, o*(1-c&3)-e)
	a = m.M
	return p
}
func Fn10340(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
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
func Fn10411(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn10298(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn10465(m *base.Module) int32 {
	a := m.M
	var k, b, d, l, e, f, g, c, n, o, h, p, q, i, j int32
	var r int64
	k = m.G0
	b = k - 16
	m.G0 = b
	d = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	r = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	g = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246]))) = h
	if h == 0 {
		goto a
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = m.G1
	i = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247]))) = i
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
func Fn10516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[248])))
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
func Fn10591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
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
func Fn10663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[250])))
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
func Fn10775(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10796(m *base.Module, l0 int32) {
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
	if n != k+6051 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1016228+c<<2+3472))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10807(m *base.Module, l0 int32) {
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
	if n != k+6055 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[252])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1016228+c<<2+3544))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10818(m *base.Module, l0 int32) {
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
	if n != k+6059 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1016228+c<<2+3616))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10834(m *base.Module, l0 int32) {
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
	if n != k+6065 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1016228+c<<2+3724))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10877(m *base.Module, l0 int32) {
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
	if n != k+6081 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1016228+c<<2+4012))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[256])))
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
func Fn10931(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn10758(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn11112(m *base.Module, l0 int32) {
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
	if n != k+6324 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1020420+c<<2+680))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[258])))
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
func Fn11162(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn11161(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn11205(m *base.Module, l0 int32) {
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
	if n != k+6372 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[259])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1021188+c<<2+364))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[260])))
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
func Fn11255(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = b + 1022032
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = b + 1021996
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = b + 1021972
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[266]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn11318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[270])))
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
func Fn11377(m *base.Module, l0 int32) {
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
	if n != k+6471 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1022164+c<<2+480))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11383(m *base.Module, l0 int32) {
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
	if n != k+6473 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[272])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1022164+c<<2+516))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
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
func Fn11489(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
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
func Fn11580(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = b + 1023884
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = b + 1023848
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = b + 1023812
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[280]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn11627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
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
func Fn11656(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = b + 1024352
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = b + 1024320
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = b + 1024296
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[290]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn11705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[294])))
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
func Fn11831(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11871(m *base.Module, l0 int32) {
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
	if n != k+6713 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[295])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1024580+c<<2+4072))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11887(m *base.Module, l0 int32) {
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
	if n != k+6719 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[296])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1024580+c<<2)+uint32(_consts[297]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11903(m *base.Module, l0 int32) {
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
	if n != k+6725 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[298])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1024580+c<<2)+uint32(_consts[299]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11909(m *base.Module, l0 int32) {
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
	if n != k+6727 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[300])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[300]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1024580+c<<2)+uint32(_consts[301]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11920(m *base.Module, l0 int32) {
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
	if n != k+6731 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[302])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1024580+c<<2)+uint32(_consts[303]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11936(m *base.Module, l0 int32) {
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
	if n != k+6737 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[304])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1024580+c<<2)+uint32(_consts[305]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[306])))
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
func Fn12054(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn11815(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn12094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, n, e, f, o, p, q, g, r, h, i, s int32
	var t, u, v, b int32
	j = m.G5
	if l0 == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G27
	if k != l {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(c) {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(d) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = n * (1 - d&3)
	if e != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		b = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
b:
	return b
d:
	u = m.G5
	v = m.Env.PyNumber_Subtract(m, u, l1)
	a = m.M
	b = v
	goto b
a:
	t = Fn12037(m, l0, l1)
	a = m.M
	return t
c:
	r = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto a
	}
	s = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return s
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q&1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		b = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	return l0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = m.Env.PyLong_FromSsize_t(m, o*(1-c&3)-e)
	a = m.M
	return p
}
func Fn12108(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29001, c)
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
func Fn12187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, k, v, c, e, l, n, o, p, q, b, r, f, g, h int32
	var w, x, i, s, d, y, z, j int32
	t = m.G5
	if l0 != t {
		goto d
	}
	u = m.G5
	if l1 == u {
		goto b
	}
	return 1
c:
	return base.B2i32(j != 0)
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = y - z
	goto c
a:
	return d
b:
	d = 0
	goto a
d:
	k = 1
	v = m.G5
	if l1 == v {
		d = k
		goto a
	}
	if l0 == l1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != e {
		goto f
	}
	b = int32(uint32(c) >> 3)
g:
	if b == 0 {
		goto b
	}
	if b == 1 {
		goto e
	}
	r = b<<2 + 8
	f = l0 + r
	g = l1 + r
	h = b
h:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	i = w - x
	if uint32(h) < 2 {
		j = i
		goto c
	}
	s = -4
	if i == 0 {
		f = f + s
		g = g + s
		h = h + -1
		goto h
	}
	j = i
	goto c
f:
	l = 3
	n = c & l
	if n != e&l {
		d = k
		goto a
	}
	o = 1
	p = 3
	q = int32(uint32(c) >> (uint(p) % 32))
	if base.B2i32(q-int32(uint32(e)>>(uint(p)%32)) != 0)&base.B2i32(n != o) != 0 {
		d = o
		goto a
	}
	b = q
	goto g
}
func Fn12251(m *base.Module) int32 {
	a := m.M
	var j, b, d, e, f, k, g, c, l, n, o, p, q, r, s, h int32
	var i int32
	var t int64
	j = m.G0
	b = j - 32
	m.G0 = b
	d = m.G1
	t = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	e = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	h = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318]))) = h
	if h != 0 {
		i = 0
		goto b
	}
a:
	i = -1
b:
	m.G0 = b + 32
	return i
}
func Fn12330(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[319])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = b + 1030620
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = b + 1030532
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = b + 1030432
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+77451, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[324]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn12331(m *base.Module) int32 {
	a := m.M
	var l, b, c, n, d, e, o, f, g, p, h, i, q, j, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	h = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[331]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	j = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333]))) = j
	if j != 0 {
		k = 0
		goto b
	}
a:
	k = -1
b:
	m.G0 = b + 16
	return k
}
func Fn12356(m *base.Module, l0 int32) int32 {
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
	Fn12327(m, b)
	a = m.M
	k = 0
	Fn12327(m, k)
	a = m.M
	l = m.G1
	Fn12340(m, l+87804, 221, l+2383)
	a = m.M
	return k
}
func Fn12431(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn12416(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn12535(m *base.Module, l0 int32) int32 {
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
				t = m.G15
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn12517(m, k, u)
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
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+106534, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
