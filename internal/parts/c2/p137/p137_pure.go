//go:build !arm64 && !amd64

package p137

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p136"
	"unsafe"
)

func Fn258(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+61373, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+61412, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, s, t, v, X, Y, e, j, Z, aa, ab, k, w int32
	var g, x, l, y, ac, z, A, c, ad, n, ae, af, ag, B, C, ah int32
	var D, E, F, G, H, f, I, ai, o, aj, ak, J, al, p, K, L int32
	var h, N, O, P, Q, R, S, d, q, T, U, i int32
	var am, r int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 24976
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+122245, b)
	a = m.M
a:
	H = m.G1
	Fn256(m, H+24942, 219, H+3800)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		i = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn256(m, N+24942, 219, N+3800)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ai = m.G2
	o = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	p = Fn365(m, aj, ai+21, ak, f, J, J, al)
	a = m.M
	if p == 0 {
		h = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto d
n:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ac != 36 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+899572+A<<2)+944))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto e
g:
	X = m.G1
	Y = Fn354(m, l3, l1+l2<<2, b+64, b+76, l2, s, X+24976)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto n
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 24976
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+122245, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, s, t, v, X, Y, e, j, Z, aa, ab, k, w int32
	var g, x, l, y, ac, z, A, c, ad, n, ae, af, ag, B, C, ah int32
	var D, E, F, G, H, f, I, ai, o, aj, ak, J, al, p, K, L int32
	var h, N, O, P, Q, R, S, d, q, T, U, i int32
	var am, r int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 17996
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+122245, b)
	a = m.M
