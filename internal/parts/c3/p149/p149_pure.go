//go:build !arm64 && !amd64

package p149

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148"
	"unsafe"
)

func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&127, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, b, A, j, k, n, B, C, d, e, D, E, F, f, o int32
	var c, p, q, G, H, g, r, s, t, u, v, h, I, J, K, w int32
	var x, y, i int32
	var L int64
	_, _ = F, K
	l = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	A = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	y = m.G1
	Fn246(m, y+11118, 19, y+1928)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, H, b+56, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	t = m.G1
	Fn246(m, t+11118, 20, t+1928)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = g
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto c
d:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto b
e:
	B = m.G1
	C = Fn287(m, l3, l1+l2<<2, b+56, b+52, l2, j, B+11135)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C < 0 {
		goto i
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 11135
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, e+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, b, A, j, k, n, B, C, d, e, D, E, F, f, o int32
	var c, p, q, G, H, g, r, s, t, u, v, h, I, J, K, w int32
	var x, y, i int32
	var L int64
	_, _ = F, K
	l = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	A = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 71775
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	y = m.G1
	Fn246(m, y+71744, 45, y+1928)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, H, b+56, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	t = m.G1
	Fn246(m, t+71744, 45, t+1928)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = g
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto c
d:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto b
e:
	B = m.G1
	C = Fn287(m, l3, l1+l2<<2, b+56, b+52, l2, j, B+71775)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C < 0 {
		goto i
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 71775
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, e+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, b, A, j, k, n, B, C, d, e, D, E, F, f, o int32
	var c, p, q, G, H, g, r, s, t, u, v, h, I, J, K, w int32
	var x, y, i int32
	var L int64
	_, _ = F, K
	l = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	A = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 95666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	y = m.G1
	Fn246(m, y+95586, 50, y+1928)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, H, b+56, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	t = m.G1
	Fn246(m, t+95586, 50, t+1928)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = g
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto c
d:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto b
e:
	B = m.G1
	C = Fn287(m, l3, l1+l2<<2, b+56, b+52, l2, j, B+95666)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C < 0 {
		goto i
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 95666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, e+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, Y, b, u, Z, v, q, w, aa, x, y, r, z, A, B, g int32
	var C, D, o, ab, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, e, L, ac, N, O, P, Q, R, S, c, ad, k, T, U int32
	var f, V, W, l, n int32
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto c
	}
	n = 0
d:
	return n
a:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
		goto b
	}
	e = m.Env.PyList_New(m, l2)
	a = m.M
	if e == 0 {
		f = d
		goto e
	}
	if l2 == 0 {
		c = e
		goto b
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ac, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	c = e
b:
	if d != 0 {
		k = d
		goto o
	}
	ad = m.Env.PyImport_ImportModuleLevelObject(m, l0, Y, j, c, int32(0))
	a = m.M
	k = ad
o:
	if c == 0 {
		f = k
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		f = k
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		l = f
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto a
p:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto q
	}
	return 0
i:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
s:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, aa)
	a = m.M
	if x != 0 {
		goto t
	}
	y = 6
u:
	if x == -1 {
		goto v
	}
	r = y
w:
	if r == 0 {
		goto x
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto p
	}
j:
	v = -1
	goto k
r:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto y
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto z
	}
	E = 0
A:
	p = E
y:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
x:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto s
	}
	n = b
	goto d
t:
	y = 0
	goto u
v:
	r = 5
	goto w
z:
	E = -1
	goto A
q:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, x, W, y, n, z, X, A, o, B, Y, C, p int32
	var D, Z, E, q, F, aa, G, r, H, ab, I, s, J, ac, K, L int32
	var N, t, ad, u, g, O, e, v, P, w, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		y = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		A = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		C = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		E = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		G = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	I = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		K = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
a:
	L = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if L != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	N = 0
	if l4 == N {
		e = N
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	O = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if O != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	v = 1
	P = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	if e != 0 {
		goto o
	}
	Q = w
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	if l4 != 0 {
		goto q
	}
	R = w
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&v, int32(uint32(d)>>(uint(v)%32))&v, int32(uint32(d)>>2)&7, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, L, h, h, l2, l3, l3, int32(uint32(d)>>18)&63, R, w)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, O, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, e, W, X, c, Y, n, x, Z, d, y, z, A, i, j int32
	var k, B, aa, C, ab, ac, ad, o, D, E, F, p, q, ae, G, H int32
	var f, I, af, r, s, t, J, ag, K, u, L, ah, N, O, ai, aj int32
	var v, P, Q, g, R, w, l, S, T, U, h int32
	_, _ = Y, Z
	V = m.G0
	b = V - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto g
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	h = X
a:
	m.G0 = b + 32
	return h
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(c <= 536870910-e) {
		Y = m.Env.PyErr_NoMemory(m)
		a = m.M
		h = 0
		goto a
	}
	n = c + e
	if n < 6 {
		d = b
		goto d
	}
	x = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if x != 0 {
		d = x
		goto d
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	y = c & 3
	if uint32(c) < 4 {
		D = 0
		goto h
	}
	z = 0
	A = z
	i = z
i:
	j = d + i
	k = l1 + i
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ad
	o = A + C
	if c&2147483644 != o {
		A = o
		i = i + B
		goto i
	}
	if y == 0 {
		goto e
	}
	D = o
h:
	E = D << 2
	F = y
	p = d + E
	q = E + l1 + 16
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		p = p + G
		q = q + G
		goto j
	}
