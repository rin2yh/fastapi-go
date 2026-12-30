//go:build !arm64 && !amd64

package p163

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p162"
	"unsafe"
)

func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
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
func Fn312(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn341(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn443(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn454(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn481(m *base.Module, l0 int32) {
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
	if n != k+82 {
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
	*(*int32)(unsafe.Add(a, uint32(g+916500+c<<2)+uint32(_consts[2]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, b, d, e, f, o, p, q, r, s, t, u, v, w, g int32
	var x, h, i, j, y int32
	var z, A, k, l int64
	var B float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.G36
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
	y = m.Env.PyLong_FromLong(m, j+l2)
	a = m.M
	return y
a:
	return h
b:
	t = m.G35
	if c != t {
		goto g
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	u = m.Env.PyFloat_FromDouble(m, base.F64_add(B, base.F64_convert_i32_u(l2)))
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
	o = m.Env.PyLong_FromLongLong(m, l+base.I64_extend_i32_u(l2))
	a = m.M
	return o
h:
	p = m.G36
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return s
i:
	l = 0 - k
	goto j
g:
	v = m.G46
	w = m.G47
	if l3 != 0 {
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
func Fn558(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn441(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, r, s, t, u, v, w, x, h, y, i int32
	var j, c, k, z int32
	var A, B, l, d, n, o int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = m.G36
	if p != q {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		i = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
	return l0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
	c = j
f:
	k = base.I32_div_s(c, l2)
	z = m.Env.PyLong_FromLong(m, k-base.B2i32(c < k*l2))
	a = m.M
	return z
a:
	return i
b:
	w = m.G49
	x = m.G50
	if l3 != 0 {
		goto g
	}
	h = w
h:
	y = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	i = y
	goto a
c:
	f = b & 2
	g = int32(uint32(b) >> 3)
	if g == 1 {
		goto d
	}
	if g != 2 {
		goto i
	}
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	l = A<<30 | B
	if f != 0 {
		goto j
	}
	d = l
k:
	n = base.I64_extend_i32_u(l2)
	o = base.I64_div_s(d, n)
	r = m.Env.PyLong_FromLongLong(m, o-base.I64_extend_i32_u(base.B2i32(d < o*n)))
	a = m.M
	return r
i:
	s = m.G36
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	u = *(*int32)(unsafe.Add(a, uint32(t)+116))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return v
j:
	d = 0 - l
	goto k
g:
	h = x
	goto h
e:
	c = 0 - j
	goto f
}
func Fn670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, p, f, q, g, r, h, s, i, j, k, t, l, u int32
	var n, v, o, b, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto a
	}
	p = m.G41
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if p != f {
		o = f
		goto b
	}
	q = m.G41
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g {
		goto a
	}
	r = m.G41
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	if h != 0 {
		goto a
	}
	s = m.G41
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(k) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = t * (1 - k&3)
d:
	w = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	return w
b:
	return o
c:
	n = 0
	v = m.G1
	Fn524(m, l0, l1, v+124782, n)
	a = m.M
	o = n
	goto b
e:
	l = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if l != -1 {
		b = l
		goto d
	}
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u == 0 {
		b = -1
		goto d
	}
	return 0
}
func Fn678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, n, e, f, o, p, q, g, r, h, i, s int32
	var t, u, v, b int32
	j = m.G5
	if l0 == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G36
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
	t = Fn422(m, l0, l1, 0)
	a = m.M
	return t
c:
	r = m.G36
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
func Fn709(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 10864
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G10
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+30535, c)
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
func Fn965(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn977(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn998(m *base.Module, l0 int32) {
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
	if n != k+409 {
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
	*(*int32)(unsafe.Add(a, uint32(g+923540+c<<2+1072))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1024(m *base.Module, l0 int32) {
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
	if n != k+419 {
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
	*(*int32)(unsafe.Add(a, uint32(g+923540+c<<2+1252))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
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
func Fn1136(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b + 925344
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b + 925324
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b + 925312
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
func Fn1253(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1265(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1268(m *base.Module, l0 int32) {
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
	if n != k+588 {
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
	*(*int32)(unsafe.Add(a, uint32(g+925412+c<<2+980))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1275(m *base.Module, l0 int32) {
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
	if n != k+590 {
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
	*(*int32)(unsafe.Add(a, uint32(g+925412+c<<2+1016))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
func Fn1400(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1413(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1430(m *base.Module, l0 int32) {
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
	if n != k+669 {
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
	*(*int32)(unsafe.Add(a, uint32(g+926532+c<<2+2528))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1435(m *base.Module, l0 int32) {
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
	if n != k+671 {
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
	*(*int32)(unsafe.Add(a, uint32(g+926532+c<<2+2564))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1441(m *base.Module, l0 int32) {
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
	if n != k+673 {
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
	*(*int32)(unsafe.Add(a, uint32(g+926532+c<<2+2600))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1447(m *base.Module, l0 int32) {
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
	if n != k+675 {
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
	*(*int32)(unsafe.Add(a, uint32(g+926532+c<<2+2636))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1453(m *base.Module, l0 int32) {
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
	if n != k+677 {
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
	*(*int32)(unsafe.Add(a, uint32(g+926532+c<<2+2672))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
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
func Fn1531(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1396(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1669(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1686(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1748(m *base.Module, l0 int32) {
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
	if n != k+831 {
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
	*(*int32)(unsafe.Add(a, uint32(g+929412+c<<2+1032))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1727(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929412+g<<2)+1248))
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
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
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
func Fn1848(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn1673(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn1915(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn1926(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
func Fn2059(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2070(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2084(m *base.Module, l0 int32) {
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
	if n != k+1068 {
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
	*(*int32)(unsafe.Add(a, uint32(g+932180+c<<2+772))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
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
func Fn2175(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = b + 933732
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = b + 933676
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = b + 933656
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn2217(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2228(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
func Fn2414(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2430(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2493(m *base.Module, l0 int32) {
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
	if n != k+1234 {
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
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2+3568))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2498(m *base.Module, l0 int32) {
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
	if n != k+1236 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2+3604))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2553(m *base.Module, l0 int32) {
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
	if n != k+1258 {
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
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2+4000))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2558(m *base.Module, l0 int32) {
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
	if n != k+1260 {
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
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2+4036))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2583(m *base.Module, l0 int32) {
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
	if n != k+1270 {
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
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[48]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2634(m *base.Module, l0 int32) {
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
	if n != k+1290 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[50]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2649(m *base.Module, l0 int32) {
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
	if n != k+1296 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[52]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2664(m *base.Module, l0 int32) {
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
	if n != k+1302 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[54]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2669(m *base.Module, l0 int32) {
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
	if n != k+1304 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[56]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2679(m *base.Module, l0 int32) {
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
	if n != k+1308 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[58]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2684(m *base.Module, l0 int32) {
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
	if n != k+1310 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[60]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2694(m *base.Module, l0 int32) {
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
	if n != k+1314 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[62]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2699(m *base.Module, l0 int32) {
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
	if n != k+1316 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[64]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2704(m *base.Module, l0 int32) {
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
	if n != k+1318 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[66]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2709(m *base.Module, l0 int32) {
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
	if n != k+1320 {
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
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[68]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2714(m *base.Module, l0 int32) {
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
	if n != k+1322 {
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
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[70]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2729(m *base.Module, l0 int32) {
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
	if n != k+1328 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[72]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2759(m *base.Module, l0 int32) {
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
	if n != k+1340 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[74]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2764(m *base.Module, l0 int32) {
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
	if n != k+1342 {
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
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[76]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2799(m *base.Module, l0 int32) {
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
	if n != k+1356 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933860+c<<2)+uint32(_consts[78]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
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
func Fn3082(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn2418(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3101(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = b + 941264
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = b + 941208
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = b + 941192
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn3148(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3159(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3173(m *base.Module, l0 int32) {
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
	if n != k+1882 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+940676+c<<2+656))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3180(m *base.Module, l0 int32) {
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
	if n != k+1884 {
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
	*(*int32)(unsafe.Add(a, uint32(g+940676+c<<2+692))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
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
func Fn3285(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3295(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3492(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3513(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942068+g<<2)+1880))
		c = 0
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
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3513(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942068+g<<2)+2420))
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
func Fn3635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
func Fn3671(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn3485(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn3783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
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
func Fn3854(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn3865(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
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
func Fn4039(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4051(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4064(m *base.Module, l0 int32) {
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
	if n != k+2401 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2172))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4071(m *base.Module, l0 int32) {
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
	if n != k+2403 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2208))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4076(m *base.Module, l0 int32) {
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
	if n != k+2405 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2244))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4086(m *base.Module, l0 int32) {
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
	if n != k+2409 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2316))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4091(m *base.Module, l0 int32) {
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
	if n != k+2411 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2352))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4101(m *base.Module, l0 int32) {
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
	if n != k+2415 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2424))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4106(m *base.Module, l0 int32) {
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
	if n != k+2417 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2460))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4116(m *base.Module, l0 int32) {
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
	if n != k+2421 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2532))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4131(m *base.Module, l0 int32) {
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
	if n != k+2427 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2640))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4141(m *base.Module, l0 int32) {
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
	if n != k+2431 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2712))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4146(m *base.Module, l0 int32) {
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
	if n != k+2433 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2748))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4151(m *base.Module, l0 int32) {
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
	if n != k+2435 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2784))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4161(m *base.Module, l0 int32) {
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
	if n != k+2439 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2856))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4171(m *base.Module, l0 int32) {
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
	if n != k+2443 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+2928))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4181(m *base.Module, l0 int32) {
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
	if n != k+2447 {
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
	*(*int32)(unsafe.Add(a, uint32(g+945828+c<<2+3000))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
func Fn4426(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4438(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4475(m *base.Module, l0 int32) {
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
	if n != k+2713 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+948964+c<<2+1340))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4480(m *base.Module, l0 int32) {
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
	if n != k+2715 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+948964+c<<2+1376))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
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
func Fn4665(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn4676(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4717(m *base.Module, l0 int32) {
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
	if n != k+2840 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+950436+c<<2+1760))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4995(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = b + 953724
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = b + 953688
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = b + 953664
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[125]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn5033(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5043(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5192(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5283(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5294(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5603(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5613(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5757(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn5768(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn5788(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+957700+g<<2)+1472))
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
func Fn6015(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6026(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6168(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = b + 961104
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = b + 961040
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = b + 961024
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn6209(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6218(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6338(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6349(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6585(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6597(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6797(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = b + 966060
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = b + 965996
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = b + 965932
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn6852(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn6864(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6986(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn6856(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn7101(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7118(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn7160(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966500+g<<2)+1740))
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
func Fn7197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7160(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966500+g<<2)+1884))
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
func Fn7247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
func Fn7425(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = b + 970400
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = b + 970332
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = b + 970308
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn7476(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7487(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7642(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7653(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7776(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = b + 972700
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = b + 972588
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = b + 972548
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn7825(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn7836(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7915(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn7829(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8011(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8022(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8041(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+973012+g<<2)+1096))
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
func Fn8230(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8242(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8469(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8480(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8543(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8473(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8625(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8637(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8708(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8629(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn8779(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8789(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8899(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn8912(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8996(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn8895(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9239(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn9252(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9579(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn9243(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn9803(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = b + 988916
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = b + 988788
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = b + 988724
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn9853(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn9865(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9886(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+987844+g<<2)+1248))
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
func Fn9960(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn9857(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn10014(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = b + 989712
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = b + 989668
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = b + 989644
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn10079(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10096(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = b + 990448
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = b + 990428
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = b + 990408
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn10166(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10172(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = b + 990864
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = b + 990840
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = b + 990828
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn10300(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10311(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10748(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10917(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn10928(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11013(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = b + 998288
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = b + 998020
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = b + 997936
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn11079(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn11091(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11213(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn11083(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn11349(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = b + 1000856
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = b + 1000732
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = b + 1000640
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn11425(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn11516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, o, p, e, f, q, g, r, h, s, i, t, u int32
	var j int32
	var k, b, v float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G35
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
	q = m.G41
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if q != g {
		j = g
		goto c
	}
	r = m.G41
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto a
	}
	s = m.G41
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i != 0 {
		goto a
	}
	t = m.G41
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a:
	u = m.G1
	Fn11470(m, l0, l1, u+124778, l2)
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
func Fn11545(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn11426(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn11615(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn11626(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11753(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn11619(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn11809(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn11820(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11983(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn11995(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12267(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn12277(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12380(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn12390(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12482(m *base.Module) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = b + 1008188
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = b + 1008128
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = b + 1008088
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[234]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn12579(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn12595(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = b + 1008852
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = b + 1008792
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = b + 1008780
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn12657(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn12732(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn12743(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn12763(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1008980+g<<2)+2596))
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
func Fn12864(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn12735(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn13030(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn13070(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn13031(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn13154(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn13175(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn13244(m *base.Module, l0 int32) int32 {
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
func Fn13330(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = b + 1014912
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = b + 1014848
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = b + 1014828
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G15
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+90162, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[254]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn13411(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn13488(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn13500(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn13483(m, r, l2)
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
	Fn13643(m, c)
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
func Fn13764(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn13768(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn13765(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn13878(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn13969(m *base.Module, l0 int32, l1 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn13971(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn13973(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn14095(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn14112(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, g, q, r, s, t, h, b, u, i, v, w, c, d int32
	var e, x, j, k, f, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		l = 0
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = m.G5
	if l2 == p {
		goto d
	}
	g = 449
	if l2 == 0 {
		d = g
		goto a
	}
	q = m.G1
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+79133)
	a = m.M
	d = g
a:
	e = 0
	Fn14020(m, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if x == e {
		f = e
		goto b
	}
	j = 0
	Fn14333(m, j)
	a = m.M
	k = m.G1
	Fn14065(m, k+110382, d, k+2827)
	a = m.M
	f = j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn14076(m, l0)
	a = m.M
	l = f
c:
	return l
d:
	t = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[258])))
	b = *(*int32)(unsafe.Add(a, uint32(o)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(u)+72))
	if i == 0 {
		goto e
	}
	v = m.T0[i].(func(*base.Module, int32, int32) int32)(m, b, h)
	a = m.M
	c = v
f:
	if c != 0 {
		f = c
		goto b
	}
	d = 450
	goto a
e:
	w = m.Env.PyObject_GetAttr(m, b, h)
	a = m.M
	c = w
	goto f
}
func Fn14400(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn14099(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn14437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, g, q, r, s, t, h, b, u, i, v, w, c, d int32
	var e, x, j, k, f, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		l = 0
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = m.G5
	if l2 == p {
		goto d
	}
	g = 840
	if l2 == 0 {
		d = g
		goto a
	}
	q = m.G1
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+79133)
	a = m.M
	d = g
a:
	e = 0
	Fn14020(m, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if x == e {
		f = e
		goto b
	}
	j = 0
	Fn14333(m, j)
	a = m.M
	k = m.G1
	Fn14065(m, k+110382, d, k+2827)
	a = m.M
	f = j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn14076(m, l0)
	a = m.M
	l = f
c:
	return l
d:
	t = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[259])))
	b = *(*int32)(unsafe.Add(a, uint32(o)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(u)+72))
	if i == 0 {
		goto e
	}
	v = m.T0[i].(func(*base.Module, int32, int32) int32)(m, b, h)
	a = m.M
	c = v
f:
	if c != 0 {
		f = c
		goto b
	}
	d = 841
	goto a
e:
	w = m.Env.PyObject_GetAttr(m, b, h)
	a = m.M
	c = w
	goto f
}
func Fn14540(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn14543(m *base.Module, l0 int32) int32 {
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
				t = m.G22
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = Fn14538(m, k, u)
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
		q = m.G25
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = m.Env.PyErr_Format(m, r, p+124907, d)
		a = m.M
		b = -1
	}
	m.G0 = d + 16
	return b
}
func Fn14638(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn14670(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = m.G14
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