a:
	H = m.G1
	Fn256(m, H+17962, 232, H+3800)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		i = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn256(m, N+17962, 232, N+3800)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ai = m.G2
	o = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	p = Fn365(m, aj, ai+22, ak, f, J, J, al)
	a = m.M
	if p == 0 {
		h = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto d
n:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ac != 36 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+899572+A<<2)+980))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto e
g:
	X = m.G1
	Y = Fn354(m, l3, l1+l2<<2, b+64, b+76, l2, s, X+17996)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto n
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 17996
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+122245, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn489(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var ad, d, ae, af, B, C, ag, ah, k, D, ai, aj, ak, E, F, al int32
	var l, G, am, an, ao, ap, aq, g, ar, p, H, I, as, at, au, av int32
	var h, aw, q, J, K, ax, L, N, O, i, ay, r, P, Q, n, R int32
	var S, T, az, U, aA, aB, aC, s, aD, V, W, aE, aF, X, Y, aG int32
	var aH, t, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, b int32
	_ = aQ
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	ad = m.G9
	d = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = m.G28
	if d != ae {
		goto l
	}
	af = m.G9
	B = *(*int32)(unsafe.Add(a, uint32(af)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ag = m.G9
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ah+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	aI = m.G34
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, A, aJ)
	a = m.M
	if aK == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	aN = m.G1
	aO = m.G38
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, aN+42663, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l0)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn528(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	aj = m.G29
	if d != aj {
		goto p
	}
	ak = m.G9
	E = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	al = m.G9
	l = *(*int32)(unsafe.Add(a, uint32(al+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	ai = Fn529(m, c)
	a = m.M
	b = ai
	goto a
p:
	an = m.G9
	if d != an {
		goto r
	}
	ao = m.G9
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	am = Fn529(m, c)
	a = m.M
	b = am
	goto a
r:
	as = m.G33
	if d != as {
		goto t
	}
	at = m.G33
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	ar = m.G9
	p = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, ar, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = ax & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	aw = m.G9
	q = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aw, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	az = m.G9
	U = m.T0[S].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = aD
	W = s
w:
	aE = m.G9
	aF = m.T0[V].(func(*base.Module, int32, int32) int32)(m, aE, W)
	a = m.M
	b = aF
	goto a
v:
	ay = m.G9
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, ay, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aG = Fn530(m, Y, c)
	a = m.M
	b = aG
	goto a
x:
	aA = m.G34
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_ExceptionMatches(m, aB)
	a = m.M
	if aC == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	aH = Fn529(m, c)
	a = m.M
	b = aH
	goto a
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[13])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[12])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[14])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G28
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G38
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+42663, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn973(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G29
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn974(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn974(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G33
	if d != am {
		goto t
	}
	an = m.G33
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn975(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn974(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn1259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G28
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G38
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+42663, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn1303(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G29
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn1304(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn1304(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G33
	if d != am {
		goto t
	}
	an = m.G33
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn1305(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn1304(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn1359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G28
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G38
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+42663, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn1464(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G29
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn1465(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn1465(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G33
	if d != am {
		goto t
	}
	an = m.G33
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn1466(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn1465(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn1665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, n, w, U, x, y, V, z, W, g, o, A int32
	var p, B, C, D, E, h, q, F, r, s, t, X, Y, u, G, Z int32
	var aa, ab, ac, ad, H, I, ae, af, J, ag, ah, ai, aj, ak, K, al int32
	var am, an, ao, c, ap, aq, ar, as, at, j, L, N, au, av, i, O int32
	var k, d, aw, ax, ay, az, aA, l, P, Q, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if v != S {
		goto j
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aB, aC) != 0 {
		return 1
	}
b:
	return 0
a:
	return b
f:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto k
	}
	return -1
d:
	return base.B2i32(0 < k)
e:
	if i == 0 {
		b = q
		goto a
	}
	if g&2 != 0 {
		goto l
	}
	O = i
m:
	k = O
	goto d
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = au - av
	goto e
c:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto o
	}
	return -1
i:
	V = m.G24
	if f != V {
		goto p
	}
	if l0 == l1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G24
	if z != W {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto r
	}
	h = int32(uint32(g) >> 3)
s:
	q = 0
	if h == q {
		b = q
		goto a
	}
	if h == 1 {
		goto n
	}
	F = h<<2 + 8
	r = l0 + F
	s = l1 + F
	t = h
t:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	u = X - Y
	if uint32(t) < 2 {
		i = u
		goto e
	}
	G = -4
	if u == 0 {
		r = r + G
		s = s + G
		t = t + -1
		goto t
	}
	i = u
	goto e
j:
	T = m.G24
	if v != T {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(n) {
		goto u
	}
	w = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(e, base.F64_convert_i32_s(U*(w-n&3))) != 0 {
		b = w
		goto a
	}
	goto b
u:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_gt(e, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	x = n & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto w
	}
	y = 1
	if uint32(y) < uint32(x) {
		b = y
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
w:
	if x == 0 {
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
p:
	ab = m.G26
	if f != ab {
		goto x
	}
	if l0 == l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G26
	if ac != ad {
		goto c
	}
	H = -1
	I = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if I != H {
		goto y
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		b = H
		goto a
	}
y:
	return base.B2i32(0 < I)
q:
	Z = m.G25
	if z != Z {
		goto c
	}
	aa = Fn1659(m, l0, l1)
	a = m.M
	return aa
r:
	A = 3
	p = g & A
	B = o & A
	if !(uint32(p) <= uint32(B)) {
		k = -1
		goto d
	}
	if !(uint32(B) <= uint32(p)) {
		k = 1
		goto d
	}
	C = 3
	D = int32(uint32(g) >> (uint(C) % 32))
	E = (D - int32(uint32(o)>>(uint(C)%32))) * (1 - p)
	if E != 0 {
		k = E
		goto d
	}
	h = D
	goto s
x:
	af = m.G30
	if f != af {
		goto z
	}
	if l0 == l1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G30
	if J != ag {
		goto A
	}
	ah = Fn1674(m, l0, l1)
	a = m.M
	return ah
z:
	ak = m.G31
	if f != ak {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G31
	if K != al {
		goto B
	}
	am = Fn1676(m, l0, l1)
	a = m.M
	return am
A:
	ai = m.G31
	if J != ai {
		goto c
	}
	aj = Fn1675(m, l0, l1)
	a = m.M
	return aj
B:
	an = m.G30
	if K != an {
		goto c
	}
	ao = Fn1677(m, l0, l1)
	a = m.M
	return ao
o:
	ap = m.G22
	if c == ap {
		goto g
	}
	aq = m.G21
	if c == aq {
		goto g
	}
	ar = m.G5
	if c != ar {
		goto C
	}
g:
	as = m.G22
	j = base.B2i32(c == as)
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		b = j
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = j
	goto a
C:
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = at
	goto D
l:
	O = 0 - i
	goto m
k:
	aw = m.G22
	if d == aw {
		goto h
	}
	ax = m.G21
	if d == ax {
		goto h
	}
	ay = m.G5
	if d != ay {
		goto E
	}
h:
	az = m.G22
	l = base.B2i32(d == az)
F:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
E:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = aA
	goto F
}
func Fn2119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G28
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G38
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+42663, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn2219(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G29
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn2220(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn2220(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G33
	if d != am {
		goto t
	}
	an = m.G33
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn2221(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn2220(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn2420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G28
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G38
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+42663, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn2422(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G29
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn2423(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn2423(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G33
	if d != am {
		goto t
	}
	an = m.G33
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn2424(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn2423(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn2479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[17])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[16])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn2662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, g, b, al, am, u, an, ao, ap, e, D, aq, ar, as, k, at int32
	var au, E, F, l, n, G, H, I, av, f, v, d, aw, J, ax, w int32
	var K, x, L, N, y, z, ay, O, P, h, A, Q, R, az, aA, aB int32
	var i, S, T, U, V, W, X, o, Y, Z, p, aa, ab, aC, j, ac int32
	var aD, aE, aF, B, ad, ae, af, ag, aG, aH, aI, aJ, q, r, ah, ai int32
	var c, s, aK, aj, t, C int32
	_, _ = as, aF
	ak = m.G0
	g = ak - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch al {
	case 0:
		goto o
	case 1:
		goto p
	default:
		C = 0
	}
g:
	m.G0 = g + 32
	return C
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2466(m, l0)
	a = m.M
	C = t
	goto g
a:
	Fn2427(m, c)
	a = m.M
	s = 0
	Fn2427(m, s)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aK == s {
		t = s
		goto b
	}
	aj = m.G1
	Fn2652(m)
	a = m.M
	Fn2452(m, aj+35496, 296, aj+2445)
	a = m.M
	t = s
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	if p == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if j != 0 {
		goto q
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ac + 52693
	aD = m.G11
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, ac+61685, g+16)
	a = m.M
	c = o
	goto a
c:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		t = U
		goto b
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	t = W
	goto b
j:
	Q = m.T0[A].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Q != 0 {
		X = P
		o = h
		Y = A
		Z = Q
		goto h
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		i = h
		goto c
	}
	az = m.G18
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn2477(m, R, aA)
	a = m.M
	if aB == 0 {
		c = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto c
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	if O == 0 {
		c = l
		goto a
	}
	P = -1
	h = l
	A = O
	goto j
e:
	aw = m.G28
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != aw {
		goto s
	}
	if J <= f {
		i = d
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(ax+f<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K < 1073741824 {
		N = K
		y = w
		goto k
	}
	z = w
l:
	X = f + 1
	o = d
	Y = 0
	Z = z
	goto h
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	if l2 == G {
		c = n
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I != 0 {
		P = H
		h = n
		A = I
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = H
	v = av
	d = n
	goto e
o:
	am = m.G5
	if l2 == am {
		goto t
	}
	u = 0
	if l2 == u {
		c = u
		goto a
	}
	an = m.G1
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+36199)
	a = m.M
	c = u
	goto a
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = D + 115234
		aq = m.G41
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = m.Env.PyErr_Format(m, ar, D+8717, g)
		a = m.M
		c = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = m.G28
	if k == at {
		goto u
	}
	au = m.G29
	if k != au {
		goto v
	}
u:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		f = E
		v = k
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	f = E
	v = k
	d = e
	goto e
v:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto r
	}
	c = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
	z = y
	goto l
s:
	if J <= f {
		i = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		z = x
		goto l
	}
	N = L
	y = x
	goto k
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	if af == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 0 {
		goto m
	}
	aG = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, j, B)
	a = m.M
	q = aG
n:
	if q == 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = q
	goto g
m:
	if ae == 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if aH != 0 {
		aI = Fn2637(m, j, B)
		a = m.M
		q = aI
		goto n
	}
w:
	aJ = Fn2638(m, j, B)
	a = m.M
	q = aJ
	goto n
}
func Fn2720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[19])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[18])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[18])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, d, b, X, Y, Z, aa, ab, i, u, ac, ad, ae, v, w, o int32
	var p, af, j, c, ag, ah, q, x, k, y, z, ai, e, A, aj, ak int32
	var al, B, am, C, r, an, D, ao, ap, g, aq, ar, as, E, F, G int32
	var H, I, l, J, K, L, N, O, P, Q, h, f, R, S, T, U int32
	var s, at, V, n, t int32
	_, _ = ae, al
	W = m.G0
	d = W - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch X {
	case 0:
		goto l
	case 1:
		goto m
	default:
		t = 0
	}
g:
	m.G0 = d + 32
	return t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2736(m, l0)
	a = m.M
	t = n
	goto g
a:
	s = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if at == s {
		n = s
		goto b
	}
	V = m.G1
	Fn2850(m)
	a = m.M
	Fn2709(m, V+35496, 1040, V+4148)
	a = m.M
	n = s
	goto b
c:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if f == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag <= j {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(ah+j<<2)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if k == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if e != 0 {
		goto p
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A + 56383
	aj = m.G11
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, A+61685, d+16)
	a = m.M
	h = c
	f = 0
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if l2 == p {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = af
	c = o
	goto d
l:
	Y = m.G5
	if l2 == Y {
		goto r
	}
	if l2 == 0 {
		goto a
	}
	Z = m.G1
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.Env.PyErr_SetString(m, ab, Z+36199)
	a = m.M
	goto a
r:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = u + 115234
		ac = m.G41
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, u+8717, d)
		a = m.M
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		j = v
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	j = v
	c = i
	goto d
q:
	if o == 0 {
		goto a
	}
	h = o
	f = p
	goto c
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		n = O
		goto b
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	n = Q
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
s:
	am = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if D == 0 {
		goto t
	}
	ao = m.T0[D].(func(*base.Module, int32, int32) int32)(m, r, C)
	a = m.M
	g = ao
u:
	if g == 0 {
		h = c
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	E = m.Env.PyObject_VectorcallMethod(m, as, d+20, int32(-2147483645), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if E != 0 {
		goto v
	}
	h = c
	f = 0
	goto c
t:
	ap = m.Env.PyObject_GetAttr(m, r, C)
	a = m.M
	g = ap
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	t = E
	goto g
}
func Fn2983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, d, b, X, Y, Z, aa, ab, i, u, ac, ad, ae, v, w, o int32
	var p, af, j, c, ag, ah, q, x, k, y, z, ai, e, A, aj, ak int32
	var al, B, am, C, r, an, D, ao, ap, g, aq, ar, as, E, F, G int32
	var H, I, l, J, K, L, N, O, P, Q, h, f, R, S, T, U int32
	var s, at, V, n, t int32
	_, _ = ae, al
	W = m.G0
	d = W - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch X {
	case 0:
		goto l
	case 1:
		goto m
	default:
		t = 0
	}
g:
	m.G0 = d + 32
	return t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2736(m, l0)
	a = m.M
	t = n
	goto g
a:
	s = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if at == s {
		n = s
		goto b
	}
	V = m.G1
	Fn2850(m)
	a = m.M
	Fn2709(m, V+35496, 1038, V+4148)
	a = m.M
	n = s
	goto b
c:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if f == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag <= j {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(ah+j<<2)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if k == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if e != 0 {
		goto p
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A + 56383
	aj = m.G11
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, A+61685, d+16)
	a = m.M
	h = c
	f = 0
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if l2 == p {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = af
	c = o
	goto d
l:
	Y = m.G5
	if l2 == Y {
		goto r
	}
	if l2 == 0 {
		goto a
	}
	Z = m.G1
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.Env.PyErr_SetString(m, ab, Z+36199)
	a = m.M
	goto a
r:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = u + 115234
		ac = m.G41
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, u+8717, d)
		a = m.M
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		j = v
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	j = v
	c = i
	goto d
q:
	if o == 0 {
		goto a
	}
	h = o
	f = p
	goto c
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		n = O
		goto b
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	n = Q
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
s:
	am = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[22])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if D == 0 {
		goto t
	}
	ao = m.T0[D].(func(*base.Module, int32, int32) int32)(m, r, C)
	a = m.M
	g = ao
u:
	if g == 0 {
		h = c
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	E = m.Env.PyObject_VectorcallMethod(m, as, d+20, int32(-2147483645), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if E != 0 {
		goto v
	}
	h = c
	f = 0
	goto c
t:
	ap = m.Env.PyObject_GetAttr(m, r, C)
	a = m.M
	g = ap
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	t = E
	goto g
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn3590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, w, W, g, n, x, o, y, z, A int32
	var B, h, p, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, c, ab, ac, ad, ae, af, j, H, I, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, k, O, P, az, aA, i, Q, l, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if v != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aB, aC) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return base.B2i32(0 < l)
e:
	if i == 0 {
		b = p
		goto a
	}
	if g&2 != 0 {
		goto j
	}
	Q = i
k:
	l = Q
	goto d
b:
	return 0
l:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto m
	}
	return -1
h:
	V = m.G24
	if f != V {
		goto n
	}
	if l0 == l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G24
	if w != W {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != n {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	p = 0
	if h == p {
		b = p
		goto a
	}
	if h == 1 {
		goto l
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
r:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	t = X - Y
	if uint32(s) < 2 {
		i = t
		goto e
	}
	D = -4
	if t == 0 {
		q = q + D
		r = r + D
		s = s + -1
		goto r
	}
	i = t
	goto e
i:
	T = m.G24
	if v != T {
		goto c
	}
	U = Fn3471(m, l0, l1)
	a = m.M
	return U
n:
	ag = m.G26
	if f != ag {
		goto s
	}
	if l0 == l1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G26
	if ah != ai {
		goto c
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto t
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
t:
	return base.B2i32(0 < K)
o:
	Z = m.G25
	if w != Z {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto u
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto b
p:
	x = 3
	o = g & x
	y = n & x
	if !(uint32(o) <= uint32(y)) {
		l = -1
		goto d
	}
	if !(uint32(y) <= uint32(o)) {
		l = 1
		goto d
	}
	z = 3
	A = int32(uint32(g) >> (uint(z) % 32))
	B = (A - int32(uint32(n)>>(uint(z)%32))) * (1 - o)
	if B != 0 {
		l = B
		goto d
	}
	h = A
	goto q
u:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_lt(e, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto w
	}
	G = 1
	if uint32(G) < uint32(F) {
		goto b
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = G
		goto a
	}
x:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto y
	}
	return -1
w:
	if F == 0 {
		return 1
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto x
y:
	ab = m.G22
	if c == ab {
		goto f
	}
	ac = m.G21
	if c == ac {
		goto f
	}
	ad = m.G5
	if c != ad {
		goto z
	}
f:
	ae = m.G22
	j = base.B2i32(c == ae)
A:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = j
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
z:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = af
	goto A
s:
	ak = m.G30
	if f != ak {
		goto B
	}
	if l0 == l1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G30
	if L != al {
		goto C
	}
	am = Fn3591(m, l0, l1)
	a = m.M
	return am
B:
	ap = m.G31
	if f != ap {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G31
	if N != aq {
		goto D
	}
	ar = Fn3593(m, l0, l1)
	a = m.M
	return ar
C:
	an = m.G31
	if L != an {
		goto c
	}
	ao = Fn3592(m, l0, l1)
	a = m.M
	return ao
D:
	as = m.G30
	if N != as {
		goto c
	}
	at = Fn3594(m, l0, l1)
	a = m.M
	return at
m:
	au = m.G22
	if d == au {
		goto g
	}
	av = m.G21
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G22
	k = base.B2i32(d == ax)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = k
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = k
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	k = ay
	goto F
j:
	Q = 0 - i
	goto k
}
func Fn3753(m *base.Module) int32 {
	a := m.M
	var w, b, f, x, g, h, y, i, j, z, k, A, l, B, n, C int32
	var o, D, p, q, E, r, d, F, G, s, e, H, I, t, c, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, u, v int32
	var aE int64
	w = m.G0
	b = w - 192
	m.G0 = b
	f = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = k
	if k == 0 {
		goto a
	}
	A = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	l = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))) = n
	if n == 0 {
		goto a
	}
	C = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	o = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))) = r
	if r == 0 {
		goto a
	}
	d = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	aE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aE
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	u = m.Env.PyTuple_FromArray(m, b, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = u
	if u != 0 {
		v = 0
		goto b
	}
a:
	v = -1
b:
	m.G0 = b + 192
	return v
}
func Fn4001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[89])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[88])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[88])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn4049(m *base.Module) int32 {
	a := m.M
	var E, b, p, c, f, F, G, H, I, J, q, g, K, L, N, O int32
	var P, r, h, Q, R, S, T, U, s, i, V, W, X, Y, t, j int32
	var Z, aa, ab, ac, ad, u, k, ae, af, ag, ah, ai, v, e, aj, ak int32
	var al, am, w, an, ao, ap, aq, ar, x, d, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, y, z, A, n, B, o, C, D, l int32
	var aF, aG int64
	E = m.G0
	b = E - 80
	m.G0 = b
	p = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		l = p
		goto b
	}
	f = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	q = Fn4057(m, b+28, b+32, H, I, J, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	r = Fn4057(m, b+24, b+32, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	s = Fn4057(m, b+20, b+32, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	t = Fn4057(m, b+16, b+32, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	u = Fn4057(m, b+12, b+32, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	v = Fn4057(m, b+8, b+32, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	x = Fn4057(m, b+4, b+32, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	y = Fn4057(m, b, b+32, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137]))) = y
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		l = 0
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	n = 0
	if A == n {
		D = n
		goto c
	}
	l = n
b:
	m.G0 = b + 80
	return l
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = D
	goto b
a:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		l = p
		goto b
	}
	o = -1
	C = B + o
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		l = o
		goto b
	}
	D = o
	goto c
}
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, r, s, v, V, W, c, l, X, Y, Z, n, w int32
	var d, x, aa, ab, y, ac, ad, o, ae, af, ag, z, A, ah, e, p int32
	var B, ai, t, aj, g, C, D, E, ak, al, am, F, G, f, H, q int32
	var I, J, K, L, N, O, an, ao, h, P, i, j, Q, R, S, k int32
	var ap int64
	_, _ = Z, ag
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	U = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 81620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+122245, b)
	a = m.M
a:
	S = m.G1
	Fn4056(m, S+81589, 38, S+1758)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	p = 0
	if e == p {
		q = p
		goto c
	}
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[141])))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, t, aj)
	a = m.M
	if g == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		f = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	f = g
i:
	H = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if 0 <= H {
		goto o
	}
	q = f
c:
	Fn4045(m, e)
	a = m.M
	Fn4045(m, q)
	a = m.M
	I = m.G1
	Fn4056(m, I+81589, 41, I+1758)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		i = J
		j = p
		goto d
	}
	k = p
	goto b
p:
	ah = m.Env.PyObject_GetItem(m, d, y)
	a = m.M
	e = ah
	goto h
q:
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = m.G9
	ab = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[139])))
	if x == aa {
		goto r
	}
	ac = m.G33
	if x != ac {
		goto p
	}
r:
	ad = Fn4098(m, d, y)
	a = m.M
	e = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto e
g:
	V = m.G1
	W = Fn4097(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+81620)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto q
	}
	if l2 != 0 {
		d = c
		goto e
	}
	if c != 0 {
		d = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, l+122245, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
d:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		k = j
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = m.G22
	ao = m.G21
	if H != 0 {
		goto u
	}
	h = an
v:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		i = d
		j = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	i = d
	j = h
	goto d
n:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto w
	}
	E = 0
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_GivenExceptionMatches(m, D, al)
	a = m.M
	if am == E {
		q = E
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	F = 0
	G = Fn4058(m, t)
	a = m.M
	if G == F {
		q = F
		goto c
	}
	f = G
	goto i
u:
	h = ao
	goto v
}
func Fn4103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, r, s, v, V, W, c, l, X, Y, Z, n, w int32
	var d, x, aa, ab, y, ac, ad, o, ae, af, ag, z, A, ah, e, p int32
	var B, ai, t, aj, g, C, D, E, ak, al, am, F, G, f, H, q int32
	var I, J, K, L, N, O, an, ao, h, P, i, j, Q, R, S, k int32
	var ap int64
	_, _ = Z, ag
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	U = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69207
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+122245, b)
	a = m.M
a:
	S = m.G1
	Fn4056(m, S+69176, 44, S+1758)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	p = 0
	if e == p {
		q = p
		goto c
	}
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[141])))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, t, aj)
	a = m.M
	if g == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		f = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	f = g
i:
	H = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if 0 <= H {
		goto o
	}
	q = f
c:
	Fn4045(m, e)
	a = m.M
	Fn4045(m, q)
	a = m.M
	I = m.G1
	Fn4056(m, I+69176, 47, I+1758)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		i = J
		j = p
		goto d
	}
	k = p
	goto b
p:
	ah = m.Env.PyObject_GetItem(m, d, y)
	a = m.M
	e = ah
	goto h
q:
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = m.G9
	ab = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[139])))
	if x == aa {
		goto r
	}
	ac = m.G33
	if x != ac {
		goto p
	}
r:
	ad = Fn4098(m, d, y)
	a = m.M
	e = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto e
g:
	V = m.G1
	W = Fn4097(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+69207)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto q
	}
	if l2 != 0 {
		d = c
		goto e
	}
	if c != 0 {
		d = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, l+122245, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
d:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		k = j
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = m.G21
	ao = m.G22
	if H == 1 {
		goto u
	}
	h = an
v:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		i = d
		j = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	i = d
	j = h
	goto d
n:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto w
	}
	E = 0
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_GivenExceptionMatches(m, D, al)
	a = m.M
	if am == E {
		q = E
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	F = 0
	G = Fn4058(m, t)
	a = m.M
	if G == F {
		q = F
		goto c
	}
	f = G
	goto i
u:
	h = ao
	goto v
}
func Fn4104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, r, s, v, V, W, c, l, X, Y, Z, n, w int32
	var d, x, aa, ab, y, ac, ad, o, ae, af, ag, z, A, ah, e, p int32
	var B, ai, t, aj, g, C, D, E, ak, al, am, F, G, f, H, q int32
	var I, J, K, L, N, O, an, ao, h, P, i, j, Q, R, S, k int32
	var ap int64
	_, _ = Z, ag
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	U = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+122245, b)
	a = m.M
a:
	S = m.G1
	Fn4056(m, S+77316, 50, S+1758)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	p = 0
	if e == p {
		q = p
		goto c
	}
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, t, aj)
	a = m.M
	if g == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		f = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	f = g
i:
	H = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if 0 <= H {
		goto o
	}
	q = f
c:
	Fn4045(m, e)
	a = m.M
	Fn4045(m, q)
	a = m.M
	I = m.G1
	Fn4056(m, I+77316, 53, I+1758)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		i = J
		j = p
		goto d
	}
	k = p
	goto b
p:
	ah = m.Env.PyObject_GetItem(m, d, y)
	a = m.M
	e = ah
	goto h
q:
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = m.G9
	ab = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[139])))
	if x == aa {
		goto r
	}
	ac = m.G33
	if x != ac {
		goto p
	}
