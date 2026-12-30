//go:build !arm64 && !amd64

package p163

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162"
	"unsafe"
)

func Fn239(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772836
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = d
	f = Fn262(m, d)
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
			k = m.G19
			if j != k {
			} else {
				l = m.G19
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn253(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn353(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn354(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn353(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn424(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = c + 955880
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = c + 955728
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = c + 955652
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn445(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn543(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn544(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn543(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn650(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn651(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn650(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn748(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = c + 958532
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = c + 958476
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = c + 958428
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn757(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn853(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn854(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn853(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn899(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = c + 959204
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = c + 959144
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = c + 959104
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn951(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn952(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn951(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn986(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn1098(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn1099(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn1099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn1098(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn1200(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn1201(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn1200(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn1346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn1347(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn1348(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn1347(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn1372(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = c + 962960
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = c + 962872
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = c + 962804
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn1596(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = c + 966076
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = c + 966004
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = c + 965952
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn1605(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn1705(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn1706(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn1705(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn1808(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn1809(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn1809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn1808(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn1887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn1888(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn1889(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn1889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn1888(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn1966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn1967(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn1968(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn1968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn1967(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2050(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2051(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn2051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn2050(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn2067(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = c + 969440
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = c + 969324
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = c + 969228
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn2079(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2290(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2291(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn2291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn2290(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn2300(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = c + 970656
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = c + 970544
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = c + 970504
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn2334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn2309(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2410(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2411(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn2411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn2410(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn2470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn2440(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2538(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2539(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn2538(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2692(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2693(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn2692(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn2741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn2715(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn2853(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2912(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, b, c, t, u, i, v, w, x, y, j, k, z, A, d int32
	var B, l, C, n, D, o, p, E, F, e, G, H, I, J, f, q int32
	var r, g int32
	h = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if t == h {
		goto d
	}
	i = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 54900
f:
	m.Env.PyErr_SetString(m, y, i+j)
	a = m.M
	g = h
a:
	m.G0 = b + 16
	return g
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == 0 {
		goto g
	}
	z = m.G5
	A = Fn2880(m, c, k, z, b+8)
	a = m.M
	f = A
b:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 1 {
		goto h
	}
	g = r
	goto a
e:
	j = 54928
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn2879(m, d, D, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 1 {
		goto k
	}
	e = p
c:
	if e != 0 {
		goto l
	}
	G = Fn2881(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn2882(m, c, I, b+8, 0)
	a = m.M
	f = J
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+112))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	e = F
	goto c
k:
	Fn2885(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn2885(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn2970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2975(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2976(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn2976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn2975(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn3088(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn3089(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn3088(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn3148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, y, e, k, l, f, g, n, h, z, o, A, c, p, q int32
	var d, B, r, s, i, t, C, u, v, D, w, E, F, G, H, j int32
	_ = G
	x = m.G0
	b = x - 32
	m.G0 = b
	y = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if y == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, z, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	B = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if B == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if C == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn3147(m, r, l1, e, b+20)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 44495
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, w+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn3219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn3226(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn3468(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn3820(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn3880(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn3881(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn3881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn3880(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn3953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn3935(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn4130(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn4215(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn4216(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn4216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn4215(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn4488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, y, e, k, l, f, g, n, h, z, o, A, c, p, q int32
	var d, B, r, s, i, t, C, u, v, D, w, E, F, G, H, j int32
	_ = G
	x = m.G0
	b = x - 32
	m.G0 = b
	y = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if y == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, z, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	B = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if B == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if C == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn4487(m, r, l1, e, b+20)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 97431
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, w+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn4535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn4517(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn4603(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn4604(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn4603(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn4717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn4718(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn4719(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn4719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn4718(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn4852(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn4853(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn4853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn4852(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn5123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5124(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5125(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn5124(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn5187(m *base.Module) int32 {
	a := m.M
	var q, b, d, r, e, f, s, g, h, c, t, u, v, w, x, y int32
	var z, A, B, C, i, j, D, k, l, E, n, F, G, o, p int32
	q = m.G0
	b = q - 48
	m.G0 = b
	d = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	e = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	g = m.G5
	h = m.Env.PySlice_New(m, g, g, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	i = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97]))) = n
	if n == 0 {
		goto a
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = m.G1
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98]))) = o
	if o != 0 {
		p = 0
		goto b
	}
a:
	p = -1
b:
	m.G0 = b + 48
	return p
}
func Fn5240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5242(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5243(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn5242(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn5357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5358(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5359(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn5358(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn5390(m *base.Module) int32 {
	a := m.M
	var l, c, g, n, h, o, i, p, q, r, s, t, u, e, v, j int32
	var w, k, x, y, z, A, B, C, b, d, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	c = l - 32
	m.G0 = c
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, c+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
		j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, c+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(c)+28))
		if k != 0 {
			b = m.G1
			d = m.G16
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = d
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = d
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = d
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = b + 999324
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = b + 999372
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = b + 999120
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = b + 999004
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, c+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[107]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, c)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))) = 0
		f = -1
	}
	m.G0 = c + 32
	return f
}
func Fn5520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5521(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5522(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn5521(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5637(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5638(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn5637(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn5760(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, w, h, i, c, j, k, x, l, n, d, o, p, y int32
	var q, r, e, s, t, z, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
	} else {
		w = m.G5
		*(*int32)(unsafe.Add(a, uint32(w))) = g + 1
	}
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		x = m.G5
		*(*int32)(unsafe.Add(a, uint32(x))) = k + 1
	}
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		y = m.G5
		*(*int32)(unsafe.Add(a, uint32(y))) = p + 1
	}
	if d == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		z = m.G5
		*(*int32)(unsafe.Add(a, uint32(z))) = t + 1
	}
	if e == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5904(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5905(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn5904(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn6034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, A, g, h, k, B, l, i, n, o, C, D, p, j, q int32
	var E, e, F, G, H, I, b, r, s, t, u, J, f, v, w, x int32
	var y, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = m.G55
	if d == z {
		goto b
	}
	A = m.G48
	if d == A {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto e
	}
	h = d
f:
	if h == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+128))
	B = m.G55
	if k != B {
		h = k
		goto f
	}
b:
	e = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F == e {
		c = e
		goto c
	}
	G = m.G55
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	I = *(*int32)(unsafe.Add(a, uint32(H)+112))
	b = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if b != l0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = e
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		y = b
		goto d
	}
	c = e
c:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = 0
	goto c
a:
	J = m.G1
	f = Fn6036(m, J+1000352, l0, l1)
	a = m.M
	if f != 0 {
		goto i
	}
	return -1
g:
	j = d
j:
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	E = m.G48
	if q != E {
		j = q
		goto j
	}
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l < 1 {
		goto a
	}
	i = g + 16
	n = l
k:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	C = m.G55
	if o == C {
		goto b
	}
	D = m.G48
	if o == D {
		goto b
	}
	p = n + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	n = p
	goto k
h:
	if b == 0 {
		return -1
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
i:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = v
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = v
		goto c
	}
	y = f
	goto d
}
func Fn6183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, l, b, n, r, D, s, t, u, o, E, p, f, v, d, g int32
	var w, q, x, h, y, i, j, k, z, A, e, B, C int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(uint32(c)>>3) & 1
	b = m.Env.PyTuple_New(m, l)
	a = m.M
	if b == 0 {
		return 0
	}
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		s = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = D
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
d:
	t = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if t != 0 {
		goto f
	}
	e = 0
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	return e
f:
	u = 0
	if l4 == u {
		d = u
		goto b
	}
	o = 0
	E = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	p = E<<1&-4 + 4
	f = m.Env.PyBytes_FromStringAndSize(m, o, p)
	a = m.M
	if f == o {
		e = o
		goto a
	}
	v = m.Env.PyBytes_AsString(m, f)
	a = m.M
	if v != 0 {
		goto g
	}
	j = f
	k = 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		e = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto a
b:
	g = 1
	w = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112])))
	if d != 0 {
		goto i
	}
	x = q
j:
	h = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[113])))
	if l4 != 0 {
		goto k
	}
	y = q
l:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&g, int32(uint32(c)>>(uint(g)%32))&g, int32(uint32(c)>>2)&g, l, int32(0), int32(uint32(c)>>4)&1023, x, h, h, t, h, h, l2, l3, l3, int32(uint32(c)>>14)&31, y, q)
	a = m.M
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
m:
	if d == 0 {
		e = i
		goto a
	}
	j = d
	k = i
	goto h
g:
	if p == 0 {
		d = f
		goto b
	}
	base.MemoryFill(m, v, int32(0), p)
	d = f
	goto b
i:
	x = d
	goto j
k:
	y = l4
	goto l
}
func Fn6237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, A, g, h, k, B, l, i, n, o, C, D, p, j, q int32
	var E, e, F, G, H, I, b, r, s, t, u, J, f, v, w, x int32
	var y, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = m.G55
	if d == z {
		goto b
	}
	A = m.G48
	if d == A {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto e
	}
	h = d
f:
	if h == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+128))
	B = m.G55
	if k != B {
		h = k
		goto f
	}
b:
	e = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F == e {
		c = e
		goto c
	}
	G = m.G55
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	I = *(*int32)(unsafe.Add(a, uint32(H)+112))
	b = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if b != l0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = e
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		y = b
		goto d
	}
	c = e
c:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = 0
	goto c
a:
	J = m.G1
	f = Fn6249(m, J+1008472, l0, l1)
	a = m.M
	if f != 0 {
		goto i
	}
	return -1
g:
	j = d
j:
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	E = m.G48
	if q != E {
		j = q
		goto j
	}
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l < 1 {
		goto a
	}
	i = g + 16
	n = l
k:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	C = m.G55
	if o == C {
		goto b
	}
	D = m.G48
	if o == D {
		goto b
	}
	p = n + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	n = p
	goto k
h:
	if b == 0 {
		return -1
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
i:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = v
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = v
		goto c
	}
	y = f
	goto d
}
func Fn6267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn6238(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn6341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn6342(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn6343(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn6343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn6342(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn6483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn6484(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn6485(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn6485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn6484(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn6563(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn6537(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn6837(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn6838(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn6837(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn6867(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = c + 1015096
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = c + 1015020
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = c + 1014980
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn7077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, y, e, k, l, f, g, n, h, z, o, A, c, p, q int32
	var d, B, r, s, i, t, C, u, v, D, w, E, F, G, H, j int32
	_ = G
	x = m.G0
	b = x - 32
	m.G0 = b
	y = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if y == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, z, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	B = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if B == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if C == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn7076(m, r, l1, e, b+20)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 55637
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, w+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn7149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn7150(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn7151(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn7150(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn7221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn7222(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn7223(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn7223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn7222(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn7312(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn7313(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn7312(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn7579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn7580(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn7581(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn7580(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn7717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn7718(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn7719(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn7719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn7718(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn7790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn7791(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn7792(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn7792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn7791(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn7871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, f, q, c, g, d, h, r, s, i, j, k, l, n, e int32
	var t, u, v, o int32
	_ = v
	p = m.G0
	b = p - 32
	m.G0 = b
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto b
	}
	q = m.G1
	Fn7872(m, q+104148, l3)
	a = m.M
c:
	o = m.G1
	Fn7832(m, o+102934, 34, o+1809)
	a = m.M
a:
	m.G0 = b + 32
	return 0
b:
	if l2 != 2 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
g:
	r = m.G44
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn7873(m, s)
	a = m.M
	i = m.G1
	Fn7832(m, i+102934, 48, i+1809)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27635
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, e+124861, b)
	a = m.M
	goto c
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, f, q, c, g, d, h, r, s, i, j, k, l, n, e int32
	var t, u, v, o int32
	_ = v
	p = m.G0
	b = p - 32
	m.G0 = b
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto b
	}
	q = m.G1
	Fn7872(m, q+82298, l3)
	a = m.M
c:
	o = m.G1
	Fn7832(m, o+81939, 50, o+1809)
	a = m.M
a:
	m.G0 = b + 32
	return 0
b:
	if l2 != 2 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
g:
	r = m.G44
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn7873(m, s)
	a = m.M
	i = m.G1
	Fn7832(m, i+81939, 64, i+1809)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 82298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27635
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, e+124861, b)
	a = m.M
	goto c
}
func Fn7875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, f, q, c, g, d, h, r, s, i, j, k, l, n, e int32
	var t, u, v, o int32
	_ = v
	p = m.G0
	b = p - 32
	m.G0 = b
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto b
	}
	q = m.G1
	Fn7872(m, q+104148, l3)
	a = m.M
c:
	o = m.G1
	Fn7832(m, o+103155, 70, o+1809)
	a = m.M
a:
	m.G0 = b + 32
	return 0
b:
	if l2 != 2 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
g:
	r = m.G44
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn7873(m, s)
	a = m.M
	i = m.G1
	Fn7832(m, i+103155, 83, i+1809)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27635
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, e+124861, b)
	a = m.M
	goto c
}
func Fn7876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, f, q, c, g, d, h, r, s, i, j, k, l, n, e int32
	var t, u, v, o int32
	_ = v
	p = m.G0
	b = p - 32
	m.G0 = b
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto b
	}
	q = m.G1
	Fn7872(m, q+82747, l3)
	a = m.M
c:
	o = m.G1
	Fn7832(m, o+82631, 85, o+1809)
	a = m.M
a:
	m.G0 = b + 32
	return 0
b:
	if l2 != 2 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
g:
	r = m.G44
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn7873(m, s)
	a = m.M
	i = m.G1
	Fn7832(m, i+82631, 98, i+1809)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 82747
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27635
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, e+124861, b)
	a = m.M
	goto c
}
func Fn7877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, f, q, c, g, d, h, r, s, i, j, k, l, n, e int32
	var t, u, v, o int32
	_ = v
	p = m.G0
	b = p - 32
	m.G0 = b
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto b
	}
	q = m.G1
	Fn7872(m, q+82298, l3)
	a = m.M
c:
	o = m.G1
	Fn7832(m, o+82190, 100, o+1809)
	a = m.M
a:
	m.G0 = b + 32
	return 0
b:
	if l2 != 2 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
g:
	r = m.G44
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn7873(m, s)
	a = m.M
	i = m.G1
	Fn7832(m, i+82190, 114, i+1809)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 82298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27635
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, e+124861, b)
	a = m.M
	goto c
}
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn7880(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn7881(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn7881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn7880(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn8050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn8051(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn8052(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn8052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn8051(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn8266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn8267(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn8268(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn8268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn8267(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn8310(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn8626(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, w, h, i, c, j, k, x, l, n, d, o, p, y int32
	var q, r, e, s, t, z, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
	} else {
		w = m.G5
		*(*int32)(unsafe.Add(a, uint32(w))) = g + 1
	}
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		x = m.G5
		*(*int32)(unsafe.Add(a, uint32(x))) = k + 1
	}
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		y = m.G5
		*(*int32)(unsafe.Add(a, uint32(y))) = p + 1
	}
	if d == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		z = m.G5
		*(*int32)(unsafe.Add(a, uint32(z))) = t + 1
	}
	if e == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn8679(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn8680(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn8680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn8679(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn8836(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, w, h, i, c, j, k, x, l, n, d, o, p, y int32
	var q, r, e, s, t, z, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
	} else {
		w = m.G5
		*(*int32)(unsafe.Add(a, uint32(w))) = g + 1
	}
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		x = m.G5
		*(*int32)(unsafe.Add(a, uint32(x))) = k + 1
	}
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		y = m.G5
		*(*int32)(unsafe.Add(a, uint32(y))) = p + 1
	}
	if d == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		z = m.G5
		*(*int32)(unsafe.Add(a, uint32(z))) = t + 1
	}
	if e == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn8908(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn8909(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn8909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn8908(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn9136(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = c + 1041476
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = c + 1041264
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = c + 1041140
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn9212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn9213(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn9214(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn9214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn9213(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn9401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn9402(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn9403(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn9403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn9402(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn9603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn9604(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn9605(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn9605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn9604(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn9762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn9763(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn9764(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn9764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn9763(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn9957(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn9965(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn10039(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = c + 1050556
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = c + 1050408
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = c + 1050352
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn10181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn10182(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn10183(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn10183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn10182(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn10416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn10417(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn10418(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn10418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn10417(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn10623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn10598(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn10668(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, w, h, i, c, j, k, x, l, n, d, o, p, y int32
	var q, r, e, s, t, z, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
	} else {
		w = m.G5
		*(*int32)(unsafe.Add(a, uint32(w))) = g + 1
	}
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		x = m.G5
		*(*int32)(unsafe.Add(a, uint32(x))) = k + 1
	}
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		y = m.G5
		*(*int32)(unsafe.Add(a, uint32(y))) = p + 1
	}
	if d == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		z = m.G5
		*(*int32)(unsafe.Add(a, uint32(z))) = t + 1
	}
	if e == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn10838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn10846(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn10847(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn10847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn10846(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn10890(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = c + 1058800
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = c + 1058660
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = c + 1058600
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[154]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[149]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn11255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn11241(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn11337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn11338(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn11339(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn11339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn11338(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn11377(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = c + 1063500
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))) = c + 1063428
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))) = c + 1063376
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71504, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[165]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71504, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn11533(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn11825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn11826(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn11827(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125276, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn11827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn11826(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125276, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
