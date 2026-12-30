//go:build !arm64 && !amd64

package p155

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p154"
	"unsafe"
)

func Fn276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
func Fn278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn279(m, g, l2, d, b+12, l6)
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
	F = Fn280(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn279(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn1073(m, g, l2, d, b+12, l6)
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
	F = Fn1074(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn1074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn1073(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn1186(m, g, l2, d, b+12, l6)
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
	F = Fn1187(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn1186(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn1774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn1857(m, g, l2, d, b+12, l6)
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
	F = Fn1858(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn1858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn1857(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn1934(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn1903(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn1902(m, d, D, b+12)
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
	G = Fn1904(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn1905(m, c, I, b+8, 0)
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
	Fn1908(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn1908(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn1986(m, g, l2, d, b+12, l6)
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
	F = Fn1987(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn1986(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn2139(m, g, l2, d, b+12, l6)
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
	F = Fn2140(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn2139(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn2267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn2269(m, g, l2, d, b+12, l6)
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
	F = Fn2270(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn2269(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn2878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn2879(m, g, l2, d, b+12, l6)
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
	F = Fn2880(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn2880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn2879(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn3219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn3220(m, g, l2, d, b+12, l6)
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
	F = Fn3221(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn3221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn3220(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn3304(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn3272(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn3271(m, d, D, b+12)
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
	G = Fn3273(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn3274(m, c, I, b+8, 0)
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
	Fn3277(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn3277(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn3346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn3345(m, r, l1, e, b+20)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 3400
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, w+125357, b)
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
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn3648(m, g, l2, d, b+12, l6)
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
	F = Fn3649(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn3648(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn3792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn3791(m, r, l1, e, b+20)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 95816
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, w+125357, b)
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
func Fn3873(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn3840(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn3839(m, d, D, b+12)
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
	G = Fn3841(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn3842(m, c, I, b+8, 0)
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
	Fn3846(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn3846(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn3941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn3944(m, g, l2, d, b+12, l6)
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
	F = Fn3945(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn3945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn3944(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn4059(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn4026(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn4025(m, d, D, b+12)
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
	G = Fn4027(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn4028(m, c, I, b+8, 0)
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
	Fn4032(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn4032(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn4122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn4222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn4224(m, g, l2, d, b+12, l6)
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
	F = Fn4225(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn4225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn4224(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn4251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, v, w, x, h, y, z, A, b, i, j, B, C, d, k int32
	var l, n, o, p, q, r, f, g, D, s, e, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		t = 0
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = m.G5
	if l2 == x {
		goto f
	}
	h = 173
	if l2 == 0 {
		f = h
		goto b
	}
	y = m.G1
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.Env.PyErr_SetString(m, A, y+79133)
	a = m.M
	f = h
b:
	g = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if D == g {
		e = g
		goto a
	}
	s = m.G1
	Fn4235(m)
	a = m.M
	Fn4009(m, s+98952, f, s+2358)
	a = m.M
	e = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4020(m, l0)
	a = m.M
	t = e
e:
	m.G0 = c + 16
	return t
f:
	b = *(*int32)(unsafe.Add(a, uint32(w)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, C, c+8, int32(-2147483647), j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		f = 179
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto a
}
func Fn4275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, v, w, x, h, y, z, A, b, i, j, B, C, d, k int32
	var l, n, o, p, q, r, f, g, D, s, e, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		t = 0
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = m.G5
	if l2 == x {
		goto f
	}
	h = 289
	if l2 == 0 {
		f = h
		goto b
	}
	y = m.G1
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.Env.PyErr_SetString(m, A, y+79133)
	a = m.M
	f = h
b:
	g = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if D == g {
		e = g
		goto a
	}
	s = m.G1
	Fn4235(m)
	a = m.M
	Fn4009(m, s+98952, f, s+2358)
	a = m.M
	e = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4020(m, l0)
	a = m.M
	t = e
e:
	m.G0 = c + 16
	return t
f:
	b = *(*int32)(unsafe.Add(a, uint32(w)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, C, c+8, int32(-2147483647), j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		f = 295
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto a
}
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, v, w, x, h, y, z, A, b, i, j, B, C, d, k int32
	var l, n, o, p, q, r, f, g, D, s, e, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		t = 0
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = m.G5
	if l2 == x {
		goto f
	}
	h = 430
	if l2 == 0 {
		f = h
		goto b
	}
	y = m.G1
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.Env.PyErr_SetString(m, A, y+79133)
	a = m.M
	f = h
b:
	g = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if D == g {
		e = g
		goto a
	}
	s = m.G1
	Fn4235(m)
	a = m.M
	Fn4009(m, s+98952, f, s+2358)
	a = m.M
	e = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4020(m, l0)
	a = m.M
	t = e
e:
	m.G0 = c + 16
	return t
f:
	b = *(*int32)(unsafe.Add(a, uint32(w)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, C, c+8, int32(-2147483647), j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		f = 436
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto a
}
func Fn4519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn4520(m, g, l2, d, b+12, l6)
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
	F = Fn4521(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn4521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn4520(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn4583(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = c + 951840
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = c + 951704
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = c + 951648
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+90162, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+90162, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn4684(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn4652(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn4651(m, d, D, b+12)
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
	G = Fn4653(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn4654(m, c, I, b+8, 0)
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
	Fn4658(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn4658(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn4894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn4895(m, g, l2, d, b+12, l6)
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
	F = Fn4896(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn4896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn4895(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn5052(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn5020(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn5019(m, d, D, b+12)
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
	G = Fn5021(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn5022(m, c, I, b+8, 0)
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
	Fn5025(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn5025(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn5094(m, g, l2, d, b+12, l6)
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
	F = Fn5095(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn5095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn5094(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn5180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn5187(m, g, l2, d, b+12, l6)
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
	F = Fn5188(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn5188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn5187(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn5302(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn5271(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn5270(m, d, D, b+12)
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
	G = Fn5272(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn5273(m, c, I, b+8, 0)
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
	Fn5276(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn5276(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn5469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var u, b, v, w, l, d, e, f, g, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, t, A, B, C, D, E, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l4 << 2
	d = l2 + l
	e = 0
d:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto e
	}
	o = n
	h = d + 4
	i = l3 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == g {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn5470(m, g, l2, d, b+12, l6)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l7 == 0 {
		goto j
	}
b:
	t = e + 1
	if t != l5 {
		e = t
		goto d
	}
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	E = Fn5471(m, l0, l2, l3, l4, l5, l6, l7)
	a = m.M
	c = E
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+125357, b)
	a = m.M
	c = -1
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+z<<2))) = k
	goto b
h:
	c = -1
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto b
}
func Fn5621(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn5591(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn5590(m, d, D, b+12)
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
	G = Fn5592(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn5593(m, c, I, b+8, 0)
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
	Fn5596(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn5596(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn5674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn5677(m, g, l2, d, b+12, l6)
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
	F = Fn5678(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn5678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn5677(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn5776(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn5744(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn5743(m, d, D, b+12)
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
	G = Fn5745(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn5746(m, c, I, b+8, 0)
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
	Fn5750(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn5750(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn5791(m *base.Module, l0 int32) int32 {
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
func Fn5896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn5898(m, g, l2, d, b+12, l6)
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
	F = Fn5899(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn5899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn5898(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn6034(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn6003(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn6002(m, d, D, b+12)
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
	G = Fn6004(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn6005(m, c, I, b+8, 0)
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
	Fn6008(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn6008(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn6131(m, g, l2, d, b+12, l6)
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
	F = Fn6132(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn6132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn6131(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn6226(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn6197(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn6196(m, d, D, b+12)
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
	G = Fn6198(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn6199(m, c, I, b+8, 0)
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
	Fn6202(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn6202(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn6267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn6269(m, g, l2, d, b+12, l6)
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
	F = Fn6270(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn6269(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn6357(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn6326(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn6325(m, d, D, b+12)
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
	G = Fn6327(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn6328(m, c, I, b+8, 0)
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
	Fn6331(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn6331(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn6510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn6511(m, g, l2, d, b+12, l6)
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
	F = Fn6512(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn6512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn6511(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn6670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn6714(m, g, l2, d, b+12, l6)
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
	F = Fn6715(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn6715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn6714(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn7182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn7207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn7321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn7324(m, g, l2, d, b+12, l6)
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
	F = Fn7325(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn7325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn7324(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn7495(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn7464(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn7463(m, d, D, b+12)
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
	G = Fn7465(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn7466(m, c, I, b+8, 0)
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
	Fn7469(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn7469(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn7566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn7567(m, g, l2, d, b+12, l6)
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
	F = Fn7568(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn7568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn7567(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn7661(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn7630(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn7629(m, d, D, b+12)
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
	G = Fn7631(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn7632(m, c, I, b+8, 0)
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
	Fn7635(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn7635(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn7734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn7737(m, g, l2, d, b+12, l6)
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
	F = Fn7738(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn7738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn7737(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn7844(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn7813(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn7812(m, d, D, b+12)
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
	G = Fn7814(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn7815(m, c, I, b+8, 0)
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
	Fn7818(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn7818(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn7905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn7908(m, g, l2, d, b+12, l6)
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
	F = Fn7909(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn7909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn7908(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn7932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, v, w, x, h, y, z, A, b, i, j, B, C, d, k int32
	var l, n, o, p, q, r, f, g, D, s, e, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		t = 0
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = m.G5
	if l2 == x {
		goto f
	}
	h = 183
	if l2 == 0 {
		f = h
		goto b
	}
	y = m.G1
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.Env.PyErr_SetString(m, A, y+79133)
	a = m.M
	f = h
b:
	g = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if D == g {
		e = g
		goto a
	}
	s = m.G1
	Fn7925(m)
	a = m.M
	Fn7794(m, s+73993, f, s+729)
	a = m.M
	e = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7807(m, l0)
	a = m.M
	t = e
e:
	m.G0 = c + 16
	return t
f:
	b = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, C, c+8, int32(-2147483647), j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		f = 184
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto a
}
func Fn7945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, v, w, x, h, y, z, A, b, i, j, B, C, d, k int32
	var l, n, o, p, q, r, f, g, D, s, e, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		t = 0
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = m.G5
	if l2 == x {
		goto f
	}
	h = 336
	if l2 == 0 {
		f = h
		goto b
	}
	y = m.G1
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.Env.PyErr_SetString(m, A, y+79133)
	a = m.M
	f = h
b:
	g = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if D == g {
		e = g
		goto a
	}
	s = m.G1
	Fn7925(m)
	a = m.M
	Fn7794(m, s+73993, f, s+729)
	a = m.M
	e = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7807(m, l0)
	a = m.M
	t = e
e:
	m.G0 = c + 16
	return t
f:
	b = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, C, c+8, int32(-2147483647), j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		f = 337
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto a
}
func Fn8030(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn7998(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn7997(m, d, D, b+12)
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
	G = Fn7999(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn8000(m, c, I, b+8, 0)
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
	Fn8004(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn8004(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn8118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn8121(m, g, l2, d, b+12, l6)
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
	F = Fn8122(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn8122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn8121(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn8167(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = c + 975476
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = c + 975328
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = c + 975276
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+90162, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+90162, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn8250(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn8217(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn8216(m, d, D, b+12)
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
	G = Fn8218(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn8219(m, c, I, b+8, 0)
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
	Fn8223(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn8223(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn8314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn8368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn8371(m, g, l2, d, b+12, l6)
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
	F = Fn8372(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn8371(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn8488(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn8457(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn8456(m, d, D, b+12)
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
	G = Fn8458(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn8459(m, c, I, b+8, 0)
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
	Fn8462(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn8462(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn8529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn8534(m, g, l2, d, b+12, l6)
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
	F = Fn8535(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn8534(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn8645(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn8612(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn8611(m, d, D, b+12)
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
	G = Fn8613(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn8614(m, c, I, b+8, 0)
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
	Fn8618(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn8618(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn8693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn8696(m, g, l2, d, b+12, l6)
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
	F = Fn8697(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn8697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn8696(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn8797(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn8767(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn8766(m, d, D, b+12)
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
	G = Fn8768(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn8769(m, c, I, b+8, 0)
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
	Fn8772(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn8772(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn8838(m, r, l1, e, b+20)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 93268
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, w+125357, b)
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
func Fn9139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn9138(m, r, l1, e, b+20)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 106283
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, w+125357, b)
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
func Fn9776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn9777(m, g, l2, d, b+12, l6)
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
	F = Fn9778(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn9778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn9777(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn10063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10067(m, g, l2, d, b+12, l6)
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
	F = Fn10068(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn10068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn10067(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn10145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10147(m, g, l2, d, b+12, l6)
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
	F = Fn10148(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn10148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn10147(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10225(m, g, l2, d, b+12, l6)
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
	F = Fn10226(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn10226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn10225(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn10239(m *base.Module) int32 {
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
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = c + 992116
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = c + 992036
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = c + 991996
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+90162, b+16)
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
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+90162, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn10443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10446(m, g, l2, d, b+12, l6)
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
	F = Fn10447(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn10447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn10446(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn10455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, v, w, x, h, y, z, A, b, i, j, B, C, d, k int32
	var l, n, o, p, q, r, f, g, D, s, e, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		t = 0
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = m.G5
	if l2 == x {
		goto f
	}
	h = 19
	if l2 == 0 {
		f = h
		goto b
	}
	y = m.G1
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.Env.PyErr_SetString(m, A, y+79133)
	a = m.M
	f = h
b:
	g = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if D == g {
		e = g
		goto a
	}
	s = m.G1
	Fn10451(m)
	a = m.M
	Fn10270(m, s+98952, f, s+1767)
	a = m.M
	e = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10281(m, l0)
	a = m.M
	t = e
e:
	m.G0 = c + 16
	return t
f:
	b = *(*int32)(unsafe.Add(a, uint32(w)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, C, c+8, int32(-2147483647), j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		f = 20
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto a
}
func Fn10600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn10599(m, r, l1, e, b+20)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 43707
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, w+125357, b)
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
func Fn10663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10664(m, g, l2, d, b+12, l6)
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
	F = Fn10665(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn10665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn10664(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn10688(m *base.Module) int32 {
	a := m.M
	var n, c, g, o, h, p, i, q, r, s, t, u, v, d, w, j int32
	var x, k, y, z, A, B, C, D, b, E, e, l, f int32
	_, _, _, _ = p, u, x, C
	n = m.G0
	c = n - 32
	m.G0 = c
	g = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	p = m.Env.PyObject_GetOptionalAttr(m, o, h, c+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = i
		w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
		x = m.Env.PyObject_GetOptionalAttr(m, w, j, c+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(c)+28))
		if k != 0 {
			b = m.G1
			E = m.G20
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = E
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = e
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
			l = b + 994616
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = b + 994692
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = l
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = b + 994592
			f = 0
		} else {
			y = m.Env.PyErr_Occurred(m)
			a = m.M
			if y != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
				z = m.G1
				A = m.G15
				B = *(*int32)(unsafe.Add(a, uint32(A)))
				C = m.Env.PyErr_Format(m, B, z+90162, c+16)
				a = m.M
			}
			D = m.G1
			*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65]))) = 0
			f = -1
		}
	} else {
		q = m.Env.PyErr_Occurred(m)
		a = m.M
		if q != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			r = m.G1
			s = m.G15
			t = *(*int32)(unsafe.Add(a, uint32(s)))
			u = m.Env.PyErr_Format(m, t, r+90162, c)
			a = m.M
		}
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59]))) = 0
		f = -1
	}
	m.G0 = c + 32
	return f
}
func Fn10756(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn10725(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn10724(m, d, D, b+12)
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
	G = Fn10726(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn10727(m, c, I, b+8, 0)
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
	Fn10730(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn10730(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn10815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10816(m, g, l2, d, b+12, l6)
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
	F = Fn10817(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn10817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn10816(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn10936(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn10905(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn10904(m, d, D, b+12)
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
	G = Fn10906(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn10907(m, c, I, b+8, 0)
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
	Fn10910(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn10910(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn10977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10978(m, g, l2, d, b+12, l6)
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
	F = Fn10979(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn10979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn10978(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn11099(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn11067(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn11066(m, d, D, b+12)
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
	G = Fn11068(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn11069(m, c, I, b+8, 0)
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
	Fn11073(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn11073(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn11201(m, g, l2, d, b+12, l6)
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
	F = Fn11202(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn11202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn11201(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn11429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn11431(m, g, l2, d, b+12, l6)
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
	F = Fn11432(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn11432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn11431(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn11634(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn11602(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn11601(m, d, D, b+12)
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
	G = Fn11603(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn11604(m, c, I, b+8, 0)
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
	Fn11608(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn11608(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn11829(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn11796(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn11795(m, d, D, b+12)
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
	G = Fn11797(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn11798(m, c, I, b+8, 0)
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
	Fn11801(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn11801(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn12033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn12068(m *base.Module, l0 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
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
func Fn12286(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn12254(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn12253(m, d, D, b+12)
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
	G = Fn12255(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn12256(m, c, I, b+8, 0)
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
	Fn12259(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn12259(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn12398(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn12368(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn12367(m, d, D, b+12)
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
	G = Fn12369(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn12370(m, c, I, b+8, 0)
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
	Fn12373(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn12373(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn12446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn12447(m, g, l2, d, b+12, l6)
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
	F = Fn12448(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn12448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn12447(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn12483(m *base.Module) int32 {
	a := m.M
	var p, b, e, q, r, f, c, s, t, u, v, w, x, g, h, y int32
	var i, z, A, j, k, l, d, B, C, D, E, n, o int32
	var F int64
	p = m.G0
	b = p - 32
	m.G0 = b
	e = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))) = f
	if f == 0 {
		goto a
	}
	c = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	g = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88]))) = i
	if i == 0 {
		goto a
	}
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = m.G1
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[89]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91]))) = l
	if l == 0 {
		goto a
	}
	d = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	n = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))) = n
	if n != 0 {
		o = 0
		goto b
	}
a:
	o = -1
b:
	m.G0 = b + 32
	return o
}
func Fn12534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn12535(m, g, l2, d, b+12, l6)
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
	F = Fn12536(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn12536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn12535(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn12751(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == v {
		goto e
	}
	j = 62585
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
	A = Fn12719(m, c, k, z, b+8)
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
	j = 62613
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto i
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	if l != C {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = m.G5
	o = Fn12718(m, d, D, b+12)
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
	G = Fn12720(m, c, b+8)
	a = m.M
	f = G
	goto b
i:
	I = m.G5
	J = Fn12721(m, c, I, b+8, 0)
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
	Fn12725(m, o, p, 0)
	a = m.M
	e = n
	goto c
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(H)
	g = e
	goto a
h:
	Fn12725(m, f, r, 1)
	a = m.M
	g = q
	goto a
}
func Fn13018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn13022(m, g, l2, d, b+12, l6)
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
	F = Fn13023(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn13023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn13022(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn13131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn13132(m, g, l2, d, b+12, l6)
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
	F = Fn13133(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn13133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn13132(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn13161(m *base.Module) int32 {
	a := m.M
	var r, b, f, s, g, d, t, h, i, u, j, v, w, k, c, x int32
	var y, z, l, n, A, o, e, B, C, p, q int32
	var D int64
	r = m.G0
	b = r - 16
	m.G0 = b
	f = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))) = g
	if g == 0 {
		goto a
	}
	d = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104]))) = j
	if j == 0 {
		goto a
	}
	v = m.G31
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[105]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	l = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111]))) = p
	if p != 0 {
		q = 0
		goto b
	}
a:
	q = -1
b:
	m.G0 = b + 16
	return q
}
func Fn13286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn13290(m, g, l2, d, b+12, l6)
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
	F = Fn13291(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn13291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn13290(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn13583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var u, b, v, w, l, d, e, f, g, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, t, A, B, C, D, E, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l4 << 2
	d = l2 + l
	e = 0
d:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto e
	}
	o = n
	h = d + 4
	i = l3 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == g {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn13584(m, g, l2, d, b+12, l6)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l7 == 0 {
		goto j
	}
b:
	t = e + 1
	if t != l5 {
		e = t
		goto d
	}
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	E = Fn13585(m, l0, l2, l3, l4, l5, l6, l7)
	a = m.M
	c = E
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+125357, b)
	a = m.M
	c = -1
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+z<<2))) = k
	goto b
h:
	c = -1
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto b
}
func Fn13864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn13865(m, g, l2, d, b+12, l6)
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
	F = Fn13866(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn13866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn13865(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn13962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn13963(m, g, l2, d, b+12, l6)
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
	F = Fn13964(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+125357, b)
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
func Fn13964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn13963(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
func Fn14024(m *base.Module) int32 {
	a := m.M
	var q, b, c, r, d, e, s, f, g, t, h, i, u, j, k, v int32
	var l, w, x, n, y, z, o, p int32
	var A int64
	q = m.G0
	b = q - 16
	m.G0 = b
	c = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	A = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	d = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	h = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119]))) = l
	if l == 0 {
		goto a
	}
	w = m.G31
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120]))) = n
	if n == 0 {
		goto a
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = m.G1
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121]))) = o
	if o != 0 {
		p = 0
		goto b
	}
a:
	p = -1
b:
	m.G0 = b + 16
	return p
}
func Fn14154(m *base.Module, l0 int32) {
	a := m.M
	var r, s, t, u, v, w, x, b, g, h, c, i, j, d, k, l int32
	var e, n, o, y, p, f, z, q, A int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+196))
	if s == 0 {
		goto a
	}
	t = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if t != 0 {
		goto a
	}
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if w != u+8547 {
		goto a
	}
	x = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if x != 0 {
		goto f
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
	if 7 < f {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z != 24 {
		goto g
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(q+1019348+f<<2+1960))) = l0
	return
f:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto f
}
func Fn14176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	b = 0
a:
	return b
}
func Fn14206(m *base.Module, l0 int32) {
	a := m.M
	var r, s, t, u, v, w, x, b, g, h, c, i, j, d, k, l int32
	var e, n, o, y, p, f, z, q, A int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+196))
	if s == 0 {
		goto a
	}
	t = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if t != 0 {
		goto a
	}
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if w != u+8567 {
		goto a
	}
	x = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if x != 0 {
		goto f
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[123])))
	if 7 < f {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z != 24 {
		goto g
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123]))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(q+1019348+f<<2+2320))) = l0
	return
f:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto f
}
func Fn14256(m *base.Module, l0 int32) {
	a := m.M
	var r, s, t, u, v, w, x, b, g, h, c, i, j, d, k, l int32
	var e, n, o, y, p, f, z, q, A int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+196))
	if s == 0 {
		goto a
	}
	t = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if t != 0 {
		goto a
	}
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if w != u+8585 {
		goto a
	}
	x = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if x != 0 {
		goto f
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	if 7 < f {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z != 24 {
		goto g
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124]))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(q+1019348+f<<2+2644))) = l0
	return
f:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto f
}
func Fn14612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn14611(m, r, l1, e, b+20, l5)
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+125357, b)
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