r:
	ad = Fn4098(m, d, y)
	a = m.M
	e = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto e
g:
	V = m.G1
	W = Fn4097(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+77347)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto q
	}
	if l2 != 0 {
		d = c
		goto e
	}
	if c != 0 {
		d = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77347
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, l+122245, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
d:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		k = j
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = m.G21
	ao = m.G22
	if H == 1 {
		goto u
	}
	h = an
v:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		i = d
		j = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	i = d
	j = h
	goto d
n:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto w
	}
	E = 0
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_GivenExceptionMatches(m, D, al)
	a = m.M
	if am == E {
		q = E
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	F = 0
	G = Fn4058(m, t)
	a = m.M
	if G == F {
		q = F
		goto c
	}
	f = G
	goto i
u:
	h = ao
	goto v
}
func Fn4106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, r, s, v, V, W, c, l, X, Y, Z, n, w int32
	var d, x, aa, ab, y, ac, ad, o, ae, af, ag, z, A, ah, e, p int32
	var B, ai, t, aj, g, C, D, E, ak, al, am, F, G, f, H, q int32
	var I, J, K, L, N, O, an, ao, h, P, i, j, Q, R, S, k int32
	var ap int64
	_, _ = Z, ag
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	U = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+122245, b)
	a = m.M
a:
	S = m.G1
	Fn4056(m, S+76253, 79, S+1758)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	p = 0
	if e == p {
		q = p
		goto c
	}
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143])))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, t, aj)
	a = m.M
	if g == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		f = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	f = g