e:
	f = m.Env.PyTuple_New(m, e)
	a = m.M
	if f != 0 {
		goto k
	}
	g = 0
b:
	if e < 1 {
		goto l
	}
	R = c
	w = d + c<<2
m:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	U = R + 1
	if U < n {
		R = U
		w = w + 4
		goto m
	}
l:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
k:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	af = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if af == I {
		goto n
	}
	r = f + 16
	s = d + c<<2
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ag
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		N = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = ah
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	ai = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ai != 0 {
		r = r + O
		s = s + O
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = v
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = v
	goto b
}
func Fn1210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, e, W, X, c, Y, n, x, Z, d, y, z, A, i, j int32
	var k, B, aa, C, ab, ac, ad, o, D, E, F, p, q, ae, G, H int32
	var f, I, af, r, s, t, J, ag, K, u, L, ah, N, O, ai, aj int32
	var v, P, Q, g, R, w, l, S, T, U, h int32
	_, _ = Y, Z
	V = m.G0
	b = V - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto g
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	h = X
a:
	m.G0 = b + 32
	return h
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(c <= 536870910-e) {
		Y = m.Env.PyErr_NoMemory(m)
		a = m.M
		h = 0
		goto a
	}
	n = c + e
	if n < 6 {
		d = b
		goto d
	}
	x = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if x != 0 {
		d = x
		goto d
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	y = c & 3
	if uint32(c) < 4 {
		D = 0
		goto h
	}
	z = 0
	A = z
	i = z
i:
	j = d + i
	k = l1 + i
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ad
	o = A + C
	if c&2147483644 != o {
		A = o
		i = i + B
		goto i
	}
	if y == 0 {
		goto e
	}
	D = o
h:
	E = D << 2
	F = y
	p = d + E
	q = E + l1 + 16
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		p = p + G
		q = q + G
		goto j
	}
e:
	f = m.Env.PyTuple_New(m, e)
	a = m.M
	if f != 0 {
		goto k
	}
	g = 0
b:
	if e < 1 {
		goto l
	}
	R = c
	w = d + c<<2
m:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	U = R + 1
	if U < n {
		R = U
		w = w + 4
		goto m
	}
l:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
k:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	af = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if af == I {
		goto n
	}
	r = f + 16
	s = d + c<<2
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ag
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		N = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = ah
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	ai = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ai != 0 {
		r = r + O
		s = s + O
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = v
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = v
	goto b
}
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, B, b, C, j, k, p, D, E, d, f, F, G, H, g, q int32
	var c, r, I, s, h, J, K, L, t, u, v, N, w, x, O, P int32
	var l, y, Q, n, i, z, A, e int32
	var R int64
	_, _ = H, L
	o = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	C = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == o {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+102398, b)
	a = m.M
a:
	A = m.G1
	Fn1309(m, A+36195, 444, A+1774)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	if 1073741823 < n {
		e = i
		goto b
	}
	z = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		e = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	goto b
i:
	N = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if x == 0 {
		goto j
	}
	O = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	l = O
k:
	if l != 0 {
		goto l
	}
	y = m.G1
	Fn1309(m, y+36195, 446, y+1774)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	n = Q
	i = l
	goto f
m:
	v = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	n = v
	i = c
	goto f
n:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if I&16 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s <= 1073741823 {
		goto m
	}
	e = c
	goto b
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
	goto c