i:
	H = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if 0 <= H {
		goto o
	}
	q = f
c:
	Fn4045(m, e)
	a = m.M
	Fn4045(m, q)
	a = m.M
	I = m.G1
	Fn4056(m, I+76253, 82, I+1758)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		i = J
		j = p
		goto d
	}
	k = p
	goto b
p:
	ah = m.Env.PyObject_GetItem(m, d, y)
	a = m.M
	e = ah
	goto h
q:
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = m.G9
	ab = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[139])))
	if x == aa {
		goto r
	}
	ac = m.G33
	if x != ac {
		goto p
	}
r:
	ad = Fn4098(m, d, y)
	a = m.M
	e = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto e
g:
	V = m.G1
	W = Fn4097(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+76284)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto q
	}
	if l2 != 0 {
		d = c
		goto e
	}
	if c != 0 {
		d = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, l+122245, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
d:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		k = j
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = m.G21
	ao = m.G22
	if H == 1 {
		goto u
	}
	h = an
v:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		i = d
		j = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	i = d
	j = h
	goto d
n:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto w
	}
	E = 0
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_GivenExceptionMatches(m, D, al)
	a = m.M
	if am == E {
		q = E
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	F = 0
	G = Fn4058(m, t)
	a = m.M
	if G == F {
		q = F
		goto c
	}
	f = G
	goto i
u:
	h = ao
	goto v
}
func Fn4178(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+2188 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 64 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[144]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+932756+q<<2+996))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn4248(m *base.Module) int32 {
	a := m.M
	var N, b, f, O, P, j, k, Q, l, n, R, o, c, S, T, U int32
	var p, d, V, W, q, g, X, Y, Z, r, h, aa, ab, s, t, ac int32
	var u, v, w, x, ad, y, i, ae, af, z, e, ag, ah, ai, A, B int32
	var aj, C, ak, al, D, E, am, F, G, an, H, ao, ap, I, J, K int32
	var L int32
	var aq, ar, as, at int64
	N = m.G0
	b = N - 32
	m.G0 = b
	f = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151]))) = o
	if o == 0 {
		goto a
	}
	c = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	p = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = p
	if p == 0 {
		goto a
	}
	d = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	Z = m.G5
	r = m.Env.PySlice_New(m, X, Y, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[168]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	A = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177]))) = C
	if C == 0 {
		goto a
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = m.G1
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[178]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[182]))) = H
	if H == 0 {
		goto a
	}
	ao = m.G22
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = m.G1
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[183]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[185]))) = K
	if K != 0 {
		L = 0
		goto b
	}
a:
	L = -1
b:
	m.G0 = b + 32
	return L
}
func Fn4400(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, f, o, w, Z, aa, ab, ac, x, ad, p, ae, h, y, z int32
	var af, ag, ah, A, e, ai, B, aj, C, ak, al, c, k, D, am, an int32
	var ao, q, r, E, F, G, H, I, i, g, J, ap, l, K, L, N int32
	var O, n, P, Q, aq, s, R, ar, as, at, j, S, au, t, T, U int32
	var av, aw, ax, u, V, W, d, X, v int32
	_, _, _ = ab, at, ax
	Y = m.G0
	b = Y - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto k
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 57110
	Z = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, w+61685, b)
	a = m.M
	d = 462
a:
	X = m.G1
	Fn4266(m, X+56438, d, X+1361)
	a = m.M
	v = 0
d:
	m.G0 = b + 48
	return v
k:
	ac = m.G5
	if o != ac {
		s = o
		goto e
	}
	x = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[186])))
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ad, p, ae)
	a = m.M
	if h == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	e = h
f:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[188])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if C == 0 {
		goto m
	}
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	c = ak
n:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto o
	}
	if 1073741823 < k {
		goto g
	}
	D = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = m.G27
	if an == ao {
		goto q
	}
	I = b + 44
	i = c
	g = 0
	J = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	l = Fn4260(m, i, I, J)
	a = m.M
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if l != 0 {
		goto s
	}
	d = 463
	goto a
p:
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 44490
	av = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, U+61685, b+16)
	a = m.M
	u = 463
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = u
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto a
o:
	t = 463
	if 1073741823 < k {
		d = t
		goto a
	}
	T = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = t
	goto a
c:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		v = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = au
	goto d
e:
	if s != 0 {
		j = s
		goto c
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 57110
	ar = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, R+61685, b+32)
	a = m.M
	d = 464
	goto a
l:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto i
	}
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, z, ag)
	a = m.M
	if ah != 0 {
		goto t
	}
	d = 463
	goto a
i:
	A = Fn4269(m, p)
	a = m.M
	if A != 0 {
		e = A
		goto f
	}
	d = 463
	goto a
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
m:
	al = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	c = al
	goto n
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	I = b + 40
	i = q
	g = r
	J = 2
	goto r
s:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	if n == 0 {
		j = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		j = l
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = aq
	goto e
}
func Fn4409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, J, b, r, f, s, n, t, K, L, o, N, O, P, Q, g int32
	var R, S, T, U, V, W, h, X, Y, Z, c, d, e, p, u, v int32
	var w, x, y, z, A, B, aa, ab, ac, ad, ae, i, C, D, j, E int32
	var F, k, G, H, I, l int32
	var af, ag int64
	_, _, _, _ = Q, T, Z, ae
	q = 0
	J = m.G0
	b = J - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	r = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	if l3 == q {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	s = l1 + l2<<2
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + 16482
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g + 122704
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, g+122245, b+16)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if k == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	I = m.G1
	Fn4266(m, I+16451, 528, I+1361)
	a = m.M
	l = 0
e:
	m.G0 = b + 128
	return l
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c != 0 {
		goto m
	}
	A = b + 96 | 4
n:
	B = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 16482
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, B+107563, b+48)
	a = m.M
	goto a
j:
	U = m.G1
	V = Fn4368(m, l3, s, b+96, b+112, l2, f, U+16482)
	a = m.M
	if V < 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h + 16482
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto l
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 16482
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, o+107563, b)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	K = m.G1
	L = Fn4368(m, l3, s, b+96, b+112, l2, f, K+16482)
	a = m.M
	if L < 0 {
		goto a
	}
	goto h
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d == 0 {
		A = b + 96 | 8
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	p = Fn4410(m, e, c, d)
	a = m.M
	if e == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto i
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		l = p
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		l = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = p
	goto e
}
func Fn5145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, S, b, T, q, r, u, U, V, d, n, W, X, Y, o, v int32
	var c, Z, w, x, aa, y, ab, p, ac, ad, ae, z, A, af, ag, B int32
	var C, D, E, ah, s, ai, h, F, G, aj, ak, al, H, e, I, J int32
	var K, am, an, i, L, N, O, ao, f, g, j, k, P, Q, R, l int32
	var ap int64
	_, _ = Y, ae
	t = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	T = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == t {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 61350
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, p+122245, b)
	a = m.M
a:
	R = m.G1
	Fn4944(m, R+61314, 171, R+3579)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
d:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		l = j
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto b
m:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = m.G8
	if af == ag {
		goto n
	}
	B = m.G21
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		f = B
		g = c
		goto c
	}
	D = m.G21
	*(*int32)(unsafe.Add(a, uint32(D))) = C + 1
	f = D
	g = c
c:
	if g == 0 {
		l = f
		goto b
	}
	j = f
	k = g
	goto d
o:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	Z = m.G5
	if c != Z {
		goto m
	}
	w = m.G22
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = m.G5
	if 1073741823 < x {
		j = w
		k = aa
		goto d
	}
	y = m.G22
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	ab = m.G5
	j = y
	k = ab
	goto d
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto e
g:
	U = m.G1
	V = Fn5146(m, l3, l1+l2<<2, b+64, b+76, l2, q, U+61350)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 61350
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, n+122245, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
n:
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		e = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	e = h
h:
	I = m.Env.PySequence_Contains(m, e, c)
	a = m.M
	if I < 0 {
		N = e
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = m.G21
	an = m.G22
	if I == 1 {
		goto s
	}
	i = am
t:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		f = i
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	f = i
	g = c
	goto c
i:
	Fn4894(m, N)
	a = m.M
	O = m.G1
	Fn4944(m, O+61314, 172, O+3579)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = 0
	g = ao
	goto c
r:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto u
	}
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, G, ak)
	a = m.M
	if al == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	H = Fn4947(m, s)
	a = m.M
	if H != 0 {
		e = H
		goto h
	}
v:
	N = 0
	goto i
s:
	i = an
	goto t
}
func Fn5481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[194])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[195])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[194])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[194])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn5521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, at, au, av, aw, ax, c, E, ay, d, az, aA, aB, aC, F int32
	var aD, G, r, H, s, t, I, J, u, K, aE, g, L, v, w, N int32
	var aF, O, x, f, aG, aH, aI, l, y, P, z, Q, aJ, R, A, S int32
	var aK, T, h, B, aL, C, aM, U, V, W, n, X, Y, aN, aO, aP int32
	var Z, aQ, aR, aS, i, aa, ab, aT, ac, ad, ae, o, af, ag, j, ah int32
	var ai, aU, D, p, aj, ak, aV, aW, k, al, am, an, ao, ap, q, aq int32
	var ar, e int32
	_, _ = aS, aW
	as = m.G0
	b = as - 32
	m.G0 = b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	if at == 0 {
		goto q
	}
	av = m.G1
	aw = m.G17
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+54409)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ay = m.G19
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	if l1 == d {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aB&64 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if -1 < F {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aD&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aM = Fn5524(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aM {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	aq = Fn5509(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 1 {
		goto y
	}
	e = ar
	goto a
e:
	Fn5525(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[196])))
	if aO != aP {
		goto z
	}
	Z = Fn5521(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	e = j
	goto a
f:
	aL = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aL
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aE = m.G15
	g = base.B2i32(d == aE)
	goto b
B:
	w = d + 16
	N = v
F:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aF {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aI&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aK = m.G15
	if f == aK {
		h = l
		goto d
	}
	goto c
N:
	Fn5514(m, l0)
	a = m.M
	goto e
z:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[197])))
	aS = m.Env.PyObject_GetOptionalAttr(m, c, aR, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	ae = 0
	o = Fn5481(m, i, b|4, ad+base.B2i32(l3 != ae)|-2147483648, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		j = o
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = Fn5516(m, aV, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	al = Fn5509(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 1 {
		e = ap
		goto a
	}
	Fn5510(m, al, ap, 0)
	a = m.M
	e = ao
	goto a
y:
	Fn5510(m, aq, ar, 0)
	a = m.M
	e = q
	goto a
}
func Fn5595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 73049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn5488(m, Q+73004, 174, Q+3493)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 73049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn5596(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn5583(m, l3, x, b+56, b+72, l2, i, Y+73049)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn5583(m, l3, x, b+56, b+72, l2, i, T+73049)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn5779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[200])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[201])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[200])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[200])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn6250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, s, t, v, X, w, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96494
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+122245, b)
	a = m.M
a:
	I = m.G1
	Fn6125(m, I+96454, 75, I+2338)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn6125(m, N+96454, 75, N+2338)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	p = Fn6237(m, aj, ai+3338, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+954660+B<<2)+900))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	X = m.G1
	w = 0
	Y = Fn6230(m, l3, l1+l2<<2, b+64, b+76, l2, s, X+96494, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < w {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 96494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+122245, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, N, b, O, n, o, r, P, Q, f, g, R, S, T, h, s int32
	var e, U, t, V, u, W, i, X, Y, Z, v, w, aa, d, ab, x int32
	var ac, y, ad, ae, c, j, z, A, B, af, ag, C, D, p, E, F int32
	var G, H, I, k, J, K, L, l int32
	var ah int64
	_, _ = T, Z
	q = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	O = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	if l3 == q {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 63648
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+122245, b)
	a = m.M
a:
	L = m.G1
	Fn6343(m, L+63514, 99, L+3353)
	a = m.M
	l = 0
d:
	m.G0 = b + 64
	return l
h:
	if d == 0 {
		goto b
	}
	ab = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[212])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if y == 0 {
		goto l
	}
	ad = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	c = ad
m:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto n
	}
	if 1073741823 < j {
		goto i
	}
	z = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
o:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	C = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483647), B)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto e
	}
	p = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		F = p
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto e
	}
	F = E
p:
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if C == 0 {
		goto b
	}
	k = C
q:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		l = k
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = k
	goto d
r:
	aa = m.Env.PyObject_GetAttr(m, e, t)
	a = m.M
	d = aa
	goto h
s:
	if f == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	U = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[211])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if u == 0 {
		goto r
	}
	W = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, t)
	a = m.M
	d = W
	goto h
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	e = h
	goto c
g:
	P = m.G1
	Q = Fn6388(m, l3, l1+l2<<2, b+56, b+52, l2, n, P+63648)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 0 {
		goto s
	}
	if l2 != 0 {
		e = f
		goto c
	}
	if f != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 63648
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 122704
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, g+122245, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
b:
	I = m.G1
	Fn6343(m, I+63514, 101, I+3353)
	a = m.M
	k = 0
	goto q
l:
	ae = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	c = ae
	goto m
n:
	if 1073741823 < j {
		goto b
	}
	H = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn6851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, n, w, U, x, y, V, z, W, g, o, A int32
	var p, B, C, D, E, h, q, F, r, s, t, X, Y, u, G, Z int32
	var aa, ab, ac, ad, H, I, ae, af, J, ag, ah, ai, aj, ak, K, al int32
	var am, an, ao, c, ap, aq, ar, as, at, j, L, N, au, av, i, O int32
	var k, d, aw, ax, ay, az, aA, l, P, Q, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if v != S {
		goto j
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aB, aC) != 0 {
		return 1
	}
b:
	return 0
a:
	return b
f:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto k
	}
	return -1
d:
	return base.B2i32(0 < k)
e:
	if i == 0 {
		b = q
		goto a
	}
	if g&2 != 0 {
		goto l
	}
	O = i
m:
	k = O
	goto d
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = au - av
	goto e
c:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto o
	}
	return -1
i:
	V = m.G24
	if f != V {
		goto p
	}
	if l0 == l1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G24
	if z != W {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto r
	}
	h = int32(uint32(g) >> 3)
s:
	q = 0
	if h == q {
		b = q
		goto a
	}
	if h == 1 {
		goto n
	}
	F = h<<2 + 8
	r = l0 + F
	s = l1 + F
	t = h
t:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	u = X - Y
	if uint32(t) < 2 {
		i = u
		goto e
	}
	G = -4
	if u == 0 {
		r = r + G
		s = s + G
		t = t + -1
		goto t
	}
	i = u
	goto e