e:
	D = m.G1
	E = Fn1520(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+36228)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto n
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 36228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
j:
	P = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	l = P
	goto k
}
func Fn1600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return base.B2i32(0 < i)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G25
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G25
	if r != J {
		goto b
	}
	K = Fn1601(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G11
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return base.B2i32(0 < B)
n:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn1558(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G10
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C != X {
		goto u
	}
	Y = Fn1602(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D != ac {
		goto v
	}
	ad = Fn1604(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn1603(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn1605(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G23
	if b == ag {
		goto f
	}
	ah = m.G24
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, B, j, k, o, l, C, D, d, e, E, F, G, f int32
	var p, c, q, r, H, I, g, s, t, u, v, w, h, J, K, L int32
	var x, y, z, i int32
	var N int64
	_, _ = G, L
	n = 0
	A = m.G0
	b = A - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	B = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+102398, b)
	a = m.M
a:
	z = m.G1
	Fn1902(m, z+83809, 406, z+1577)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
j:
	r = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, I, b+56, int32(-2147483646), int32(0))
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	u = m.G1
	Fn1902(m, u+83809, 407, u+1577)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto c
d:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
	goto b
e:
	l = 0
	C = m.G1
	D = Fn2040(m, l3, l1+l2<<2, b+56, l, b+52, l2, j, C+84154, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D < l {
		goto i
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn2153(m *base.Module) int32 {
	a := m.M
	var G, b, e, H, f, g, I, h, c, J, K, i, j, L, k, l int32
	var N, n, o, O, p, q, P, r, s, Q, t, u, R, v, w, S int32
	var x, d, T, U, y, z, V, A, B, W, C, D, X, E, F int32
	G = m.G0
	b = G - 16
	m.G0 = b
	e = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	f = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	h = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	i = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	k = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	n = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	p = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	r = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	t = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	v = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	x = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[35]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	y = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	A = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	C = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	E = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44]))) = E
	if E != 0 {
		F = 0
		goto b
	}
a:
	F = -1
b:
	m.G0 = b + 16
	return F
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, b, A, j, k, n, B, C, d, e, D, E, F, f, o int32
	var c, p, q, G, H, g, r, s, t, u, v, h, I, J, K, w int32
	var x, y, i int32
	var L int64
	_, _ = F, K
	l = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	A = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 62040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	y = m.G1
	Fn2173(m, y+62017, 230, y+1168)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, H, b+56, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	t = m.G1
	Fn2173(m, t+62017, 231, t+1168)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = g
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto c
d:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto b
e:
	B = m.G1
	C = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, j, B+62040)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C < 0 {
		goto i
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 62040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, e+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, b, A, j, k, n, B, C, d, e, D, E, F, f, o int32
	var c, p, q, G, H, g, r, s, t, u, v, h, I, J, K, w int32
	var x, y, i int32
	var L int64
	_, _ = F, K
	l = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	A = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 31766
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	y = m.G1
	Fn2173(m, y+31743, 234, y+1168)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, H, b+56, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	t = m.G1
	Fn2173(m, t+31743, 235, t+1168)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = g
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto c
d:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto b
e:
	B = m.G1
	C = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, j, B+31766)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C < 0 {
		goto i
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 31766
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, e+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn2357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, b, A, j, k, n, B, C, d, e, D, E, F, f, o int32
	var c, p, q, G, H, g, r, s, t, u, v, h, I, J, K, w int32
	var x, y, i int32
	var L int64
	_, _ = F, K
	l = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	A = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 30626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	y = m.G1
	Fn2173(m, y+30603, 238, y+1168)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, H, b+56, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	t = m.G1
	Fn2173(m, t+30603, 239, t+1168)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = g
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto c
d:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto b
e:
	B = m.G1
	C = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, j, B+30626)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C < 0 {
		goto i
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 30626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, e+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn2640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, x, W, y, n, z, X, A, o, B, Y, C, p int32
	var D, Z, E, q, F, aa, G, r, H, ab, I, s, J, ac, K, L int32
	var N, t, ad, u, g, O, e, v, P, w, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		y = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		A = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		C = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		E = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		G = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	I = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		K = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
a:
	L = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if L != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	N = 0
	if l4 == N {
		e = N
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	O = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if O != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	v = 3
	P = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	if e != 0 {
		goto o
	}
	Q = w
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	if l4 != 0 {
		goto q
	}
	R = w
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&v, int32(uint32(d)>>2)&1, int32(uint32(d)>>(uint(v)%32))&v, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, L, h, h, l2, l3, l3, int32(uint32(d)>>18)&127, R, w)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, O, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn3001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[52])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&255, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn3297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, B, b, C, j, k, n, D, E, d, f, F, G, H, g, o int32
	var c, I, p, J, q, K, L, h, N, O, P, r, s, Q, R, t int32
	var u, v, w, x, e, y, z, A, i int32
	var S int64
	_, _ = H, P
	l = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	C = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 55819
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+102398, b)
	a = m.M
a:
	A = m.G1
	Fn3161(m, A+55786, 350, A+811)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if -1 < t {
		goto j
	}
	u = m.G1
	Fn3161(m, u+55786, 357, u+811)
	a = m.M
	e = 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		i = e
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
k:
	Q = m.G5
	R = m.Env.PyObject_SetAttr(m, c, p, Q)
	a = m.M
	t = R
	goto f
l:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+76))
	if q == 0 {
		goto k
	}
	K = m.G5
	L = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, p, K)
	a = m.M
	t = L
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	D = m.G1
	E = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+55819)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 55819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+102398, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