j:
	T = m.G24
	if v != T {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(n) {
		goto u
	}
	w = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(e, base.F64_convert_i32_s(U*(w-n&3))) != 0 {
		b = w
		goto a
	}
	goto b
u:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_gt(e, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	x = n & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto w
	}
	y = 1
	if uint32(y) < uint32(x) {
		b = y
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
w:
	if x == 0 {
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
p:
	ab = m.G26
	if f != ab {
		goto x
	}
	if l0 == l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G26
	if ac != ad {
		goto c
	}
	H = -1
	I = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if I != H {
		goto y
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		b = H
		goto a
	}
y:
	return base.B2i32(0 < I)
q:
	Z = m.G25
	if z != Z {
		goto c
	}
	aa = Fn6852(m, l0, l1)
	a = m.M
	return aa
r:
	A = 3
	p = g & A
	B = o & A
	if !(uint32(p) <= uint32(B)) {
		k = -1
		goto d
	}
	if !(uint32(B) <= uint32(p)) {
		k = 1
		goto d
	}
	C = 3
	D = int32(uint32(g) >> (uint(C) % 32))
	E = (D - int32(uint32(o)>>(uint(C)%32))) * (1 - p)
	if E != 0 {
		k = E
		goto d
	}
	h = D
	goto s
x:
	af = m.G30
	if f != af {
		goto z
	}
	if l0 == l1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G30
	if J != ag {
		goto A
	}
	ah = Fn6853(m, l0, l1)
	a = m.M
	return ah
z:
	ak = m.G31
	if f != ak {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G31
	if K != al {
		goto B
	}
	am = Fn6855(m, l0, l1)
	a = m.M
	return am
A:
	ai = m.G31
	if J != ai {
		goto c
	}
	aj = Fn6854(m, l0, l1)
	a = m.M
	return aj
B:
	an = m.G30
	if K != an {
		goto c
	}
	ao = Fn6856(m, l0, l1)
	a = m.M
	return ao
o:
	ap = m.G22
	if c == ap {
		goto g
	}
	aq = m.G21
	if c == aq {
		goto g
	}
	ar = m.G5
	if c != ar {
		goto C
	}
g:
	as = m.G22
	j = base.B2i32(c == as)
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		b = j
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = j
	goto a
C:
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = at
	goto D
l:
	O = 0 - i
	goto m
k:
	aw = m.G22
	if d == aw {
		goto h
	}
	ax = m.G21
	if d == ax {
		goto h
	}
	ay = m.G5
	if d != ay {
		goto E
	}
h:
	az = m.G22
	l = base.B2i32(d == az)
F:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
E:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = aA
	goto F
}
func Fn7371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[214])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[215])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[214])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[214])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn7547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[216])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[217])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[216])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[216])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn7726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, L, b, r, l, n, s, o, N, O, t, P, u, Q, v, c int32
	var R, d, w, S, T, U, V, W, p, X, Y, Z, aa, e, ab, ac int32
	var ad, f, ae, af, ag, g, x, y, h, z, A, i, B, C, D, ah int32
	var E, ai, j, F, G, H, I, J, aj, K, ak, al, k int32
	var am, an int64
	_, _, _, _ = W, aa, ad, ag
	q = 0
	L = m.G0
	b = L - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	r = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	if l3 == q {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 9252
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 122704
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, e+122245, b+16)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if i == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	D = m.G1
	Fn7562(m, D+9136, 893, D+2283)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
l:
	ah = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < E {
		goto m
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = E + 1
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if j == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = m.G5
	if 1073741823 < J {
		k = aj
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	ak = m.G5
	if K != 0 {
		k = ak
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = m.G5
	k = al
	goto e
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f + 9252
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, f+122245, b+48)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto k
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 9252
	X = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, p+107563, b)
	a = m.M
	goto a
h:
	o = 0
	N = m.G1
	O = Fn7687(m, l3, l1+l2<<2, b+96, o, b+112, l2, l, N+9252, o)
	a = m.M
	if O < o {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t != 0 {
		c = t
		goto o
	}
	P = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < u {
		goto p
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = u + 1
p:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	c = v
o:
	if l2 != 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto n
	}
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d != 0 {
		goto l
	}
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w + 9252
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, w+107563, b+80)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	goto h
}
func Fn7734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94949
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+122245, b)
	a = m.M
a:
	I = m.G1
	Fn7562(m, I+94741, 1012, I+2283)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn7562(m, N+94741, 1012, N+2283)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	p = Fn7736(m, aj, ai+4092, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[223])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[223]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+968836+B<<2)+2436))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn7687(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+94949, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 94949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+122245, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, L, b, r, l, n, s, o, N, O, t, P, u, Q, v, c int32
	var R, d, w, S, T, U, V, W, p, X, Y, Z, aa, e, ab, ac int32
	var ad, f, ae, af, ag, g, x, y, h, z, A, i, B, C, D, ah int32
	var E, ai, j, F, G, H, I, J, aj, K, ak, al, k int32
	var am, an int64
	_, _, _, _ = W, aa, ad, ag
	q = 0
	L = m.G0
	b = L - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	r = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	if l3 == q {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 9252
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 122704
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, e+122245, b+16)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if i == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	D = m.G1
	Fn7562(m, D+9043, 1625, D+2283)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
l:
	ah = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < E {
		goto m
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = E + 1
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if j == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = m.G5
	if 1073741823 < J {
		k = aj
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	ak = m.G5
	if K != 0 {
		k = ak
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = m.G5
	k = al
	goto e
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f + 9252
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, f+122245, b+48)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto k
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 9252
	X = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, p+107563, b)
	a = m.M
	goto a
h:
	o = 0
	N = m.G1
	O = Fn7687(m, l3, l1+l2<<2, b+96, o, b+112, l2, l, N+9252, o)
	a = m.M
	if O < o {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t != 0 {
		c = t
		goto o
	}
	P = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < u {
		goto p
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = u + 1
p:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	c = v
o:
	if l2 != 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto n
	}
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d != 0 {
		goto l
	}
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w + 9252
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, w+107563, b+80)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	goto h
}
func Fn7763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94949
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+122245, b)
	a = m.M
a:
	H = m.G1
	Fn7562(m, H+94510, 1661, H+2283)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn7562(m, L+94510, 1661, L+2283)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	p = Fn7736(m, ai, ah+4094, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[229])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[230])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+968836+A<<2)+2508))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn7687(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+94949, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < t {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 94949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn7971(m *base.Module) int32 {
	a := m.M
	var A, b, k, B, l, C, n, D, E, F, G, H, I, f, J, o int32
	var K, p, L, N, O, P, Q, R, g, S, q, T, r, U, V, W int32
	var X, Y, Z, h, aa, s, ab, t, ac, ad, ae, af, ag, ah, i, ai int32
	var u, aj, v, w, ak, al, am, an, ao, j, ap, x, aq, y, ar, as int32
	var at, au, av, aw, c, ax, e, z, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = C, H, K, Q, T, Y, ab, ag, aj, ao, aq, av
	A = m.G0
	b = A - 96
	m.G0 = b
	k = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234])))
	C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235]))) = n
		J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
		o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
		K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237]))) = p
			S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
			q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238])))
			T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239]))) = r
				aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
				s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
				ab = m.Env.PyObject_GetOptionalAttr(m, aa, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241]))) = t
					ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233])))
					u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
					aj = m.Env.PyObject_GetOptionalAttr(m, ai, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243]))) = v
						ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
						x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
						aq = m.Env.PyObject_GetOptionalAttr(m, ap, x, b+92)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if y != 0 {
							c = m.G1
							ax = m.G28
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245]))) = ax
							e = m.G9
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250]))) = y
							z = c + 977816
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252]))) = c + 978356
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254]))) = c + 977304
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255]))) = c + 977124
							d = 0
						} else {
							ar = m.Env.PyErr_Occurred(m)
							a = m.M
							if ar != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								as = m.G1
								at = m.G11
								au = *(*int32)(unsafe.Add(a, uint32(at)))
								av = m.Env.PyErr_Format(m, au, as+70190, b+80)
								a = m.M
							}
							aw = m.G1
							*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[250]))) = 0
							d = -1
						}
					} else {
						w = -1
						ak = m.Env.PyErr_Occurred(m)
						a = m.M
						if ak != 0 {
							d = w
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							al = m.G1
							am = m.G11
							an = *(*int32)(unsafe.Add(a, uint32(am)))
							ao = m.Env.PyErr_Format(m, an, al+70190, b+64)
							a = m.M
							d = w
						}
					}
				} else {
					ac = m.Env.PyErr_Occurred(m)
					a = m.M
					if ac != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ad = m.G1
						ae = m.G11
						af = *(*int32)(unsafe.Add(a, uint32(ae)))
						ag = m.Env.PyErr_Format(m, af, ad+70190, b+48)
						a = m.M
					}
					ah = m.G1
					*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[241]))) = 0
					d = -1
				}
			} else {
				U = m.Env.PyErr_Occurred(m)
				a = m.M
				if U != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					V = m.G1
					W = m.G11
					X = *(*int32)(unsafe.Add(a, uint32(W)))
					Y = m.Env.PyErr_Format(m, X, V+70190, b+32)
					a = m.M
				}
				Z = m.G1
				*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[239]))) = 0
				d = -1
			}
		} else {
			L = m.Env.PyErr_Occurred(m)
			a = m.M
			if L != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				N = m.G1
				O = m.G11
				P = *(*int32)(unsafe.Add(a, uint32(O)))
				Q = m.Env.PyErr_Format(m, P, N+70190, b+16)
				a = m.M
			}
			R = m.G1
			*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[237]))) = 0
			d = -1
		}
	} else {
		D = m.Env.PyErr_Occurred(m)
		a = m.M
		if D != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			E = m.G1
			F = m.G11
			G = *(*int32)(unsafe.Add(a, uint32(F)))
			H = m.Env.PyErr_Format(m, G, E+70190, b)
			a = m.M
		}
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[235]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn8180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 41581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn8000(m, Q+41541, 452, Q+3548)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 41581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn8181(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn8137(m, l3, x, b+56, b+72, l2, i, Y+41581)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn8137(m, l3, x, b+56, b+72, l2, i, T+41581)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn8256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, k, ah, i, l, c, x, ai, aj, ak, y, z, al, am, A, B int32
	var q, n, C, an, D, r, b, o, d, ao, ap, E, aq, s, F, t int32
	var G, H, u, v, I, J, ar, as, at, K, L, N, O, P, Q, R int32
	var p, S, T, U, au, w, av, j, V, W, aw, ax, ay, X, e, az int32
	var Y, Z, aa, aA, ab, aB, ac, aC, ad, aD, aE, g, h, aF, ae, f int32
	var af int32
	_ = ak
	ag = m.G0
	k = ag - 16
	m.G0 = k
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ah != 0 {
		af = 0
		goto m
	}
	i = 0
	if l2 == i {
		g = i
		h = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c != 0 {
		goto n
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 115234
	ai = m.G41
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, x+8717, k)
	a = m.M
	y = 0
	g = y
	h = y
b:
	Fn7968(m, h)
	a = m.M
	Fn7968(m, g)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == 0 {
		f = i
		goto a
	}
	ae = m.G1
	Fn8151(m)
	a = m.M
	Fn8000(m, ae+35496, 1451, ae+3548)
	a = m.M
	f = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8013(m, l0)
	a = m.M
	af = f
m:
	m.G0 = k + 16
	return af
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G28
	if z == al {
		goto o
	}
	am = m.G29
	if z != am {
		goto p
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= 1073741823 {
		goto q
	}
	r = 0
	b = c
	o = 0
f:
	d = r
r:
	if o != 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = m.G28
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != ap {
		goto t
	}
	if E <= d {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(aq+d<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F < 1073741824 {
		H = F
		u = s
		goto g
	}
	v = s
h:
	Q = d + 1
	R = v
u:
	p = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	if p == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	U = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[258])))
	w = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[259])))
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, au, w, av)
	a = m.M
	if j == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		e = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	e = j
i:
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = m.Env.PySequence_Contains(m, e, az)
	a = m.M
	if 0 <= Y {
		goto w
	}
	g = e
	h = b
	goto b
p:
	q = 0
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n == q {
		g = q
		h = q
		goto b
	}
	C = 0
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = *(*int32)(unsafe.Add(a, uint32(an)+112))
	if D == C {
		g = C
		h = n
		goto b
	}
	r = -1
	b = n
	o = D
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	B = 0
	r = B
	b = c
	o = B
	goto f
e:
	g = 0
	h = b
	goto b
j:
	aA = m.G21
	ab = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ab {
		goto x
	}
	aB = m.G21
	*(*int32)(unsafe.Add(a, uint32(aB))) = ab + 1
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = m.G21
	if 1073741823 < ac {
		f = aC
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	aD = m.G21
	if ad != 0 {
		f = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aE = m.G21
	f = aE
	goto a
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	N = m.G22
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto a
	}
	P = m.G22
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	f = P
	goto a
s:
	I = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		Q = d
		R = I
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto c
	}
	ar = m.G18
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn8024(m, J, as)
	a = m.M
	if at == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	v = u
	goto h
t:
	if E <= d {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		v = t
		goto h
	}
	H = G
	u = t
	goto g
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto y
	}
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, W, ax)
	a = m.M
	if ay == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	X = Fn8003(m, w)
	a = m.M
	if X == 0 {
		goto e
	}
	e = X
	goto i
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if Y == 1 {
		d = Q
		goto r
	}
	goto j
	goto j
}
func Fn8306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 56578
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn8000(m, Q+56538, 2426, Q+3548)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 56578
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn8307(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn8137(m, l3, x, b+56, b+72, l2, i, Y+56578)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn8137(m, l3, x, b+56, b+72, l2, i, T+56578)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn9050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, Q, b, R, k, l, q, S, T, e, g, U, V, W, h, r int32
	var c, s, t, X, Y, d, u, v, Z, aa, ab, ac, i, ad, ae, af int32
	var w, x, y, z, A, B, C, n, D, E, o, F, G, H, I, ag int32
	var J, K, L, f, N, O, P, j int32
	var ah int64
	_, _ = W, af
	p = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	R = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	if l3 == p {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 4900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 122704
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, i+122245, b)
	a = m.M
a:
	P = m.G1
	Fn8890(m, P+4772, 1695, P+2197)
	a = m.M
	j = 0
e:
	m.G0 = b + 64
	return j
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		j = f
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		j = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
	goto e
c:
	L = m.G1
	Fn8890(m, L+4772, 1696, L+2197)
	a = m.M
	f = 0
	goto b
n:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if z == 0 {
		goto o
	}
	C = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[265])))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= D {
		f = n
		goto b
	}
	G = D
	H = n
	I = C + 985008
p:
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	f = ag
	goto b
q:
	y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if y < 0 {
		goto n
	}
	z = y
	goto h
r:
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
s:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Y, b+56, int32(-2147483647), t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto j
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto c
	}
	Z = m.G22
	if d == Z {
		goto k
	}
	aa = m.G21
	if d == aa {
		goto k
	}
	ab = m.G5
	if d != ab {
		goto q
	}
k:
	ac = m.G22
	z = base.B2i32(d == ac)
	goto h
f:
	if l2 != 1 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto d
g:
	S = m.G1
	T = Fn8994(m, l3, l1+l2<<2, b+56, b+52, l2, k, S+4900)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto r
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 4900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 122704
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+122245, b+32)
	a = m.M
	goto a
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto g
o:
	E = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[264])))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		f = o
		goto b
	}
	G = F
	H = o
	I = E + 984960
	goto p
}
func Fn9054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, o, p, u, T, U, d, i, V, W, X, j, v int32
	var q, w, k, x, Y, Z, aa, l, ab, ac, ad, y, z, A, ae, c int32
	var af, ag, r, s, B, C, D, E, F, e, f, G, H, I, J, K int32
	var L, N, g, n, O, P, Q, h int32
	var ah int64
	_, _, _ = X, aa, ad
	t = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	S = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	if l3 == t {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 84641
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 122704
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, l+122245, b+16)
	a = m.M
a:
	Q = m.G1
	Fn8890(m, Q+84508, 1730, Q+2197)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if n == 0 {
		h = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		h = g
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = g
	goto b
h:
	N = m.G1
	Fn8890(m, N+84508, 1730, N+2197)
	a = m.M
	g = 0
	goto g
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ae
n:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = m.G27
	if af == ag {
		goto o
	}
	F = b + 76
	e = 0
	f = c
	G = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	H = Fn8876(m, f, F, G)
	a = m.M
	if e == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if H != 0 {
		g = H
		goto g
	}
	goto h
q:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if k != 0 {
		goto m
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 20686
	Y = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, x+61685, b)
	a = m.M
	goto h
e:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	q = j
	goto d
f:
	T = m.G1
	U = Fn8994(m, l3, l1+l2<<2, b+72, b+68, l2, o, T+84641)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U < 0 {
		goto q
	}
	if l2 != 0 {
		q = d
		goto d
	}
	if d != 0 {
		q = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i + 84641
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i + 122704
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+122245, b+48)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	goto f
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
u:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	F = b + 72
	e = s
	f = r
	G = 2
	goto p
}
func Fn9197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[267])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[268])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[267])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[267])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn9673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, T, b, U, r, s, u, V, W, d, k, X, Y, Z, l, v int32
	var f, w, n, x, aa, y, z, g, ab, o, ac, ad, ae, A, B, af int32
	var C, D, E, F, G, e, H, ag, h, ah, ai, aj, ak, al, p, I int32
	var J, i, K, L, N, O, P, Q, c, q, R, S, j int32
	var am int64
	_, _, _ = Z, ab, ae
	t = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == t {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 93961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+122245, b)
	a = m.M
a:
	G = m.G1
	Fn9512(m, G+93891, 191, G+2533)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		j = c
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = P
	goto b
d:
	K = m.G1
	Fn9512(m, K+93891, 191, K+2533)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = 0
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	O = 0
	if N != 0 {
		c = O
		goto b
	}
	P = O
	Q = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
m:
	ag = m.G2
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	p = Fn9662(m, ah, ag+5277, ai, e, aj, ak, al)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		c = p
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J == 0 {
		P = p
		Q = e
		goto h
	}
	c = p
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)+152))
	C = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if C != 0 {
		e = C
		goto i
	}
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		i = D
		goto d
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	i = F
	goto d
n:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	w = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[270])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[271])))
	if x < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[271]))) = z
	g = *(*int32)(unsafe.Add(a, uint32(y+991332+z<<2)+3172))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ab = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	V = m.G1
	W = Fn9645(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+93961)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 93961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+122245, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn9726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[277])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[278])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[277])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[277])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn9827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[279])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[280])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[279])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[279])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn9863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, at, au, av, aw, ax, c, E, ay, d, az, aA, aB, aC, F int32
	var aD, G, r, H, s, t, I, J, u, K, aE, g, L, v, w, N int32
	var aF, O, x, f, aG, aH, aI, l, y, P, z, Q, aJ, R, A, S int32
	var aK, T, h, B, aL, C, aM, U, V, W, n, X, Y, aN, aO, aP int32
	var Z, aQ, aR, aS, i, aa, ab, aT, ac, ad, ae, o, af, ag, j, ah int32
	var ai, aU, D, p, aj, ak, aV, aW, k, al, am, an, ao, ap, q, aq int32
	var ar, e int32
	_, _ = aS, aW
	as = m.G0
	b = as - 32
	m.G0 = b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	if at == 0 {
		goto q
	}
	av = m.G1
	aw = m.G17
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+54409)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ay = m.G19
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	if l1 == d {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aB&64 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if -1 < F {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aD&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aM = Fn9866(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aM {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	aq = Fn9851(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 1 {
		goto y
	}
	e = ar
	goto a
e:
	Fn9867(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[281])))
	if aO != aP {
		goto z
	}
	Z = Fn9863(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	e = j
	goto a
f:
	aL = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aL
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aE = m.G15
	g = base.B2i32(d == aE)
	goto b
B:
	w = d + 16
	N = v
F:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aF {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aI&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aK = m.G15
	if f == aK {
		h = l
		goto d
	}
	goto c
N:
	Fn9856(m, l0)
	a = m.M
	goto e
z:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[282])))
	aS = m.Env.PyObject_GetOptionalAttr(m, c, aR, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	ae = 0
	o = Fn9827(m, i, b|4, ad+base.B2i32(l3 != ae)|-2147483648, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		j = o
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = Fn9857(m, aV, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	al = Fn9851(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 1 {
		e = ap
		goto a
	}
	Fn9852(m, al, ap, 0)
	a = m.M
	e = ao
	goto a
y:
	Fn9852(m, aq, ar, 0)
	a = m.M
	e = q
	goto a
}
func Fn9987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, r, s, v, t, X, Y, d, j, Z, aa, ab, k int32
	var w, f, x, l, y, ac, z, A, g, ad, n, ae, af, ag, B, C int32
	var ah, D, E, F, G, H, e, I, ai, o, aj, ak, J, al, p, K int32
	var L, h, N, O, P, Q, R, S, c, q, T, U, i int32
	var am int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 17136
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+122245, b)
	a = m.M
a:
	H = m.G1
	Fn9830(m, H+17112, 366, H+2063)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		i = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn9830(m, N+17112, 366, N+2063)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ai = m.G2
	o = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[281])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[286])))
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[287])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	p = Fn9963(m, aj, ai+5435, ak, e, J, J, al)
	a = m.M
	if p == 0 {
		h = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		R = p
		S = e
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto d
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[284])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[285])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ac != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[285]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+995652+A<<2)+1600))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ad = m.Env.PyObject_Init(m, g, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	f = k
	goto e
g:
	t = 0
	X = m.G1
	Y = Fn9948(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+17136, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 17136
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+122245, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn10130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[289])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[290])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[289])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[289])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn10468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[291])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[292])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[291])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[291])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn10496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, at, au, av, aw, ax, c, E, ay, d, az, aA, aB, aC, F int32
	var aD, G, r, H, s, t, I, J, u, K, aE, g, L, v, w, N int32
	var aF, O, x, f, aG, aH, aI, l, y, P, z, Q, aJ, R, A, S int32
	var aK, T, h, B, aL, C, aM, U, V, W, n, X, Y, aN, aO, aP int32
	var Z, aQ, aR, aS, i, aa, ab, aT, ac, ad, ae, o, af, ag, j, ah int32
	var ai, aU, D, p, aj, ak, aV, aW, k, al, am, an, ao, ap, q, aq int32
	var ar, e int32
	_, _ = aS, aW
	as = m.G0
	b = as - 32
	m.G0 = b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	if at == 0 {
		goto q
	}
	av = m.G1
	aw = m.G17
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+54409)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ay = m.G19
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	if l1 == d {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aB&64 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if -1 < F {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aD&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aM = Fn10499(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aM {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	aq = Fn10481(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 1 {
		goto y
	}
	e = ar
	goto a
e:
	Fn10500(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[293])))
	if aO != aP {
		goto z
	}
	Z = Fn10496(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	e = j
	goto a
f:
	aL = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aL
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aE = m.G15
	g = base.B2i32(d == aE)
	goto b
B:
	w = d + 16
	N = v
F:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aF {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aI&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aK = m.G15
	if f == aK {
		h = l
		goto d
	}
	goto c
N:
	Fn10486(m, l0)
	a = m.M
	goto e
z:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[294])))
	aS = m.Env.PyObject_GetOptionalAttr(m, c, aR, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	ae = 0
	o = Fn10468(m, i, b|4, ad+base.B2i32(l3 != ae)|-2147483648, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		j = o
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = Fn10488(m, aV, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	al = Fn10481(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 1 {
		e = ap
		goto a
	}
	Fn10482(m, al, ap, 0)
	a = m.M
	e = ao
	goto a
y:
	Fn10482(m, aq, ar, 0)
	a = m.M
	e = q
	goto a
}
func Fn10758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[295])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[296])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[295])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[295])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn11107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G14
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[297])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12537)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[298])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[297])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G14
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[297])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12537)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G15
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G14
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G14
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+50997)
	a = m.M
	return 0
r:
	aj = m.G15
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G14
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G14
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+50997)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12537)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+50997)
	a = m.M
	return 0
}
func Fn11152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, at, au, av, aw, ax, c, E, ay, d, az, aA, aB, aC, F int32
	var aD, G, r, H, s, t, I, J, u, K, aE, g, L, v, w, N int32
	var aF, O, x, f, aG, aH, aI, l, y, P, z, Q, aJ, R, A, S int32
	var aK, T, h, B, aL, C, aM, U, V, W, n, X, Y, aN, aO, aP int32
	var Z, aQ, aR, aS, i, aa, ab, aT, ac, ad, ae, o, af, ag, j, ah int32
	var ai, aU, D, p, aj, ak, aV, aW, k, al, am, an, ao, ap, q, aq int32
	var ar, e int32
	_, _ = aS, aW
	as = m.G0
	b = as - 32
	m.G0 = b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	if at == 0 {
		goto q
	}
	av = m.G1
	aw = m.G17
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+54409)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ay = m.G19
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	if l1 == d {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aB&64 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if -1 < F {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aD&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aM = Fn11155(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aM {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	aq = Fn11137(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 1 {
		goto y
	}
	e = ar
	goto a
e:
	Fn11156(m, l1, l2, l3, 0)
	a = m.M
	goto x
w:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[299])))
	if aO != aP {
		goto z
	}
	Z = Fn11152(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	e = j
	goto a
f:
	aL = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aL
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aE = m.G15
	g = base.B2i32(d == aE)
	goto b
B:
	w = d + 16
	N = v
F:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aF {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aI&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aK = m.G15
	if f == aK {
		h = l
		goto d
	}
	goto c
N:
	Fn11142(m, l0)
	a = m.M
	goto e
z:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[300])))
	aS = m.Env.PyObject_GetOptionalAttr(m, c, aR, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	ae = 0
	o = Fn11107(m, i, b|4, ad+base.B2i32(l3 != ae)|-2147483648, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		j = o
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = Fn11144(m, aV, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	al = Fn11137(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 1 {
		e = ap
		goto a
	}
	Fn11138(m, al, ap, 0)
	a = m.M
	e = ao
	goto a
y:
	Fn11138(m, aq, ar, 0)
	a = m.M
	e = q
	goto a
}
func Fn11333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 93961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+122245, b)
	a = m.M
a:
	H = m.G1
	Fn11121(m, H+93934, 701, H+2982)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn11121(m, L+93934, 701, L+2982)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	p = Fn11288(m, ai, ah+6116, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[302])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[303])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[303]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+1007444+A<<2)+2952))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn11252(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+93961, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < t {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 93961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn11341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 98573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+122245, b)
	a = m.M
a:
	H = m.G1
	Fn11121(m, H+98380, 839, H+2982)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn11121(m, L+98380, 839, L+2982)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	p = Fn11288(m, ai, ah+6118, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[309])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[310])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[310]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+1007444+A<<2)+3060))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn11252(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+98573, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < t {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 98573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