j:
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		e = v
		goto g
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	e = x
	goto g
}
func Fn3330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return base.B2i32(0 < i)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G25
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G25
	if r != J {
		goto b
	}
	K = Fn3331(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G11
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return base.B2i32(0 < B)
n:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn3332(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G10
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C != X {
		goto u
	}
	Y = Fn3333(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D != ac {
		goto v
	}
	ad = Fn3335(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn3334(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn3336(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G23
	if b == ag {
		goto f
	}
	ah = m.G24
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn3460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&511, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn3595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, e, W, X, c, Y, n, x, Z, d, y, z, A, i, j int32
	var k, B, aa, C, ab, ac, ad, o, D, E, F, p, q, ae, G, H int32
	var f, I, af, r, s, t, J, ag, K, u, L, ah, N, O, ai, aj int32
	var v, P, Q, g, R, w, l, S, T, U, h int32
	_, _ = Y, Z
	V = m.G0
	b = V - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto g
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	h = X
a:
	m.G0 = b + 32
	return h
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(c <= 536870910-e) {
		Y = m.Env.PyErr_NoMemory(m)
		a = m.M
		h = 0
		goto a
	}
	n = c + e
	if n < 6 {
		d = b
		goto d
	}
	x = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if x != 0 {
		d = x
		goto d
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	y = c & 3
	if uint32(c) < 4 {
		D = 0
		goto h
	}
	z = 0
	A = z
	i = z
i:
	j = d + i
	k = l1 + i
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ad
	o = A + C
	if c&2147483644 != o {
		A = o
		i = i + B
		goto i
	}
	if y == 0 {
		goto e
	}
	D = o
h:
	E = D << 2
	F = y
	p = d + E
	q = E + l1 + 16
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		p = p + G
		q = q + G
		goto j
	}
e:
	f = m.Env.PyTuple_New(m, e)
	a = m.M
	if f != 0 {
		goto k
	}
	g = 0
b:
	if e < 1 {
		goto l
	}
	R = c
	w = d + c<<2
m:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	U = R + 1
	if U < n {
		R = U
		w = w + 4
		goto m
	}
l:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
k:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	af = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if af == I {
		goto n
	}
	r = f + 16
	s = d + c<<2
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ag
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		N = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = ah
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	ai = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ai != 0 {
		r = r + O
		s = s + O
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = v
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = v
	goto b
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, A, b, B, j, k, n, C, o, D, d, e, E, F, G, f int32
	var p, c, q, r, H, I, g, s, t, u, v, w, h, J, K, L int32
	var x, y, z, i int32
	var N int64
	_, _ = G, L
	l = 0
	A = m.G0
	b = A - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	B = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 92834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+102398, b)
	a = m.M
a:
	z = m.G1
	Fn3701(m, z+92675, 213, z+2189)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, I, b+56, int32(-2147483647), r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	u = m.G1
	Fn3701(m, u+92675, 214, u+2189)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto c
d:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
	goto b
e:
	C = m.G1
	o = 0
	D = Fn3786(m, l3, l1+l2<<2, b+56, b+52, l2, j, C+92834, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D < o {
		goto i
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 92834
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, B, C, D, E, F, G, b, H, f, I, g, h, i, J, j int32
	var k, K, L, l, N, n, o, O, P, p, Q, R, q, r, S, s int32
	var T, t, U, u, V, v, w, x, W, y, X, Y, Z, aa, z, c int32
	var ab, ac int32
	var ad, ae, A, d, af float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = m.G22
	if e != B {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G22
	if C != D {
		goto i
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	E = m.Env.PyFloat_FromDouble(m, base.F64_mul(ad, ae))
	a = m.M
	return E
h:
	G = m.G25
	if e != G {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = m.G25
	if b != H {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(f) {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = I * (1 - f&3)
	if g != 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto n
	}
	return l0
i:
	F = Fn3829(m, l0, l1, l2)
	a = m.M
	return F
b:
	af = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ac = m.Env.PyFloat_FromDouble(m, base.F64_mul(d, af))
	a = m.M
	return ac
c:
	ab = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	return ab
e:
	return z
j:
	if l2 == 0 {
		goto o
	}
	Z = m.Env.PyNumber_InPlaceMultiply(m, l0, l1)
	a = m.M
	return Z
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		goto a
	}
	S = m.G42
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if S != s {
		z = s
		goto e
	}
	T = m.G42
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < t {
		goto a
	}
	U = m.G42
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	if u != 0 {
		goto a
	}
	V = m.G42
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(x) {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = W * (1 - x&3)
	goto c
k:
	P = m.G22
	if b != P {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = base.F64_convert_i32_s(Q * (1 - p&3))
	goto b
g:
	N = m.G25
	n = *(*int32)(unsafe.Add(a, uint32(N)+48))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto d
	}
	O = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return O
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L&1 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l <= 1073741823 {
		goto r
	}
	return l1
m:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = J * (1 - i&3)
	if j != 0 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k <= 1073741823 {
		goto t
	}
	return l1
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	return l0
s:
	K = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(j)*base.I64_extend_i32_s(g))
	a = m.M
	return K
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	return l1
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	return l1
q:
	A = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		d = A
		goto b
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		d = float64(-1)
		goto b
	}
	return 0
f:
	Y = m.G1
	Fn3805(m, l0, l1, Y+102314, l2)
	a = m.M
	return 0
p:
	y = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if y != -1 {
		c = y
		goto c
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		c = -1
		goto c
	}
	return 0
o:
	aa = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	z = aa
	goto e
}
func Fn3841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return int32(uint32(i) >> 31)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G25
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G25
	if r != J {
		goto b
	}
	K = Fn3837(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G11
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return int32(uint32(B) >> 31)
n:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn3842(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G10
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C != X {
		goto u
	}
	Y = Fn3843(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D != ac {
		goto v
	}
	ad = Fn3845(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn3844(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn3846(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G23
	if b == ag {
		goto f
	}
	ah = m.G24
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn3869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return base.B2i32(0 < i)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G25
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G25
	if r != J {
		goto b
	}
	K = Fn3836(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G11
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return base.B2i32(0 < B)
n:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn3870(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G10
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C != X {
		goto u
	}
	Y = Fn3871(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D != ac {
		goto v
	}
	ad = Fn3873(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn3872(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn3874(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G23
	if b == ag {
		goto f
	}
	ah = m.G24
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn3877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, q, I, J, K, L, r, s, N, e, j, t, k, u, v int32
	var w, x, f, y, l, n, o, O, P, p, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, c, al, am, g, G, i int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if q != I {
		goto g
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(an, ao) == 0 {
		goto h
	}
	return 1
c:
	return base.B2i32(i < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto d
a:
	return c
h:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto k
	}
	return -1
f:
	L = m.G25
	if d != L {
		goto l
	}
	r = 1
	if l0 == l1 {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = r
		goto a
	}
	if f == 1 {
		goto j
	}
	y = f<<2 + 8
	l = l0 + y
	n = l1 + y
	o = f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	p = O - P
	if uint32(o) < 2 {
		g = p
		goto d
	}
	z = -4
	if p == 0 {
		l = l + z
		n = n + z
		o = o + -1
		goto p
	}
	g = p
	goto d
g:
	J = m.G25
	if q != J {
		goto b
	}
	K = Fn3839(m, l0, l1)
	a = m.M
	return K
l:
	S = m.G11
	if d != S {
		goto q
	}
	if l0 != l1 {
		goto r
	}
	return 1
m:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn3858(m, l0, l1)
	a = m.M
	return R
n:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto c
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto c
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto c
	}
	f = w
	goto o
q:
	W = m.G10
	if d != W {
		goto s
	}
	if l0 != l1 {
		goto t
	}
	return 1
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto u
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
u:
	return base.B2i32(B < 1)
s:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 != l1 {
		goto v
	}
	return 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C == X {
		Y = Fn3878(m, l0, l1)
		a = m.M
		return Y
	}
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn3879(m, l0, l1)
	a = m.M
	return aa
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D == ac {
		ad = Fn3880(m, l0, l1)
		a = m.M
		return ad
	}
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn3881(m, l0, l1)
	a = m.M
	return af
k:
	ag = m.G23
	if b == ag {
		goto e
	}
	ah = m.G24
	if b == ah {
		goto e
	}
	ai = m.G5
	if b != ai {
		goto w
	}
e:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	if e&2 != 0 {
		goto y
	}
	G = g
z:
	i = G
	goto c
y:
	G = 0 - g
	goto z
}
func Fn3951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[59])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[60])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&511, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn4490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[61])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[62])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&127, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn4766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return int32(uint32(i) >> 31)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G25
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G25
	if r != J {
		goto b
	}
	K = Fn4947(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G11
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return int32(uint32(B) >> 31)
n:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn4957(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G10
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C != X {
		goto u
	}
	Y = Fn4959(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D != ac {
		goto v
	}
	ad = Fn4961(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn4960(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn4962(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G23
	if b == ag {
		goto f
	}
	ah = m.G24
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[63])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[64])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&255, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn5333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[65])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&63, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, C, b, D, l, n, q, o, E, F, d, g, G, H, I, h int32
	var r, c, J, s, K, t, L, i, N, O, P, u, v, Q, e, j int32
	var w, x, y, f, z, A, B, k int32
	var R int64
	_, _ = I, P
	p = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	D = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == p {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, i+102398, b)
	a = m.M
a:
	B = m.G1
	Fn5790(m, B+87420, 265, B+1713)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		f = j
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = f
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	Q = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = Q
	goto g
l:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	J = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[68])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(K)+72))
	if t == 0 {
		goto k
	}
	L = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = L
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	E = m.G1
	F = Fn5908(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, E+87853, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F < o {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	G = m.G15
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, g+102398, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn5765(m, e)
	a = m.M
	y = m.G1
	Fn5790(m, y+87420, 266, y+1713)
	a = m.M
	f = 0
	goto d
}
func Fn6065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, C, b, D, l, n, q, o, E, F, d, g, G, H, I, h int32
	var r, c, J, s, K, t, L, i, N, O, P, u, v, Q, e, j int32
	var w, x, y, f, z, A, B, k int32
	var R int64
	_, _ = I, P
	p = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	D = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == p {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, i+102398, b)
	a = m.M
a:
	B = m.G1
	Fn5790(m, B+87669, 721, B+1713)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		f = j
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = f
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	Q = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = Q
	goto g
l:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	J = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[69])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(K)+72))
	if t == 0 {
		goto k
	}
	L = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = L
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	E = m.G1
	F = Fn5908(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, E+87853, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F < o {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	G = m.G15
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, g+102398, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn5765(m, e)
	a = m.M
	y = m.G1
	Fn5790(m, y+87669, 722, y+1713)
	a = m.M
	f = 0
	goto d
}
func Fn6073(m *base.Module) int32 {
	a := m.M
	var z, b, n, c, d, A, B, C, D, E, F, G, H, o, h, I int32
	var J, K, L, N, p, f, O, P, Q, R, S, T, q, e, U, V int32
	var W, X, Y, Z, aa, r, i, ab, ac, ad, ae, af, s, g, ag, ah int32
	var ai, aj, ak, al, t, u, v, k, w, l, x, y, j int32
	z = m.G0
	b = z - 48
	m.G0 = b
	n = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		j = n
		goto b
	}
	d = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	o = Fn6083(m, b+28, b+32, F, G, H, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = o
	if o == 0 {
		goto a
	}
	h = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	p = Fn6083(m, b+24, b+32, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	q = Fn6083(m, b+20, b+32, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))) = q
	if q == 0 {
		goto a
	}
	e = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	r = Fn6083(m, b+16, b+32, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	s = Fn6083(m, b+12, b+32, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	t = Fn6083(m, b+8, b+32, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98]))) = t
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		j = 0
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	k = 0
	if v == k {
		y = k
		goto c
	}
	j = k
b:
	m.G0 = b + 48
	return j
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = y
	goto b
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		j = n
		goto b
	}
	l = -1
	x = w + l
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		j = l
		goto b
	}
	y = l
	goto c
}
func Fn6083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&31, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, Y, b, u, Z, v, q, w, aa, x, y, r, z, A, B, g int32
	var C, D, o, ab, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, e, L, ac, N, O, P, Q, R, S, c, ad, k, T, U int32
	var f, V, W, l, n int32
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[101])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto c
	}
	n = 0
d:
	return n
a:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
		goto b
	}
	e = m.Env.PyList_New(m, l2)
	a = m.M
	if e == 0 {
		f = d
		goto e
	}
	if l2 == 0 {
		c = e
		goto b
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ac, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	c = e
b:
	if d != 0 {
		k = d
		goto o
	}
	ad = m.Env.PyImport_ImportModuleLevelObject(m, l0, Y, j, c, int32(0))
	a = m.M
	k = ad
o:
	if c == 0 {
		f = k
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		f = k
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		l = f
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto a
p:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto q
	}
	return 0
i:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
s:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, aa)
	a = m.M
	if x != 0 {
		goto t
	}
	y = 6
u:
	if x == -1 {
		goto v
	}
	r = y
w:
	if r == 0 {
		goto x
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto p
	}
j:
	v = -1
	goto k
r:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto y
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto z
	}
	E = 0
A:
	p = E
y:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
x:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto s
	}
	n = b
	goto d
t:
	y = 0
	goto u
v:
	r = 5
	goto w
z:
	E = -1
	goto A
q:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&127, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn6460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6852(m *base.Module) int32 {
	a := m.M
	var x, b, l, c, e, y, z, A, B, C, D, E, F, G, n, f int32
	var H, I, J, K, L, N, O, o, g, P, Q, R, S, T, U, V int32
	var p, d, W, X, Y, Z, aa, ab, ac, ad, ae, af, q, h, ag, ah int32
	var ai, aj, ak, r, s, t, j, u, k, v, w, i int32
	var al int64
	x = m.G0
	b = x - 64
	m.G0 = b
	l = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = l
		goto a
	}
	e = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	n = Fn6863(m, b+28, b+32, E, F, G, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = n
	if n == 0 {
		goto b
	}
	f = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	o = Fn6863(m, b+24, b+32, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))) = o
	if o == 0 {
		goto b
	}
	g = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	p = Fn6863(m, b+20, b+32, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124]))) = p
	if p == 0 {
		goto b
	}
	d = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	q = Fn6863(m, b+16, b+32, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))) = q
	if q == 0 {
		goto b
	}
	h = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	al = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = al
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	r = Fn6863(m, b+12, b+32, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138]))) = r
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		i = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	j = 0
	if t == j {
		w = j
		goto c
	}
	i = j
a:
	m.G0 = b + 64
	return i
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = w
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = l
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = k
		goto a
	}
	w = k
	goto c
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&127, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn6919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn7076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn7555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn7583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, b int32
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	b = 0
a:
	return b
}
func Fn7653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, C, b, D, l, n, q, o, E, F, d, g, G, H, I, h int32
	var r, c, J, s, K, t, L, i, N, O, P, u, v, Q, e, j int32
	var w, x, y, f, z, A, B, k int32
	var R int64
	_, _ = I, P
	p = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	D = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == p {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, i+102398, b)
	a = m.M
a:
	B = m.G1
	Fn7453(m, B+87554, 94, B+996)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		f = j
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = f
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	Q = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = Q
	goto g
l:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	J = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[142])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(K)+72))
	if t == 0 {
		goto k
	}
	L = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = L
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	E = m.G1
	F = Fn7638(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, E+87853, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F < o {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	G = m.G15
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, g+102398, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn7430(m, e)
	a = m.M
	y = m.G1
	Fn7453(m, y+87554, 95, y+996)
	a = m.M
	f = 0
	goto d
}
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn8031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return int32(uint32(i) >> 31)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G25
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G25
	if r != J {
		goto b
	}
	K = Fn7962(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G11
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return int32(uint32(B) >> 31)
n:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn8037(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G10
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C != X {
		goto u
	}
	Y = Fn8038(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D != ac {
		goto v
	}
	ad = Fn8040(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn8039(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn8041(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G23
	if b == ag {
		goto f
	}
	ah = m.G24
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn8452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, Y, b, u, Z, v, q, w, aa, x, y, r, z, A, B, g int32
	var C, D, o, ab, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, e, L, ac, N, O, P, Q, R, S, c, ad, k, T, U int32
	var f, V, W, l, n int32
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[143])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto c
	}
	n = 0
d:
	return n
a:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
		goto b
	}
	e = m.Env.PyList_New(m, l2)
	a = m.M
	if e == 0 {
		f = d
		goto e
	}
	if l2 == 0 {
		c = e
		goto b
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ac, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	c = e
b:
	if d != 0 {
		k = d
		goto o
	}
	ad = m.Env.PyImport_ImportModuleLevelObject(m, l0, Y, j, c, int32(0))
	a = m.M
	k = ad
o:
	if c == 0 {
		f = k
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		f = k
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		l = f
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto a
p:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto q
	}
	return 0
i:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
s:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, aa)
	a = m.M
	if x != 0 {
		goto t
	}
	y = 6
u:
	if x == -1 {
		goto v
	}
	r = y
w:
	if r == 0 {
		goto x
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto p
	}
j:
	v = -1
	goto k
r:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto y
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto z
	}
	E = 0
A:
	p = E
y:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
x:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto s
	}
	n = b
	goto d
t:
	y = 0
	goto u
v:
	r = 5
	goto w
z:
	E = -1
	goto A
q:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn8719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&255, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn8805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn9133(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, d, e, n, o, f, p, g, q, r, s, h, t, u, c int32
	var v, i, w, x, j, k int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = o
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	p = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g {
		goto c
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = g + 1
c:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = m.G23
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < h {
		goto d
	}
	t = m.G23
	*(*int32)(unsafe.Add(a, uint32(t))) = h + 1
d:
	u = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	v = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i {
		goto e
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = i + 1
e:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	return c
a:
	Fn9112(m, b)
	a = m.M
	j = 0
	Fn9112(m, j)
	a = m.M
	k = m.G1
	Fn9135(m, k+79349, 488, k+2760)
	a = m.M
	return j
}
func Fn9152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, e, W, X, c, Y, n, x, Z, d, y, z, A, i, j int32
	var k, B, aa, C, ab, ac, ad, o, D, E, F, p, q, ae, G, H int32
	var f, I, af, r, s, t, J, ag, K, u, L, ah, N, O, ai, aj int32
	var v, P, Q, g, R, w, l, S, T, U, h int32
	_, _ = Y, Z
	V = m.G0
	b = V - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto g
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	h = X
a:
	m.G0 = b + 32
	return h
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(c <= 536870910-e) {
		Y = m.Env.PyErr_NoMemory(m)
		a = m.M
		h = 0
		goto a
	}
	n = c + e
	if n < 6 {
		d = b
		goto d
	}
	x = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if x != 0 {
		d = x
		goto d
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	y = c & 3
	if uint32(c) < 4 {
		D = 0
		goto h
	}
	z = 0
	A = z
	i = z
i:
	j = d + i
	k = l1 + i
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ad
	o = A + C
	if c&2147483644 != o {
		A = o
		i = i + B
		goto i
	}
	if y == 0 {
		goto e
	}
	D = o
h:
	E = D << 2
	F = y
	p = d + E
	q = E + l1 + 16
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		p = p + G
		q = q + G
		goto j
	}
e:
	f = m.Env.PyTuple_New(m, e)
	a = m.M
	if f != 0 {
		goto k
	}
	g = 0
b:
	if e < 1 {
		goto l
	}
	R = c
	w = d + c<<2
m:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	U = R + 1
	if U < n {
		R = U
		w = w + 4
		goto m
	}
l:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
k:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	af = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if af == I {
		goto n
	}
	r = f + 16
	s = d + c<<2
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ag
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		N = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = ah
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	ai = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ai != 0 {
		r = r + O
		s = s + O
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = v
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = v
	goto b
}
func Fn9340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn9666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, q, I, J, K, L, r, s, N, e, j, t, k, u, v int32
	var w, x, f, y, l, n, o, O, P, p, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, c, al, am, g, G, i int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if q != I {
		goto g
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(an, ao) == 0 {
		goto h
	}
	return 1
c:
	return base.B2i32(i < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto d
a:
	return c
h:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto k
	}
	return -1
f:
	L = m.G25
	if d != L {
		goto l
	}
	r = 1
	if l0 == l1 {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = r
		goto a
	}
	if f == 1 {
		goto j
	}
	y = f<<2 + 8
	l = l0 + y
	n = l1 + y
	o = f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	p = O - P
	if uint32(o) < 2 {
		g = p
		goto d
	}
	z = -4
	if p == 0 {
		l = l + z
		n = n + z
		o = o + -1
		goto p
	}
	g = p
	goto d
g:
	J = m.G25
	if q != J {
		goto b
	}
	K = Fn9661(m, l0, l1)
	a = m.M
	return K
l:
	S = m.G11
	if d != S {
		goto q
	}
	if l0 != l1 {
		goto r
	}
	return 1
m:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn9672(m, l0, l1)
	a = m.M
	return R
n:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto c
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto c
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto c
	}
	f = w
	goto o
q:
	W = m.G10
	if d != W {
		goto s
	}
	if l0 != l1 {
		goto t
	}
	return 1
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto u
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
u:
	return base.B2i32(B < 1)
s:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 != l1 {
		goto v
	}
	return 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C == X {
		Y = Fn9673(m, l0, l1)
		a = m.M
		return Y
	}
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn9674(m, l0, l1)
	a = m.M
	return aa
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D == ac {
		ad = Fn9675(m, l0, l1)
		a = m.M
		return ad
	}
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn9676(m, l0, l1)
	a = m.M
	return af
k:
	ag = m.G23
	if b == ag {
		goto e
	}
	ah = m.G24
	if b == ah {
		goto e
	}
	ai = m.G5
	if b != ai {
		goto w
	}
e:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	if e&2 != 0 {
		goto y
	}
	G = g
z:
	i = G
	goto c
y:
	G = 0 - g
	goto z
}
func Fn9741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn10126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn10385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn10493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, D, b, E, l, n, r, o, F, G, d, g, H, I, J, h int32
	var s, c, K, t, L, u, N, i, O, P, Q, v, w, R, e, p int32
	var j, x, y, z, f, A, B, C, k int32
	var S int64
	_, _ = J, Q
	q = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == q {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, i+102398, b)
	a = m.M
a:
	C = m.G1
	Fn10340(m, C+56734, 178, C+2409)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	p = 0
	j = Fn10494(m, e, p, p)
	a = m.M
	if j == p {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = j
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	R = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	e = R
	goto g
l:
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	K = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[147])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if u == 0 {
		goto k
	}
	N = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	e = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	c = h
	goto b
f:
	o = 0
	F = m.G1
	G = Fn10470(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, F+56808, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < o {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 56808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, g+102398, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10302(m, e)
	a = m.M
	z = m.G1
	Fn10340(m, z+56734, 180, z+2409)
	a = m.M
	f = 0
	goto d
}
func Fn10498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, l, n, q, o, F, G, d, g, H, I, J, h int32
	var r, c, K, s, L, t, N, i, O, P, Q, u, v, R, e, w int32
	var j, x, y, z, f, A, B, C, k int32
	var S int64
	_, _ = J, Q
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == p {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 62532
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, i+102398, b)
	a = m.M
a:
	C = m.G1
	Fn10340(m, C+62458, 182, C+2409)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	w = 0
	j = Fn10494(m, e, 1, w)
	a = m.M
	if j == w {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = j
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	R = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = R
	goto g
l:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[147])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if t == 0 {
		goto k
	}
	N = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	F = m.G1
	G = Fn10470(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, F+62532, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < o {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 62532
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, g+102398, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10302(m, e)
	a = m.M
	z = m.G1
	Fn10340(m, z+62458, 184, z+2409)
	a = m.M
	f = 0
	goto d
}
func Fn10695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn10760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, q, I, J, K, L, r, s, N, e, j, t, k, u, v int32
	var w, x, f, y, l, n, o, O, P, p, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, c, al, am, g, G, i int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if q != I {
		goto g
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(an, ao) == 0 {
		goto h
	}
	return 1
c:
	return base.B2i32(i < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto d
a:
	return c
h:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto k
	}
	return -1
f:
	L = m.G25
	if d != L {
		goto l
	}
	r = 1
	if l0 == l1 {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = r
		goto a
	}
	if f == 1 {
		goto j
	}
	y = f<<2 + 8
	l = l0 + y
	n = l1 + y
	o = f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	p = O - P
	if uint32(o) < 2 {
		g = p
		goto d
	}
	z = -4
	if p == 0 {
		l = l + z
		n = n + z
		o = o + -1
		goto p
	}
	g = p
	goto d
g:
	J = m.G25
	if q != J {
		goto b
	}
	K = Fn10761(m, l0, l1)
	a = m.M
	return K
l:
	S = m.G11
	if d != S {
		goto q
	}
	if l0 != l1 {
		goto r
	}
	return 1
m:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn10765(m, l0, l1)
	a = m.M
	return R
n:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto c
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto c
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto c
	}
	f = w
	goto o
q:
	W = m.G10
	if d != W {
		goto s
	}
	if l0 != l1 {
		goto t
	}
	return 1
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto u
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
u:
	return base.B2i32(B < 1)
s:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 != l1 {
		goto v
	}
	return 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C == X {
		Y = Fn10771(m, l0, l1)
		a = m.M
		return Y
	}
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn10772(m, l0, l1)
	a = m.M
	return aa
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D == ac {
		ad = Fn10773(m, l0, l1)
		a = m.M
		return ad
	}
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn10774(m, l0, l1)
	a = m.M
	return af
k:
	ag = m.G23
	if b == ag {
		goto e
	}
	ah = m.G24
	if b == ah {
		goto e
	}
	ai = m.G5
	if b != ai {
		goto w
	}
e:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	if e&2 != 0 {
		goto y
	}
	G = g
z:
	i = G
	goto c
y:
	G = 0 - g
	goto z
}
func Fn11037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn11316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn11462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return base.B2i32(0 < i)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G25
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G25
	if r != J {
		goto b
	}
	K = Fn11454(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G11
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return base.B2i32(0 < B)
n:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn11470(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G10
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C != X {
		goto u
	}
	Y = Fn11471(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D != ac {
		goto v
	}
	ad = Fn11473(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn11472(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn11474(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G23
	if b == ag {
		goto f
	}
	ah = m.G24
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn11520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, B, b, C, j, k, n, D, E, d, f, F, G, H, g, o int32
	var c, I, p, J, q, K, L, h, N, O, P, r, s, Q, R, t int32
	var u, v, w, x, e, y, z, A, i int32
	var S int64
	_, _ = H, P
	l = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	C = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+102398, b)
	a = m.M
a:
	A = m.G1
	Fn11252(m, A+74299, 761, A+2891)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if -1 < t {
		goto j
	}
	u = m.G1
	Fn11252(m, u+74299, 762, u+2891)
	a = m.M
	e = 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		i = e
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
k:
	Q = m.G5
	R = m.Env.PyObject_SetAttr(m, c, p, Q)
	a = m.M
	t = R
	goto f
l:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+76))
	if q == 0 {
		goto k
	}
	K = m.G5
	L = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, p, K)
	a = m.M
	t = L
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	D = m.G1
	E = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+78734)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+102398, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
j:
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		e = v
		goto g
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	e = x
	goto g
}
func Fn11556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G22
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G22
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return int32(uint32(i) >> 31)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G25
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G25
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G25
	if r != J {
		goto b
	}
	K = Fn11465(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G11
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G11
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return int32(uint32(B) >> 31)
n:
	Q = m.G22
	if s != Q {
		goto b
	}
	R = Fn11557(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G10
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G10
	if C != X {
		goto u
	}
	Y = Fn11558(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G26
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G26
	if D != ac {
		goto v
	}
	ad = Fn11560(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G26
	if C != Z {
		goto b
	}
	aa = Fn11559(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G10
	if D != ae {
		goto b
	}
	af = Fn11561(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G23
	if b == ag {
		goto f
	}
	ah = m.G24
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G23
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn11701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn11819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[150])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&31, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn11891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[152])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&127, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn11936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn12126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn12270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
