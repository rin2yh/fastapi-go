//go:build !arm64 && !amd64

package p119

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p118"
	"unsafe"
)

func Fn238(m *base.Module) int32 {
	a := m.M
	var B, b, o, e, j, C, D, E, F, G, p, i, H, I, J, K int32
	var L, q, f, N, O, P, Q, R, S, T, U, r, c, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, s, d, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, t, g, av, aw, ax, ay, az int32
	var aA, aB, u, h, aC, aD, aE, aF, aG, aH, aI, v, w, x, l, y int32
	var n, z, A, k int32
	var aJ int64
	B = m.G0
	b = B - 80
	m.G0 = b
	o = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		k = o
		goto b
	}
	j = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	F = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	G = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	p = Fn251(m, b+28, b+32, E, F, G, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))) = p
	if p == 0 {
		goto a
	}
	i = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	q = Fn251(m, b+24, b+32, J, K, L, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	r = Fn251(m, b+20, b+32, S, T, U, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = r
	if r == 0 {
		goto a
	}
	c = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	s = Fn251(m, b+16, b+32, af, ag, ah, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	t = Fn251(m, b+12, b+32, as, at, au, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	u = Fn251(m, b+8, b+32, az, aA, aB, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	v = Fn251(m, b+4, b+32, aG, aH, aI, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 80
	return k
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, k, ah, i, l, c, x, ai, aj, ak, y, z, al, am, A, B int32
	var q, n, C, an, D, r, b, o, d, ao, ap, E, aq, s, F, t int32
	var G, H, u, v, I, J, ar, as, at, K, L, N, O, P, Q, R int32
	var p, S, T, U, au, w, av, j, V, W, aw, ax, ay, X, e, az int32
	var aA, Y, Z, aa, aB, ab, aC, ac, aD, ad, aE, aF, g, h, aG, ae int32
	var f, af int32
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
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 82728
	ai = m.G42
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, x+6390, k)
	a = m.M
	y = 0
	g = y
	h = y
b:
	Fn315(m, h)
	a = m.M
	Fn315(m, g)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aG == 0 {
		f = i
		goto a
	}
	ae = m.G1
	Fn586(m)
	a = m.M
	Fn363(m, ae+22065, 619, ae+1587)
	a = m.M
	f = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn382(m, l0)
	a = m.M
	af = f
m:
	m.G0 = k + 16
	return af
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G20
	if z == al {
		goto o
	}
	am = m.G21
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
	ap = m.G20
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
	au = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	w = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Y = m.Env.PySequence_Contains(m, e, aA)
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
	aB = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ab {
		goto x
	}
	aC = m.G12
	*(*int32)(unsafe.Add(a, uint32(aC))) = ab + 1
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = m.G12
	if 1073741823 < ac {
		f = aD
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	aE = m.G12
	if ad != 0 {
		f = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aF = m.G12
	f = aF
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
	N = m.G11
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto a
	}
	P = m.G11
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
	ar = m.G37
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn393(m, J, as)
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
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, W, ax)
	a = m.M
	if ay == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	X = Fn366(m, w)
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
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 72712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, i+88888, b)
	a = m.M
a:
	P = m.G1
	Fn363(m, P+72627, 872, P+1587)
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
	Fn363(m, L+72627, 873, L+1587)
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
	n = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= D {
		f = n
		goto b
	}
	G = D
	H = n
	I = C + 754504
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
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[47])))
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
	Z = m.G11
	if d == Z {
		goto k
	}
	aa = m.G12
	if d == aa {
		goto k
	}
	ab = m.G5
	if d != ab {
		goto q
	}
k:
	ac = m.G11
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
	T = Fn574(m, l3, l1+l2<<2, b+56, b+52, l2, k, S+72712)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 72712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+88888, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		f = o
		goto b
	}
	G = F
	H = o
	I = E + 754440
	goto p
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, J int32
	var K, L, N, O, P, h, n, Q, R, S, i int32
	var ak int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == u {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 15667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+88888, b)
	a = m.M
a:
	S = m.G1
	Fn762(m, S+15648, 440, S+2085)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		i = h
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	P = m.G1
	Fn762(m, P+15648, 441, P+2085)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G28
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = Fn768(m, g, H, I)
	a = m.M
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if J != 0 {
		h = J
		goto i
	}
	goto c
p:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto q
	}
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn774(m, r)
	a = m.M
	if C == 0 {
		goto c
	}
	c = C
	goto d
r:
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
f:
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if f == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn860(m, l3, l1+l2<<2, b+56, b+52, l2, o, V+15667)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		q = d
		goto f
	}
	if d != 0 {
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 15667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+88888, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = t
	g = s
	H = b + 56
	I = 2
	goto o
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, e, ah, l, z, c, f, A, ai, aj, ak, B, al, am, C, D int32
	var E, n, an, F, b, o, q, d, ao, ap, G, aq, r, H, s, I int32
	var J, t, u, K, L, ar, as, at, N, O, v, P, p, Q, R, j int32
	var S, T, au, av, g, U, V, aw, w, ax, ay, W, X, x, h, i int32
	var Y, Z, aa, ab, ac, ad, y, az, ae, k, af int32
	_ = ak
	ag = m.G0
	e = ag - 16
	m.G0 = e
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ah != 0 {
		af = 0
		goto o
	}
	if l2 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = 0
	c = m.Env.PyList_New(m, z)
	a = m.M
	if c == z {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if f != 0 {
		goto p
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 82728
	ai = m.G42
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, A+6390, e)
	a = m.M
	x = 0
g:
	h = x
	i = 0
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if h == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if i == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	y = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az == y {
		k = y
		goto b
	}
	ae = m.G1
	Fn1140(m)
	a = m.M
	Fn956(m, ae+22065, 315, ae+1451)
	a = m.M
	k = y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn969(m, l0)
	a = m.M
	af = k
o:
	m.G0 = e + 16
	return af
p:
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = m.G20
	if B == al {
		goto q
	}
	am = m.G21
	if B != am {
		goto r
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C <= 1073741823 {
		goto s
	}
	b = f
	o = 0
	q = 0
i:
	d = q
j:
	if o != 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = m.G20
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != ap {
		goto u
	}
	if G <= d {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(aq+d<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H < 1073741824 {
		J = H
		t = r
		goto k
	}
	u = r
l:
	v = d + 1
	P = u
v:
	p = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	if p == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(l)+12))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
w:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	g = m.Env.PyObject_VectorcallMethod(m, av, e+8, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if g == 0 {
		x = b
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw <= w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ax+w<<2))) = g
	d = v
	goto j
r:
	E = 0
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto y
	}
	h = 0
	i = E
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
	D = 0
	b = f
	o = D
	q = D
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = *(*int32)(unsafe.Add(a, uint32(an)+112))
	if F == 0 {
		h = n
		i = E
		goto d
	}
	b = n
	o = F
	q = -1
	goto i
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		k = c
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	k = c
	goto b
t:
	K = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		v = d
		P = K
		goto v
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto c
	}
	ar = m.G37
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn981(m, L, as)
	a = m.M
	if at == 0 {
		x = b
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	u = t
	goto l
u:
	if G <= d {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		u = s
		goto l
	}
	J = I
	t = s
	goto k
x:
	ay = m.Env.PyList_Append(m, c, g)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ay != 0 {
		h = b
		i = g
		goto d
	}
	d = v
	goto j
}
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72806
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+88888, b)
	a = m.M
a:
	I = m.G1
	Fn956(m, I+72773, 412, I+1451)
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
	Fn956(m, N+72773, 412, N+1451)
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	p = Fn1139(m, aj, ai+468, ak, f, al, am, an)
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+759572+B<<2)+2832))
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
	Y = Fn1094(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+72806, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 72806
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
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
func Fn1164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, r, s, w, t, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, u int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 13808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+88888, b)
	a = m.M
a:
	I = m.G1
	Fn956(m, I+13690, 458, I+1451)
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
	Fn956(m, N+13690, 458, N+1451)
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	p = Fn1139(m, aj, ai+469, ak, f, al, am, an)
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+759572+B<<2)+2868))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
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
	t = 0
	X = m.G1
	Y = Fn1094(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+13808, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 13808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, r, s, w, t, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, u int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+88888, b)
	a = m.M
a:
	I = m.G1
	Fn956(m, I+75600, 462, I+1451)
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
	Fn956(m, N+75600, 462, N+1451)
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	p = Fn1139(m, aj, ai+470, ak, f, al, am, an)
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+759572+B<<2)+2904))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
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
	t = 0
	X = m.G1
	Y = Fn1094(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+76087, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 76087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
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
	z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 15700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+88888, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn956(m, S+15682, 760, S+1451)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 15700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+88888, b+32)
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
	k = Fn1198(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn1094(m, l3, z, b+56, u, b+72, l2, i, aa+15700, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn1094(m, l3, z, b+56, r, b+72, l2, i, V+15700, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn1260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, as, at, au, av, aw, c, E, ax, d, ay, az, aA, aB, F int32
	var aC, G, r, H, s, t, I, J, u, K, aD, g, L, v, w, N int32
	var aE, O, x, f, aF, aG, aH, l, y, P, z, Q, aI, R, A, S int32
	var aJ, T, h, B, aK, C, aL, U, V, W, n, X, Y, aM, aN, aO int32
	var Z, aP, aQ, aR, i, aa, ab, aS, ac, ad, o, ae, af, j, ag, ah int32
	var aT, D, p, ai, aj, aU, aV, k, ak, al, am, an, ao, q, ap, aq int32
	var e int32
	_, _ = aR, aV
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	if as == 0 {
		goto q
	}
	au = m.G1
	av = m.G38
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+39158)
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
	ax = m.G39
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l1 == d {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aA&64 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < F {
		goto k
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aC&64 == 0 {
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
	aL = Fn1263(m, c)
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
	if 0 <= aL {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ap = Fn1245(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 1 {
		goto y
	}
	e = aq
	goto a
e:
	Fn1264(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[74])))
	if aN != aO {
		goto z
	}
	Z = Fn1260(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = j
	goto a
f:
	aK = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aK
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
	aD = m.G18
	g = base.B2i32(d == aD)
	goto b
B:
	w = d + 16
	N = v
F:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aE {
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
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aH&64 == 0 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == f {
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
	aJ = m.G18
	if f == aJ {
		h = l
		goto d
	}
	goto c
N:
	Fn1250(m, l0)
	a = m.M
	goto e
z:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[75])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	o = Fn1223(m, i, b|4, ad+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		j = o
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = Fn1252(m, aU, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = Fn1245(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = ao
		goto a
	}
	Fn1246(m, ak, ao, 0)
	a = m.M
	e = an
	goto a
y:
	Fn1246(m, ap, aq, 0)
	a = m.M
	e = q
	goto a
}
func Fn2407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, O, b, P, o, p, v, Q, R, e, i, S, T, U, j, w int32
	var f, V, x, W, y, X, k, Y, Z, aa, z, A, ab, c, g, ac int32
	var B, ad, C, ae, af, d, D, E, ag, q, ah, F, ai, aj, ak, al int32
	var r, s, t, G, H, I, J, l, n, K, L, N, h int32
	var am int64
	_, _ = U, aa
	u = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	P = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+88888, b)
	a = m.M
a:
	N = m.G1
	Fn2215(m, N+73632, 728, N+741)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
f:
	g = 0
	if c == g {
		s = g
		t = g
		goto g
	}
	ac = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[78])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if C == 0 {
		goto n
	}
	ae = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = ae
o:
	if d != 0 {
		goto p
	}
	s = 0
	t = c
g:
	Fn2183(m, t)
	a = m.M
	Fn2183(m, s)
	a = m.M
	G = m.G1
	Fn2215(m, G+73632, 729, G+741)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		l = H
		n = g
		goto h
	}
	h = g
	goto b
q:
	ab = m.Env.PyObject_GetAttr(m, f, x)
	a = m.M
	c = ab
	goto f
r:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	V = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[77])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if y == 0 {
		goto q
	}
	X = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, x)
	a = m.M
	c = X
	goto f
d:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto c
e:
	Q = m.G1
	R = Fn2322(m, l3, l1+l2<<2, b+64, b+76, l2, o, Q+74669)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R < 0 {
		goto r
	}
	if l2 != 0 {
		f = e
		goto c
	}
	if e != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, i+88888, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
h:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		h = n
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
	goto b
u:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	l = f
	n = r
	goto h
n:
	af = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = af
	goto o
p:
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
	ag = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[79])))
	ah = m.G5
	if q == ah {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+84))
	aj = m.G10
	if F == aj {
		goto k
	}
	if ai&268435456 == 0 {
		goto k
	}
v:
	ak = m.Env.PyNumber_Remainder(m, q, d)
	a = m.M
	r = ak
w:
	if r != 0 {
		goto u
	}
	s = d
	t = 0
	goto g
k:
	al = m.Env.PyUnicode_Format(m, q, d)
	a = m.M
	r = al
	goto w
}
func Fn2416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, O, b, P, o, p, v, Q, R, e, i, S, T, U, j, w int32
	var f, V, x, W, y, X, k, Y, Z, aa, z, A, ab, c, g, ac int32
	var B, ad, C, ae, af, d, D, E, ag, q, ah, F, ai, aj, ak, al int32
	var r, s, t, G, H, I, J, l, n, K, L, N, h int32
	var am int64
	_, _ = U, aa
	u = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	P = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+88888, b)
	a = m.M
a:
	N = m.G1
	Fn2215(m, N+73524, 796, N+741)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
f:
	g = 0
	if c == g {
		s = g
		t = g
		goto g
	}
	ac = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[78])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if C == 0 {
		goto n
	}
	ae = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = ae
o:
	if d != 0 {
		goto p
	}
	s = 0
	t = c
g:
	Fn2183(m, t)
	a = m.M
	Fn2183(m, s)
	a = m.M
	G = m.G1
	Fn2215(m, G+73524, 797, G+741)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		l = H
		n = g
		goto h
	}
	h = g
	goto b
q:
	ab = m.Env.PyObject_GetAttr(m, f, x)
	a = m.M
	c = ab
	goto f
r:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	V = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[77])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if y == 0 {
		goto q
	}
	X = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, x)
	a = m.M
	c = X
	goto f
d:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto c
e:
	Q = m.G1
	R = Fn2322(m, l3, l1+l2<<2, b+64, b+76, l2, o, Q+74669)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R < 0 {
		goto r
	}
	if l2 != 0 {
		f = e
		goto c
	}
	if e != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, i+88888, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
h:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		h = n
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
	goto b
u:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	l = f
	n = r
	goto h
n:
	af = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = af
	goto o
p:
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
	ag = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[79])))
	ah = m.G5
	if q == ah {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+84))
	aj = m.G10
	if F == aj {
		goto k
	}
	if ai&268435456 == 0 {
		goto k
	}
v:
	ak = m.Env.PyNumber_Remainder(m, q, d)
	a = m.M
	r = ak
w:
	if r != 0 {
		goto u
	}
	s = d
	t = 0
	goto g
k:
	al = m.Env.PyUnicode_Format(m, q, d)
	a = m.M
	r = al
	goto w
}
func Fn2707(m *base.Module, l0 int32) int32 {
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
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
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
	Fn2616(m, b)
	a = m.M
	k = 0
	Fn2616(m, k)
	a = m.M
	l = m.G1
	Fn2629(m, l+68829, 57, l+2013)
	a = m.M
	return k
}
func Fn2874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, n, v, U, w, x, V, y, z, W, g, o int32
	var A, p, B, C, D, E, h, F, q, r, s, X, Y, t, G, Z int32
	var aa, ab, ac, ad, H, I, ae, af, J, ag, ah, ai, aj, ak, K, al int32
	var am, an, ao, c, ap, aq, ar, as, at, j, L, N, au, av, i, O int32
	var k, d, aw, ax, ay, az, aA, l, P, Q, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G27
	if f != R {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G27
	if u != S {
		goto j
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ge(aB, aC) != 0 {
		return 1
	}
c:
	return 0
a:
	return b
f:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto k
	}
	return -1
d:
	return int32(uint32(k^-1) >> 31)
e:
	if i != 0 {
		goto l
	}
	return 1
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = au - av
	goto e
b:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto n
	}
	return -1
i:
	V = m.G26
	if f != V {
		goto o
	}
	y = 1
	if l0 == l1 {
		b = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G26
	if z != W {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto q
	}
	h = int32(uint32(g) >> 3)
r:
	if h == 0 {
		b = y
		goto a
	}
	if h == 1 {
		goto m
	}
	F = h<<2 + 8
	q = l0 + F
	r = l1 + F
	s = h
s:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	t = X - Y
	if uint32(s) < 2 {
		i = t
		goto e
	}
	G = -4
	if t == 0 {
		q = q + G
		r = r + G
		s = s + -1
		goto s
	}
	i = t
	goto e
j:
	T = m.G26
	if u != T {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(n) {
		goto t
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(e, base.F64_convert_i32_s(U*(v-n&3))) != 0 {
		b = v
		goto a
	}
	goto c
t:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto u
	}
	if base.F64_ge(e, float64(0)) == 0 {
		goto c
	}
	return 1
u:
	w = n & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	x = 1
	if uint32(x) < uint32(w) {
		b = x
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto f
v:
	if w == 0 {
		goto c
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
o:
	ab = m.G10
	if f != ab {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
p:
	Z = m.G27
	if z != Z {
		goto b
	}
	aa = Fn2875(m, l0, l1)
	a = m.M
	return aa
q:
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
	goto r
w:
	af = m.G32
	if f != af {
		goto y
	}
	if l0 != l1 {
		goto z
	}
	return 1
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G10
	if ac != ad {
		goto b
	}
	H = -1
	I = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if I != H {
		goto A
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		b = H
		goto a
	}
A:
	return int32(uint32(I^-1) >> 31)
y:
	ak = m.G41
	if f != ak {
		goto b
	}
	if l0 != l1 {
		goto B
	}
	return 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G32
	if J == ag {
		ah = Fn2876(m, l0, l1)
		a = m.M
		return ah
	}
	ai = m.G41
	if J != ai {
		goto b
	}
	aj = Fn2877(m, l0, l1)
	a = m.M
	return aj
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G41
	if K == al {
		am = Fn2878(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G32
	if K != an {
		goto b
	}
	ao = Fn2879(m, l0, l1)
	a = m.M
	return ao
n:
	ap = m.G11
	if c == ap {
		goto g
	}
	aq = m.G12
	if c == aq {
		goto g
	}
	ar = m.G5
	if c != ar {
		goto C
	}
g:
	as = m.G11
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
	if g&2 != 0 {
		goto E
	}
	O = i
F:
	k = O
	goto d
E:
	O = 0 - i
	goto F
k:
	aw = m.G11
	if d == aw {
		goto h
	}
	ax = m.G12
	if d == ax {
		goto h
	}
	ay = m.G5
	if d != ay {
		goto G
	}
h:
	az = m.G11
	l = base.B2i32(d == az)
H:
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
G:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = aA
	goto H
}
func Fn3044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aa, b, ab, s, t, B, ac, ad, g, ae, u, C, af, v, D int32
	var h, ag, E, F, ah, ai, aj, G, H, w, I, x, o, i, p, J int32
	var q, K, ak, L, N, j, al, am, O, P, Q, R, S, d, T, k int32
	var an, ao, ap, aq, c, y, z, U, l, f, e, V, W, r, X, Y int32
	var Z, n int32
	var ar int64
	_, _ = aj, al
	A = 0
	aa = m.G0
	b = aa - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	ab = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	if l3 == A {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s <= -1 {
		goto a
	}
	if s == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 22124
	ag = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if -1 < l2 {
		goto n
	}
	E = h + 5029
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	if -1 < l2 {
		goto p
	}
	F = h + 18628
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, h+88888, b)
	a = m.M
a:
	Z = m.G1
	Fn2990(m, Z+22116, 9, Z+2285)
	a = m.M
	n = 0
b:
	m.G0 = b + 48
	return n
h:
	J = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[84])))
	if K < 1 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ak != 12 {
		goto i
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[84]))) = N
	j = *(*int32)(unsafe.Add(a, uint32(L+781044+N<<2)+984))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	al = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	d = j
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = T + 1
s:
	k = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	c = Fn2985(m, k+639736, an, d, ao, ap, aq)
	a = m.M
	if c != 0 {
		goto t
	}
	y = d
	z = 12
j:
	U = m.G1
	Fn2990(m, U+22116, z, U+2285)
	a = m.M
	f = y
	e = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		n = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		n = e
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = e
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	p = i
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	i = o
	goto d
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= I {
		i = w
		goto d
	}
	x = I
	o = w
	goto e
v:
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	switch l2 {
	case 0:
		goto w
	case 1:
		goto u
	default:
		goto m
	}
g:
	ac = m.G1
	ad = Fn3045(m, l3, l1+l2<<2, b+32, b+44, l2, s, ac+22124)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ad < 0 {
		goto v
	}
	if g != 0 {
		p = g
		goto h
	}
	ae = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[82])))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if C < 1073741824 {
		x = C
		o = u
		goto e
	}
	i = u
	goto d
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	goto g
w:
	af = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[82])))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if D < 1073741824 {
		x = D
		o = v
		goto e
	}
	i = v
	goto d
n:
	E = h + 4318
	goto o
p:
	F = h + 89434
	goto q
t:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= l {
		f = d
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		f = d
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		f = d
		e = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = d
	e = c
	goto c
i:
	am = *(*int32)(unsafe.Add(a, uint32(q)+152))
	O = m.T0[am].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if O != 0 {
		d = O
		goto r
	}
	P = 9
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		y = Q
		z = P
		goto j
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	y = S
	z = P
	goto j
}
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, X, b, p, q, e, Y, n, o, r, s, t, Z, aa, d, u int32
	var v, w, x, y, z, A, B, h, C, c, D, E, ab, ac, i, F int32
	var G, H, I, J, K, L, j, ad, ae, af, N, O, P, f, Q, R int32
	var S, T, k, ag, ah, ai, U, V, W, g int32
	var aj int64
	_, _ = af, ai
	l = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	p = 1
	if p < l2 {
		goto k
	}
	q = p
l:
	e = m.Env.PyTuple_FromArray(m, l1+4, q+-1)
	a = m.M
	if e == 0 {
		g = l
		goto b
	}
	Y = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	if l3 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	if l2 == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
m:
	s = 1
	if l2 < s {
		goto o
	}
	t = s
p:
	Z = m.G1
	aa = Fn3225(m, l3, l1+l2<<2, b+56, b+52, t, n, Z+63478)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto q
	}
	if 0 < l2 {
		c = d
		goto c
	}
	u = (1 - l2) & 7
	if u == 0 {
		z = l2
		goto r
	}
	v = l2
	w = u
s:
	if d == 0 {
		goto e
	}
	x = v + 1
	y = w + -1
	if y != 0 {
		v = x
		w = y
		goto s
	}
	z = x
r:
	if uint32(l2+6) < 7 {
		c = d
		goto c
	}
	A = z + -1
t:
	if d == 0 {
		goto e
	}
	B = A + 8
	if B != 0 {
		A = B
		goto t
	}
	c = d
c:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
u:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ac, b+56, int32(-2147483647), E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if i == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		f = J
		goto h
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	f = L
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = f
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = f
b:
	m.G0 = b + 64
	return g
k:
	q = l2
	goto l
a:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	W = m.G1
	Fn3185(m, W+63243, 206, W+1049)
	a = m.M
	g = l
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+88888, b+32)
	a = m.M
	goto a
v:
	P = m.G1
	Fn3185(m, P+63243, 207, P+1049)
	a = m.M
	f = 0
	goto h
q:
	if d == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+88888, b)
	a = m.M
	goto a
d:
	if l2 < 1 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto c
o:
	t = l2
	goto p
}
func Fn3274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, R, b, S, l, n, r, T, U, e, g, V, W, X, h, s int32
	var c, Y, t, Z, u, aa, i, ab, ac, ad, v, w, ae, d, x, y int32
	var z, af, ag, j, A, o, B, C, D, E, F, ah, G, ai, H, aj int32
	var ak, al, am, I, p, J, K, L, N, f, O, P, Q, k int32
	var an int64
	_, _ = X, ad
	q = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	S = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 89434
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+88888, b)
	a = m.M
a:
	Q = m.G1
	Fn3185(m, Q+45671, 272, Q+1049)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
g:
	x = 273
	if d == 0 {
		p = x
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
m:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483647), z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	o = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		C = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto d
	}
	C = B
n:
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if j == 0 {
		p = x
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ah = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[93])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if H == 0 {
		goto o
	}
	aj = m.G5
	ak = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, G, aj)
	a = m.M
	I = ak
p:
	if 0 <= I {
		goto q
	}
	p = 274
h:
	J = m.G1
	Fn3185(m, J+45671, p, J+1049)
	a = m.M
	f = 0
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		k = f
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
r:
	ae = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	d = ae
	goto g
s:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	Y = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[91])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if u == 0 {
		goto r
	}
	aa = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	d = aa
	goto g
e:
	if l2 != 1 {
		goto l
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
	T = m.G1
	U = Fn3225(m, l3, l1+l2<<2, b+56, b+52, l2, l, T+46041)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < 0 {
		goto s
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, g+88888, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		f = K
		goto j
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	f = N
	goto j
o:
	al = m.G5
	am = m.Env.PyObject_SetAttr(m, c, G, al)
	a = m.M
	I = am
	goto p
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, S, b, T, p, q, t, U, u, V, e, k, W, X, Y, l int32
	var v, h, w, Z, aa, r, ab, i, x, n, ac, ad, ae, y, z, A int32
	var af, ag, ah, B, d, c, C, ai, aj, ak, D, al, E, F, o, G int32
	var H, I, J, K, L, N, O, am, f, g, P, Q, R, j int32
	var an int64
	_, _, _ = Y, ae, ak
	s = 0
	S = m.G0
	b = S - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	T = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	if l3 == s {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 29007
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, n+88888, b+16)
	a = m.M
a:
	R = m.G1
	Fn3477(m, R+28991, 430, R+1979)
	a = m.M
	j = 0
b:
	m.G0 = b + 96
	return j
c:
	if g == 0 {
		j = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		j = f
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = f
	goto b
h:
	Fn3459(m, N)
	a = m.M
	Fn3459(m, L)
	a = m.M
	O = m.G1
	Fn3477(m, O+28991, 431, O+1979)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = 0
	g = am
	goto c
i:
	L = 0
	N = K
	goto h
j:
	K = 0
	goto i
d:
	c = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if c != 0 {
		goto n
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 29754
	ai = m.G19
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, C+48262, b)
	a = m.M
	K = d
	goto i
o:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto p
	}
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, A, ag)
	a = m.M
	if ah == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
p:
	B = Fn3501(m, r)
	a = m.M
	if B == 0 {
		goto j
	}
	d = B
	goto d
q:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if i == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	d = i
	goto d
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	h = l
	goto e
g:
	U = m.G1
	u = 0
	V = Fn3620(m, l3, l1+l2<<2, b+80, b+92, l2, p, U+29007, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V < u {
		goto q
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 29007
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 89434
	W = m.G13
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, k+88888, b+48)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	goto g
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
t:
	al = m.Env.PyObject_GetOptionalAttr(m, d, h, b+80)
	a = m.M
	if al != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
v:
	o = c
w:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = o
		g = h
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		f = o
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = o
	g = h
	goto c
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		L = c
		N = d
		goto h
	}
	o = F
	goto w
}
func Fn3698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, w, U, i, x, p, y, q, z, V, A, W, r, B, s int32
	var C, j, X, Y, Z, aa, D, ab, E, t, u, F, ac, G, H, v int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 30004
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+88888, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn3477(m, S+29997, 733, S+1979)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 30004
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+88888, b+32)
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
	k = Fn3699(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac == 0 {
		g = t
		goto a
	}
	G = t + 1
	H = F + -1
	if H != 0 {
		t = G
		u = u + 4
		F = H
		goto q
	}
	v = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	aa = m.G1
	D = 0
	ab = Fn3620(m, l3, x, b+56, b+72, l2, i, aa+30004, D)
	a = m.M
	if ab < D {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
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
	V = m.G1
	A = 0
	W = Fn3620(m, l3, x, b+56, b+72, l2, i, V+30004, A)
	a = m.M
	if W < A {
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
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, S, b, T, s, t, x, U, V, f, n, W, X, Y, o, y int32
	var h, z, p, A, Z, B, C, i, aa, q, ab, ac, ad, D, E, ae int32
	var F, G, H, I, J, K, d, L, j, af, ag, ah, ai, c, u, v int32
	var N, k, e, g, O, P, r, Q, R, l int32
	var aj int64
	_, _, _ = Y, aa, ad
	w = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	T = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == w {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 12859
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 89434
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, q+88888, b)
	a = m.M
a:
	K = m.G1
	Fn3775(m, K+12852, 50, K+1996)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = e
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		l = e
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto c
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= k {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	g = d
	goto b
d:
	N = m.G1
	Fn3775(m, N+12852, u, N+1996)
	a = m.M
	e = 0
	g = v
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
n:
	j = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	c = Fn3773(m, j+650920, af, d, ag, ah, ai)
	a = m.M
	if c != 0 {
		goto m
	}
	u = 51
	v = d
	goto d
j:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+152))
	F = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if F != 0 {
		d = F
		goto i
	}
	G = 50
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		u = G
		v = H
		goto d
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	u = G
	v = J
	goto d
o:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	z = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	if A < 1 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if Z != 12 {
		goto j
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101]))) = C
	i = *(*int32)(unsafe.Add(a, uint32(B+788260+C<<2)+516))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	aa = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	U = m.G1
	V = Fn3859(m, l3, l1+l2<<2, b+64, b+76, l2, s, U+12859)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < 0 {
		goto o
	}
	if l2 != 0 {
		h = f
		goto e
	}
	if f != 0 {
		h = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 12859
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	W = m.G13
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, n+88888, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn4055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, p, q, v, W, X, e, i, Y, Z, aa, j, w int32
	var d, ab, x, ac, y, ad, k, ae, af, ag, z, A, ah, c, B, C int32
	var ai, aj, ak, al, D, E, F, G, r, am, an, l, ao, ap, h, n int32
	var H, I, aq, J, ar, K, as, at, s, L, f, g, N, O, P, Q int32
	var o, R, S, T, t int32
	var au int64
	_, _ = aa, ag
	u = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	V = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == u {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
a:
	T = m.G1
	Fn3895(m, T+52245, 763, T+820)
	a = m.M
	t = 0
f:
	m.G0 = b + 64
	return t
g:
	B = 766
	C = 0
	if c == C {
		L = B
		goto h
	}
	ai = m.G11
	if c == ai {
		goto i
	}
	aj = m.G12
	if c == aj {
		goto i
	}
	ak = m.G5
	if c != ak {
		goto n
	}
i:
	al = m.G11
	E = base.B2i32(c == al)
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if E == 0 {
		goto p
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	l = 767
	ao = m.G38
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = Fn3901(m, ap, b+60, -2147483647)
	a = m.M
	if h == r {
		f = r
		g = l
		goto b
	}
	n = 0
	Fn3994(m, h, n)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		f = n
		g = l
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		f = n
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = n
	g = l
b:
	Fn3881(m, f)
	a = m.M
	N = m.G1
	Fn3895(m, N+52245, g, N+820)
	a = m.M
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == O {
		t = C
		goto f
	}
	Q = O
	o = P
q:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	t = Q
	goto f
r:
	ah = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	c = ah
	goto g
s:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	ab = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if y == 0 {
		goto r
	}
	ad = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	c = ad
	goto g
d:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	d = j
	goto c
e:
	W = m.G1
	X = Fn3974(m, l3, l1+l2<<2, b+56, b+52, l2, p, W+52261)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto s
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 52261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+88888, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto e
h:
	f = 0
	g = L
	goto b
n:
	D = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if D < 0 {
		f = c
		g = B
		goto b
	}
	E = D
	goto o
p:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[108])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto v
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	s = as
w:
	if s != 0 {
		Q = s
		o = d
		goto q
	}
	L = 768
	goto h
v:
	at = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	s = at
	goto w
}
func Fn4056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, p, q, v, W, X, e, i, Y, Z, aa, j, w int32
	var d, ab, x, ac, y, ad, k, ae, af, ag, z, A, ah, c, B, C int32
	var ai, aj, ak, al, D, E, F, G, r, am, an, l, ao, ap, h, n int32
	var H, I, aq, J, ar, K, as, at, s, L, f, g, N, O, P, Q int32
	var o, R, S, T, t int32
	var au int64
	_, _ = aa, ag
	u = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	V = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == u {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 51873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
a:
	T = m.G1
	Fn3895(m, T+51857, 770, T+820)
	a = m.M
	t = 0
f:
	m.G0 = b + 64
	return t
g:
	B = 773
	C = 0
	if c == C {
		L = B
		goto h
	}
	ai = m.G11
	if c == ai {
		goto i
	}
	aj = m.G12
	if c == aj {
		goto i
	}
	ak = m.G5
	if c != ak {
		goto n
	}
i:
	al = m.G11
	E = base.B2i32(c == al)
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if E == 0 {
		goto p
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	l = 774
	ao = m.G38
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = Fn3901(m, ap, b+60, -2147483647)
	a = m.M
	if h == r {
		f = r
		g = l
		goto b
	}
	n = 0
	Fn3994(m, h, n)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		f = n
		g = l
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		f = n
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = n
	g = l
b:
	Fn3881(m, f)
	a = m.M
	N = m.G1
	Fn3895(m, N+51857, g, N+820)
	a = m.M
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == O {
		t = C
		goto f
	}
	Q = O
	o = P
q:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	t = Q
	goto f
r:
	ah = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	c = ah
	goto g
s:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	ab = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if y == 0 {
		goto r
	}
	ad = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	c = ad
	goto g
d:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	d = j
	goto c
e:
	W = m.G1
	X = Fn3974(m, l3, l1+l2<<2, b+56, b+52, l2, p, W+51873)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto s
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 51873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+88888, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto e
h:
	f = 0
	g = L
	goto b
n:
	D = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if D < 0 {
		f = c
		g = B
		goto b
	}
	E = D
	goto o
p:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[110])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto v
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	s = as
w:
	if s != 0 {
		Q = s
		o = d
		goto q
	}
	L = 775
	goto h
v:
	at = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	s = at
	goto w
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, Q, b, R, l, n, r, S, T, e, f, U, V, W, g, s int32
	var c, t, u, X, Y, h, v, w, i, Z, aa, ab, x, y, z, A int32
	var ac, B, ad, C, ae, af, d, D, E, F, ag, ah, G, H, o, I int32
	var J, K, p, L, j, N, O, P, k int32
	var ai int64
	_, _ = W, ab
	q = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	R = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == q {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 30520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+88888, b)
	a = m.M
a:
	P = m.G1
	Fn3895(m, P+30504, 784, P+820)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		k = j
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
d:
	L = m.G1
	Fn3895(m, L+30504, p, L+820)
	a = m.M
	j = 0
	goto h
m:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if C == 0 {
		goto n
	}
	ae = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = ae
o:
	D = 788
	if d == 0 {
		p = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
p:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	G = m.Env.PyObject_VectorcallMethod(m, ah, b+56, int32(-2147483647), F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto e
	}
	o = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		J = o
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto e
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if G != 0 {
		j = G
		goto h
	}
	p = D
	goto d
r:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
s:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, Y, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h != 0 {
		goto m
	}
	p = 787
	goto d
f:
	if l2 != 1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	c = g
	goto b
g:
	S = m.G1
	T = Fn3974(m, l3, l1+l2<<2, b+56, b+52, l2, l, S+30520)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto r
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 30520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 89434
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, f+88888, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
n:
	af = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = af
	goto o
}
func Fn4059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, O, b, P, n, o, r, Q, R, e, h, S, T, U, i, s int32
	var c, V, t, W, u, X, j, Y, Z, aa, v, w, ab, d, k, ac int32
	var ad, ae, af, x, y, z, A, B, C, ag, ah, D, E, F, ai, p int32
	var G, aj, ak, H, I, g, J, f, K, L, N, l int32
	var al int64
	_, _ = U, aa
	q = 0
	O = m.G0
	b = O - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	P = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50378
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+88888, b)
	a = m.M
a:
	N = m.G1
	Fn3895(m, N+50362, 790, N+820)
	a = m.M
	l = 0
d:
	m.G0 = b + 64
	return l
h:
	k = 792
	if d == 0 {
		g = k
		goto b
	}
	ac = m.G11
	if d == ac {
		goto i
	}
	ad = m.G12
	if d == ad {
		goto i
	}
	ae = m.G5
	if d != ae {
		goto n
	}
i:
	af = m.G11
	y = base.B2i32(d == af)
o:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if y != 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
q:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ah, b+56, int32(-2147483647), C)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if D != 0 {
		f = D
		goto e
	}
	g = 793
b:
	J = m.G1
	Fn3895(m, J+50362, g, J+820)
	a = m.M
	f = 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		l = f
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto d
r:
	ab = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	d = ab
	goto h
s:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	V = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[107])))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if u == 0 {
		goto r
	}
	X = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	d = X
	goto h
f:
	if l2 != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto c
g:
	Q = m.G1
	R = Fn3974(m, l3, l1+l2<<2, b+56, b+52, l2, n, Q+50378)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R < 0 {
		goto s
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 50378
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 89434
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+88888, b+32)
	a = m.M
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
u:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		g = k
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = k
	goto b
n:
	x = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if x < 0 {
		goto u
	}
	y = x
	goto o
p:
	ai = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114])))
	f = ak
	goto e
}
func Fn4275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, Y, Z, e, k, aa, ab, ac, l, w int32
	var f, x, n, y, ad, z, A, g, ae, o, af, ag, ah, B, C, ai int32
	var D, E, F, G, H, c, t, I, J, aj, h, ak, al, am, an, ao int32
	var p, K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ap, V int64
	_, _, _ = ac, ae, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[115])))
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 28278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+88888, b)
	a = m.M
a:
	H = m.G1
	Fn4151(m, H+28208, 34, H+1647)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn4151(m, N+28208, 34, N+1647)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	p = Fn4271(m, ak, aj+2183, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		R = p
		S = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		c = D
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
o:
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 16 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+792116+A<<2)+560))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	ae = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	Y = m.G1
	Z = Fn4258(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+28278)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 28278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+88888, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn4531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, r, s, w, t, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, u int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+88888, b)
	a = m.M
a:
	I = m.G1
	Fn4422(m, I+78819, 34, I+2210)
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
	Fn4422(m, N+78819, 34, N+2210)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	p = Fn4524(m, aj, ai+2334, ak, f, al, am, an)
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+793764+B<<2)+460))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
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
	t = 0
	X = m.G1
	Y = Fn4516(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+79869, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn4601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, d, e int32
	var ab, ac, ad, ae, F, c, G, i, H, I, J, K, f, j, af, ag int32
	var ah, k, L, N, l, O, P, Q, n int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+88888, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	Q = m.G1
	Fn4549(m, Q+5397, 23, Q+1018)
	a = m.M
	n = 0
f:
	m.G0 = b + 80
	return n
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 18628
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+88888, b+32)
	a = m.M
	goto c
n:
	f = d + 2
	goto a
o:
	f = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		n = c
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		n = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = c
	goto f
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		f = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = u
	e = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		f = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ac != 0 {
		goto t
	}
	f = d + 1
	goto a
k:
	Y = m.G1
	Z = Fn4594(m, l3, w, b+56, b+72, l2, g, Y+5591)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn4594(m, l3, w, b+56, b+72, l2, g, T+5591)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ae == 0 {
		goto o
	}
	F = d + 4
	if F != 2 {
		d = F
		e = e + 16
		goto s
	}
	goto b
	goto b
}
func Fn4871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, V, b, W, r, s, x, t, X, Y, d, l, Z, aa, ab, n int32
	var y, g, ac, z, ad, A, ae, o, af, ag, ah, B, C, ai, e, D int32
	var E, F, aj, ak, al, am, G, an, ao, H, c, I, J, ap, aq, ar int32
	var as, K, L, u, p, v, N, O, at, au, h, P, i, j, Q, R int32
	var f, q, S, T, U, k int32
	var av int64
	_, _ = ab, ah
	w = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	W = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == w {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 323
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+88888, b)
	a = m.M
a:
	U = m.G1
	Fn4649(m, U+287, 460, U+1526)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
g:
	D = 463
	E = 0
	if e != 0 {
		goto o
	}
	F = 0
	u = F
	p = F
	v = D
h:
	Fn4624(m, u)
	a = m.M
	N = m.G1
	Fn4649(m, N+287, v, N+1526)
	a = m.M
	if p == 0 {
		f = E
		goto c
	}
	i = E
	j = p
i:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		f = i
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = f
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		k = f
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto b
p:
	ai = m.Env.PyObject_GetAttr(m, g, z)
	a = m.M
	e = ai
	goto g
q:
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
d:
	ac = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[134])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if A == 0 {
		goto p
	}
	ae = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	e = ae
	goto g
e:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
f:
	t = 0
	X = m.G1
	Y = Fn4767(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+323, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto q
	}
	if l2 != 0 {
		g = d
		goto d
	}
	if d != 0 {
		g = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+88888, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
j:
	at = m.G11
	au = m.G12
	if O != 0 {
		goto t
	}
	h = at
u:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		i = h
		j = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	i = h
	j = c
	goto i
o:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[135])))
	al = m.Env.PyObject_GetOptionalAttr(m, e, ak, b+64)
	a = m.M
	if al != 0 {
		goto v
	}
	am = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < G {
		goto w
	}
	an = m.G11
	*(*int32)(unsafe.Add(a, uint32(an))) = G + 1
w:
	ao = m.G11
	c = ao
x:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ap = m.G11
	if c == ap {
		goto l
	}
	aq = m.G12
	if c == aq {
		goto l
	}
	ar = m.G5
	if c != ar {
		goto y
	}
l:
	as = m.G11
	O = base.B2i32(c == as)
	goto j
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H != 0 {
		c = H
		goto x
	}
	u = e
	p = 0
	v = D
	goto h
y:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto j
	}
	u = K
	p = c
	v = 464
	goto h
t:
	h = au
	goto u
}
func Fn4890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+88888, b)
	a = m.M
a:
	I = m.G1
	Fn4649(m, I+45985, 518, I+1526)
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
	Fn4649(m, N+45985, 518, N+1526)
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	p = Fn4830(m, aj, ai+2465, ak, f, al, am, an)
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[137]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+794900+B<<2)+2904))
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
	Y = Fn4767(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+46041, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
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
func Fn5136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 44978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+88888, b)
	a = m.M
a:
	H = m.G1
	Fn5010(m, H+44927, 117, H+1176)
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
	Fn5010(m, L+44927, 117, L+1176)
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
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	p = Fn5138(m, ai, ah+2685, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+798356+A<<2)+1112))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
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
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn5114(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+44978)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 44978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+88888, b+32)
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
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, Z, b, aa, s, t, D, u, ab, ac, d, j, ad, ae, af, k int32
	var E, c, ag, F, ah, G, ai, l, aj, ak, al, H, I, am, g, J int32
	var K, L, an, N, ao, O, ap, aq, h, ar, P, as, Q, at, au, n int32
	var v, w, R, e, S, x, y, o, z, A, B, T, p, q, U, V int32
	var f, r, W, X, Y, i int32
	var av int64
	_, _ = af, al
	C = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	aa = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == C {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 76087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+88888, b)
	a = m.M
a:
	Y = m.G1
	Fn5179(m, Y+75943, 27, Y+2553)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	J = 28
	K = 0
	if g != 0 {
		goto l
	}
	L = 0
	v = L
	w = L
h:
	R = 0
	y = v
	o = R
	z = w
	A = R
	B = J
i:
	Fn5163(m, y)
	a = m.M
	Fn5163(m, z)
	a = m.M
	Fn5163(m, A)
	a = m.M
	T = m.G1
	Fn5179(m, T+75943, B, T+2553)
	a = m.M
	if o == 0 {
		f = K
		goto c
	}
	p = K
	q = o
m:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		f = p
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		f = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		i = f
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = f
	goto b
n:
	am = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	g = am
	goto g
o:
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	ag = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if G == 0 {
		goto n
	}
	ai = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	g = ai
	goto g
e:
	if l2 != 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	u = 0
	ab = m.G1
	ac = Fn5226(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, ab+76087, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < u {
		goto o
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 76087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+88888, b+32)
	a = m.M
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
r:
	e = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if e != 0 {
		goto s
	}
	y = g
	o = 0
	z = h
	A = n
	B = J
	goto i
l:
	an = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[153])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if O == 0 {
		goto t
	}
	ap = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	h = ap
u:
	if h != 0 {
		goto v
	}
	v = g
	w = 0
	goto h
t:
	aq = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	h = aq
	goto u
v:
	ar = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[154])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if Q == 0 {
		goto w
	}
	at = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	n = at
x:
	if n != 0 {
		goto r
	}
	v = g
	w = h
	goto h
w:
	au = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	n = au
	goto x
s:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	S = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if S != 0 {
		p = S
		q = e
		goto m
	}
	x = 0
	y = x
	o = e
	z = x
	A = x
	B = 29
	goto i
}
func Fn5691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, Y, Z, e, k, aa, ab, ac, l, w int32
	var f, x, n, y, ad, z, A, g, ae, o, af, ag, ah, B, C, ai int32
	var D, E, F, G, H, c, t, I, J, aj, h, ak, al, am, an, ao int32
	var p, K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ap, V int64
	_, _, _ = ac, ae, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[155])))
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 55137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+88888, b)
	a = m.M
a:
	H = m.G1
	Fn5565(m, H+55078, 156, H+1102)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn5565(m, N+55078, 156, N+1102)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	p = Fn5681(m, ak, aj+2988, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		R = p
		S = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		c = D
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
o:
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[156])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[157])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 16 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+801908+A<<2)+936))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	ae = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	Y = m.G1
	Z = Fn5674(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+55137)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 55137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+88888, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn6121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, D, al, E, F, d, am, s, an, G, c, ao, t int32
	var H, ap, f, I, J, o, K, p, q, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, i, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, e, aB, B, aC int32
	var ac, j, ad, ae, k, C, af, r, ag, ah, ai, g int32
	var l, n int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto j
	}
i:
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[163])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 40 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+805076+F<<2)+424))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	am = m.Env.PyObject_Init(m, d, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	g = d
a:
	m.G0 = b + 32
	return g
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
d:
	s = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if G == s {
		g = s
		goto a
	}
	g = G
	goto a
k:
	t = c + h
	if t < 6 {
		f = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		f = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	I = c & 3
	if uint32(c) < 4 {
		O = 0
		goto l
	}
	J = 0
	o = J
	K = J
m:
	p = f + o
	q = l1 + o
	L = 16
	aq = *(*int32)(unsafe.Add(a, uint32(q+L)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*int32)(unsafe.Add(a, uint32(p+N))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*int32)(unsafe.Add(a, uint32(p+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = at
	u = K + N
	if c&2147483644 != u {
		o = o + L
		K = u
		goto m
	}
	if I == 0 {
		goto f
	}
	O = u
l:
	P = O << 2
	v = f + P
	w = P + l1 + 16
	Q = I
n:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	R = 4
	S = Q + -1
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto n
	}
f:
	i = m.Env.PyTuple_New(m, h)
	a = m.M
	if i != 0 {
		goto o
	}
	k = 0
b:
	if h < 1 {
		goto p
	}
	C = f + c<<2
	af = c
q:
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	ai = af + 1
	if ai < t {
		C = C + 4
		af = ai
		goto q
	}
p:
	if f == b {
		g = k
		goto a
	}
	m.Env.PyMem_Free(m, f)
	a = m.M
	g = k
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	x = i + 16
	y = f + c<<2
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		V = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aw
t:
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		X = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = ax
u:
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	Y = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		x = x + Y
		y = y + Y
		goto s
	}
r:
	az = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[163])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 40 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[163]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+805076+ab<<2)+424))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	aB = m.Env.PyObject_Init(m, e, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	j = e
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		k = j
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	if ac == B {
		j = B
		goto h
	}
	j = ac
	goto h
}
func Fn6637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, y, S, i, z, p, A, q, B, r, T, U, s, C, t int32
	var D, j, V, W, X, u, Y, Z, E, v, w, F, aa, G, H, x int32
	var d, e, ab, ac, ad, ae, I, c, f, k, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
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
	z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+88888, b)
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
	Fn6328(m, Q+79191, 596, Q+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+88888, b+32)
	a = m.M
	goto c
n:
	g = d + 2
	goto a
o:
	g = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = c
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		h = c
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = x
	e = b + 72 + x<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		g = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ac != 0 {
		goto s
	}
	g = d + 1
	goto a
k:
	u = 0
	Y = m.G1
	Z = Fn6525(m, l3, z, b+56, u, b+72, l2, i, Y+79869, u)
	a = m.M
	if Z < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	T = m.G1
	U = Fn6525(m, l3, z, b+56, r, b+72, l2, i, T+79869, r)
	a = m.M
	if U < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ae == 0 {
		goto o
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto r
	}
	goto b
	goto b
}
func Fn6816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 40133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+88888, b)
	a = m.M
a:
	H = m.G1
	Fn6677(m, H+40099, 195, H+1615)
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
	Fn6677(m, L+40099, 195, L+1615)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	p = Fn6798(m, ai, ah+3653, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[168])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+809460+A<<2)+1108))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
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
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn6784(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+40133)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 40133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+88888, b+32)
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
func Fn7007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+89043)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G37
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 45009
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+39742, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G76
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G39
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+7142)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn6952(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn6978(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G76
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 3299
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+48817)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G39
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn6962(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[174])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3299, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn6962(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn6978(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[175])))
	J = 0
	Fn6960(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[174])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G37
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G18
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G18
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G18
	e = base.B2i32(f == a4)
	goto b
}
func Fn7331(m *base.Module) int32 {
	a := m.M
	var S, b, T, l, U, n, d, V, W, o, e, X, Y, p, q, r int32
	var f, Z, aa, s, g, ab, t, h, ac, ad, u, i, ae, af, v, j int32
	var ag, ah, w, x, ai, y, z, A, aj, B, C, D, ak, E, F, G int32
	var al, H, I, k, am, an, J, K, ao, L, c, ap, aq, ar, as, at int32
	var au, av, N, O, P, aw, ax, Q, R int32
	var ay, az, aA int64
	S = m.G0
	b = S - 32
	m.G0 = b
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[185]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	az = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, ai, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[201])))
	B = m.G5
	C = m.Env.PySlice_New(m, aj, B, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[202]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[203])))
	E = m.G5
	F = m.Env.PySlice_New(m, E, ak, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[205])))
	H = m.G5
	I = m.Env.PySlice_New(m, H, al, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[206]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[211]))) = L
	if L == 0 {
		goto a
	}
	c = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	N = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(aA, int64(32))
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[221]))) = P
	if P == 0 {
		goto a
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = m.G1
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[222]))) = Q
	if Q != 0 {
		R = 0
		goto b
	}
a:
	R = -1
b:
	m.G0 = b + 32
	return R
}
func Fn7683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, am, an, E, ao, ap, aq, ar, F, u, as, G, at, au, b, v int32
	var H, av, aw, I, J, K, n, ax, L, ay, o, p, w, q, N, O int32
	var x, az, aA, l, d, f, g, e, aB, aC, P, aD, y, Q, z, R int32
	var S, A, B, T, U, aE, aF, aG, h, i, j, C, aH, V, k, W int32
	var X, Y, Z, aa, r, ab, ac, ad, ae, af, s, ag, ah, D, ai, aI int32
	var aj, t, ak, al int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch am {
	case 0:
		goto l
	case 1:
		goto m
	default:
		ab = 0
	}
n:
	return ab
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	if s == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		aj = D
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = aI
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return aj
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7522(m, l0)
	a = m.M
	ab = r
	goto n
c:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		r = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	r = aa
	goto b
p:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = d
	goto c
a:
	Fn7474(m, j)
	a = m.M
	Fn7474(m, h)
	a = m.M
	C = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aH == C {
		r = C
		goto b
	}
	V = m.G1
	Fn7684(m)
	a = m.M
	Fn7499(m, V+76087, i, V+2191)
	a = m.M
	r = C
	goto b
q:
	T = m.T0[f].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if T == 0 {
		goto r
	}
	ac = l
	ad = d
	ae = T
	af = f
	goto h
j:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = m.G20
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB != aC {
		goto s
	}
	if g < P {
		goto t
	}
	k = e
	goto c
d:
	if f != 0 {
		goto q
	}
	g = l
	e = d
	goto j
m:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	if l2 == x {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = aA
	d = O
	f = az
	goto d
l:
	an = m.G5
	if l2 == an {
		goto v
	}
	E = 0
	if l2 == E {
		goto w
	}
	ao = m.G1
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+22475)
	a = m.M
w:
	h = E
	i = 603
	j = 0
	goto a
v:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[223])))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto x
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, u, F)
	a = m.M
	b = at
y:
	v = 609
	if b != 0 {
		goto z
	}
	h = 0
	i = v
	j = 0
	goto a
x:
	au = m.Env.PyObject_GetAttr(m, u, F)
	a = m.M
	b = au
	goto y
z:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = m.G20
	if H == av {
		goto A
	}
	aw = m.G21
	if H != aw {
		goto B
	}
A:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		g = 0
		e = b
		goto j
	}
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = 0
	o = K
	p = b
	w = J
	q = K
C:
	if 1073741823 < w {
		l = o
		d = p
		f = q
		goto d
	}
	N = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		l = o
		d = p
		f = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	l = o
	d = p
	f = q
	goto d
B:
	n = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if n == 0 {
		h = 0
		i = v
		j = b
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if L == 0 {
		h = n
		i = v
		j = b
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	o = -1
	p = n
	w = ay
	q = L
	goto C
u:
	h = O
	i = 610
	j = x
	goto a
g:
	ac = g + 1
	ad = e
	ae = B
	af = 0
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
	B = A
	goto g
s:
	if g < P {
		goto D
	}
	k = e
	goto c
t:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aD+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if Q < 1073741824 {
		S = Q
		A = y
		goto k
	}
	B = y
	goto g
D:
	z = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		B = z
		goto g
	}
	S = R
	A = z
	goto k
r:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		k = d
		goto c
	}
	aE = m.G37
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = Fn7533(m, U, aF)
	a = m.M
	if aG != 0 {
		goto p
	}
	h = d
	i = 609
	j = 0
	goto a
}
func Fn7707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, Q, b, R, l, n, r, S, T, e, f, U, V, W, g, s int32
	var c, t, u, X, Y, h, v, w, i, Z, aa, ab, x, y, z, A int32
	var ac, B, ad, C, ae, af, d, D, E, F, ag, ah, G, H, o, I int32
	var J, K, p, L, j, N, O, P, k int32
	var ai int64
	_, _ = W, ab
	q = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	R = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == q {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 30520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+88888, b)
	a = m.M
a:
	P = m.G1
	Fn7499(m, P+30467, 850, P+2191)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		k = j
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
d:
	L = m.G1
	Fn7499(m, L+30467, p, L+2191)
	a = m.M
	j = 0
	goto h
m:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[226])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if C == 0 {
		goto n
	}
	ae = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = ae
o:
	D = 852
	if d == 0 {
		p = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
p:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	G = m.Env.PyObject_VectorcallMethod(m, ah, b+56, int32(-2147483647), F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto e
	}
	o = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		J = o
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto e
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if G != 0 {
		j = G
		goto h
	}
	p = D
	goto d
r:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
s:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, Y, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h != 0 {
		goto m
	}
	p = 851
	goto d
f:
	if l2 != 1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	c = g
	goto b
g:
	S = m.G1
	T = Fn7624(m, l3, l1+l2<<2, b+56, b+52, l2, l, S+30520)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto r
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 30520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 89434
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, f+88888, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
n:
	af = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = af
	goto o
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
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
	z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 14517
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+88888, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn7766(m, S+14496, 238, S+1722)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 14517
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+88888, b+32)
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
	k = Fn7875(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn7840(m, l3, z, b+56, u, b+72, l2, i, aa+14517, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn7840(m, l3, z, b+56, r, b+72, l2, i, V+14517, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn7913(m *base.Module) int32 {
	a := m.M
	var P, b, k, Q, l, e, R, n, f, S, T, o, g, U, V, p int32
	var q, W, r, h, X, Y, s, t, Z, u, aa, v, ab, w, ac, ad int32
	var x, y, ae, z, A, B, C, D, i, af, ag, E, F, ah, G, c int32
	var ai, aj, ak, H, d, I, al, J, j, am, an, K, L, ao, N, O int32
	var ap, aq, ar int64
	P = m.G0
	b = P - 32
	m.G0 = b
	k = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	ap = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))) = n
	if n == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[237]))) = o
	if o == 0 {
		goto a
	}
	g = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245]))) = u
	if u == 0 {
		goto a
	}
	aa = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	v = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[247]))) = w
	if w == 0 {
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = m.G1
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[248]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[250]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[252]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[254]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[259]))) = G
	if G == 0 {
		goto a
	}
	c = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263]))) = H
	if H == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	I = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[265]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[270]))) = N
	if N != 0 {
		O = 0
		goto b
	}
a:
	O = -1
b:
	m.G0 = b + 32
	return O
}
func Fn8121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, V, b, W, l, n, s, o, X, Y, e, g, Z, aa, ab, h int32
	var t, c, u, v, w, ac, x, ad, i, ae, af, ag, y, z, ah, A int32
	var B, ai, C, aj, D, ak, al, d, E, F, G, am, an, j, H, p int32
	var I, J, K, L, N, O, P, Q, q, R, f, S, T, U, k int32
	var ao int64
	_, _ = ab, ag
	r = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == r {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 38220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, i+88888, b)
	a = m.M
a:
	U = m.G1
	Fn7925(m, U+38202, 817, U+2114)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
g:
	B = 0
	if B <= A {
		goto m
	}
	q = 820
h:
	R = m.G1
	Fn7925(m, R+38202, q, R+2114)
	a = m.M
	f = B
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		k = f
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	ah = m.Env.PyObject_SetAttr(m, c, w, v)
	a = m.M
	A = ah
	goto g
o:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[273])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+76))
	if x == 0 {
		goto n
	}
	ad = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, w, v)
	a = m.M
	A = ad
	goto g
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	c = h
	goto b
f:
	o = 0
	X = m.G1
	Y = Fn8017(m, l3, l1+l2<<2, b+56, o, b+52, l2, l, X+38220, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < o {
		goto o
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 38220
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+88888, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
m:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[274])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if D == 0 {
		goto q
	}
	ak = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = ak
r:
	E = 821
	if d == 0 {
		q = E
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
s:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, an, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	p = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		J = p
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	J = I
t:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if j == 0 {
		q = E
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		f = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	f = Q
	goto i
q:
	al = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = al
	goto r
}
func Fn8123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, S, b, T, l, n, t, o, U, V, e, g, W, X, Y, h int32
	var u, c, Z, v, aa, w, ab, i, ac, ad, ae, x, y, af, d, z int32
	var A, ag, B, C, ah, ai, aj, ak, D, j, E, F, al, G, am, H int32
	var an, ao, p, I, J, K, L, N, ap, q, O, aq, ar, k, f, P int32
	var Q, R, r int32
	var as int64
	var at float64
	_, _ = Y, ae
	s = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	T = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == s {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 39252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, i+88888, b)
	a = m.M
a:
	R = m.G1
	Fn7925(m, R+39234, 828, R+2114)
	a = m.M
	r = 0
g:
	m.G0 = b + 80
	return r
h:
	z = 0
	A = 833
	if d == z {
		I = A
		goto m
	}
	ag = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[276])))
	if d != B {
		goto n
	}
	j = 1
c:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if j == 0 {
		goto o
	}
	al = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[277])))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if H == 0 {
		goto p
	}
	an = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	p = an
q:
	if p != 0 {
		k = p
		f = c
		goto b
	}
	I = 834
m:
	J = 0
	K = I
r:
	Fn7909(m, J)
	a = m.M
	L = m.G1
	Fn7925(m, L+39234, K, L+2114)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N != 0 {
		k = 0
		f = N
		goto b
	}
	r = z
	goto g
s:
	af = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	d = af
	goto h
t:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	Z = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if w == 0 {
		goto s
	}
	ab = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	d = ab
	goto h
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = h
	goto d
f:
	o = 0
	U = m.G1
	V = Fn8017(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, U+39252, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < o {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 39252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	W = m.G13
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+88888, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
b:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	r = k
	goto g
o:
	ap = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[276])))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		k = q
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[276])))
	k = ar
	f = c
	goto b
n:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = m.G26
	if C == ah {
		ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
		j = ai & 1
		goto c
	}
	aj = m.G27
	if C == aj {
		at = *(*float64)(unsafe.Add(a, uint32(d)+8))
		j = base.F64_eq(at, float64(0))
		goto c
	}
	ak = m.Env.PyObject_RichCompare(m, d, B, int32(2))
	a = m.M
	D = Fn8048(m, ak)
	a = m.M
	if D < 0 {
		J = d
		K = A
		goto r
	}
	j = D
	goto c
p:
	ao = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	p = ao
	goto q
}
func Fn8326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, as, at, au, av, aw, c, E, ax, d, ay, az, aA, aB, F int32
	var aC, G, r, H, s, t, I, J, u, K, aD, g, L, v, w, N int32
	var aE, O, x, f, aF, aG, aH, l, y, P, z, Q, aI, R, A, S int32
	var aJ, T, h, B, aK, C, aL, U, V, W, n, X, Y, aM, aN, aO int32
	var Z, aP, aQ, aR, i, aa, ab, aS, ac, ad, o, ae, af, j, ag, ah int32
	var aT, D, p, ai, aj, aU, aV, k, ak, al, am, an, ao, q, ap, aq int32
	var e int32
	_, _ = aR, aV
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	if as == 0 {
		goto q
	}
	au = m.G1
	av = m.G38
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+39158)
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
	ax = m.G39
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l1 == d {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aA&64 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < F {
		goto k
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aC&64 == 0 {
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
	aL = Fn8329(m, c)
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
	if 0 <= aL {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ap = Fn8311(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 1 {
		goto y
	}
	e = aq
	goto a
e:
	Fn8330(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[278])))
	if aN != aO {
		goto z
	}
	Z = Fn8326(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = j
	goto a
f:
	aK = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aK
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
	aD = m.G18
	g = base.B2i32(d == aD)
	goto b
B:
	w = d + 16
	N = v
F:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aE {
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
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aH&64 == 0 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == f {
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
	aJ = m.G18
	if f == aJ {
		h = l
		goto d
	}
	goto c
N:
	Fn8316(m, l0)
	a = m.M
	goto e
z:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[279])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	o = Fn8288(m, i, b|4, ad+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		j = o
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = Fn8318(m, aU, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = Fn8311(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = ao
		goto a
	}
	Fn8312(m, ak, ao, 0)
	a = m.M
	e = an
	goto a
y:
	Fn8312(m, ap, aq, 0)
	a = m.M
	e = q
	goto a
}
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, y, S, i, z, p, A, q, B, r, T, U, s, C, t int32
	var D, j, V, W, X, u, Y, Z, E, v, w, F, aa, G, H, x int32
	var d, e, ab, ac, ad, ae, I, c, f, k, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[281])))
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
	z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 62547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+88888, b)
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
	Fn8555(m, Q+62522, 305, Q+2168)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 62547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+88888, b+32)
	a = m.M
	goto c
n:
	g = d + 2
	goto a
o:
	g = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = c
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		h = c
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = x
	e = b + 72 + x<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		g = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ac != 0 {
		goto s
	}
	g = d + 1
	goto a
k:
	u = 0
	Y = m.G1
	Z = Fn8685(m, l3, z, b+56, u, b+72, l2, i, Y+62547, u)
	a = m.M
	if Z < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	T = m.G1
	U = Fn8685(m, l3, z, b+56, r, b+72, l2, i, T+62547, r)
	a = m.M
	if U < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ae == 0 {
		goto o
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto r
	}
	goto b
	goto b
}
func Fn8737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, U, b, V, o, p, w, q, W, X, d, j, Y, Z, aa, k int32
	var x, r, y, ab, s, ac, f, z, l, ad, ae, af, A, B, C, ag int32
	var ah, ai, D, c, aj, ak, t, u, E, F, G, H, e, g, I, J int32
	var K, L, N, O, P, Q, h, n, R, S, T, i int32
	var al int64
	_, _ = aa, af
	v = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	V = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == v {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 35832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+88888, b)
	a = m.M
a:
	T = m.G1
	Fn8555(m, T+35727, 334, T+2168)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	Q = m.G1
	Fn8555(m, Q+35727, 335, Q+2168)
	a = m.M
	h = 0
	goto i
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G28
	if aj == ak {
		goto n
	}
	e = 0
	g = c
	I = b + 60
	J = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	K = Fn8545(m, g, I, J)
	a = m.M
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if K != 0 {
		h = K
		goto i
	}
	goto c
p:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto q
	}
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, C, ah)
	a = m.M
	if ai == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn8562(m, s)
	a = m.M
	if D == 0 {
		goto c
	}
	c = D
	goto d
r:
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
f:
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[283])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[284])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ab, s, ac)
	a = m.M
	if f == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	r = k
	goto f
h:
	q = 0
	W = m.G1
	X = Fn8685(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, W+35832, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < q {
		goto r
	}
	if l2 != 0 {
		r = d
		goto f
	}
	if d != 0 {
		r = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 35832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+88888, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = u
	g = t
	I = b + 56
	J = 2
	goto o
}
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, U, b, V, o, p, w, q, W, X, d, j, Y, Z, aa, k int32
	var x, r, y, ab, s, ac, f, z, l, ad, ae, af, A, B, C, ag int32
	var ah, ai, D, c, aj, ak, t, u, E, F, G, H, e, g, I, J int32
	var K, L, N, O, P, Q, h, n, R, S, T, i int32
	var al int64
	_, _ = aa, af
	v = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	V = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == v {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 35832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+88888, b)
	a = m.M
a:
	T = m.G1
	Fn8555(m, T+35802, 341, T+2168)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	Q = m.G1
	Fn8555(m, Q+35802, 342, Q+2168)
	a = m.M
	h = 0
	goto i
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G28
	if aj == ak {
		goto n
	}
	e = 0
	g = c
	I = b + 60
	J = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	K = Fn8545(m, g, I, J)
	a = m.M
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if K != 0 {
		h = K
		goto i
	}
	goto c
p:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto q
	}
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, C, ah)
	a = m.M
	if ai == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn8562(m, s)
	a = m.M
	if D == 0 {
		goto c
	}
	c = D
	goto d
r:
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
f:
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[283])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[285])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ab, s, ac)
	a = m.M
	if f == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	r = k
	goto f
h:
	q = 0
	W = m.G1
	X = Fn8685(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, W+35832, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < q {
		goto r
	}
	if l2 != 0 {
		r = d
		goto f
	}
	if d != 0 {
		r = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 35832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+88888, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = u
	g = t
	I = b + 56
	J = 2
	goto o
}
func Fn9039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Q, b, R, o, p, v, S, T, d, k, U, V, W, l, w int32
	var e, X, x, Y, y, Z, n, aa, ab, ac, z, A, ad, f, g, ae int32
	var af, c, B, C, ag, ah, D, E, F, G, H, ai, aj, ak, al, q int32
	var r, s, I, J, am, K, t, L, h, i, N, O, P, j int32
	var an int64
	_, _ = W, ac
	u = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	R = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, n+88888, b)
	a = m.M
a:
	P = m.G1
	Fn8860(m, P+56571, 354, P+2241)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
g:
	g = 0
	if f == g {
		r = g
		s = g
		goto h
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[288])))
	c = m.Env.PyNumber_Rshift(m, f, af)
	a = m.M
	if c != 0 {
		goto o
	}
	r = 0
	s = f
h:
	Fn8835(m, s)
	a = m.M
	Fn8835(m, r)
	a = m.M
	I = m.G1
	Fn8860(m, I+56571, 356, I+2241)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		h = J
		i = g
		goto c
	}
	j = g
	goto b
p:
	ad = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	f = ad
	goto g
q:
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
d:
	X = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[287])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if y == 0 {
		goto p
	}
	Z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	f = Z
	goto g
e:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto d
f:
	S = m.G1
	T = Fn8960(m, l3, l1+l2<<2, b+64, b+76, l2, o, S+56581)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < 0 {
		goto q
	}
	if l2 != 0 {
		e = d
		goto d
	}
	if d != 0 {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, k+88888, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto f
c:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		j = i
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = i
	goto b
i:
	if 1073741823 < t {
		goto j
	}
	L = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	h = e
	i = K
	goto c
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	K = q
	t = am
	goto i
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto k
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = m.G26
	if ag != ah {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&1 == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto w
	}
	h = e
	i = c
	goto c
l:
	if q != 0 {
		goto t
	}
	r = c
	s = 0
	goto h
u:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[289])))
	al = m.Env.PyNumber_And(m, c, ak)
	a = m.M
	q = al
	goto l
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D&2 == 0 {
		H = G
		goto x
	}
	H = 1073741824 - G
x:
	ai = m.Env.PyLong_FromLong(m, H&65535)
	a = m.M
	q = ai
	goto l
w:
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	K = c
	t = F
	goto i
}
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Q, b, R, o, p, v, S, T, d, k, U, V, W, l, w int32
	var e, X, x, Y, y, Z, n, aa, ab, ac, z, A, ad, f, g, ae int32
	var af, c, B, C, ag, ah, D, E, F, G, H, ai, aj, ak, al, q int32
	var r, s, I, J, am, K, t, L, h, i, N, O, P, j int32
	var an int64
	_, _ = W, ac
	u = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	R = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 34148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, n+88888, b)
	a = m.M
a:
	P = m.G1
	Fn8860(m, P+34138, 358, P+2241)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
g:
	g = 0
	if f == g {
		r = g
		s = g
		goto h
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[290])))
	c = m.Env.PyNumber_Rshift(m, f, af)
	a = m.M
	if c != 0 {
		goto o
	}
	r = 0
	s = f
h:
	Fn8835(m, s)
	a = m.M
	Fn8835(m, r)
	a = m.M
	I = m.G1
	Fn8860(m, I+34138, 360, I+2241)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		h = J
		i = g
		goto c
	}
	j = g
	goto b
p:
	ad = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	f = ad
	goto g
q:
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
d:
	X = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[287])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if y == 0 {
		goto p
	}
	Z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	f = Z
	goto g
e:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto d
f:
	S = m.G1
	T = Fn8960(m, l3, l1+l2<<2, b+64, b+76, l2, o, S+34148)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < 0 {
		goto q
	}
	if l2 != 0 {
		e = d
		goto d
	}
	if d != 0 {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 34148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, k+88888, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto f
c:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		j = i
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = i
	goto b
i:
	if 1073741823 < t {
		goto j
	}
	L = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	h = e
	i = K
	goto c
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	K = q
	t = am
	goto i
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto k
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = m.G26
	if ag != ah {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&1 == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto w
	}
	h = e
	i = c
	goto c
l:
	if q != 0 {
		goto t
	}
	r = c
	s = 0
	goto h
u:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[289])))
	al = m.Env.PyNumber_And(m, c, ak)
	a = m.M
	q = al
	goto l
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D&2 == 0 {
		H = G
		goto x
	}
	H = 1073741824 - G
x:
	ai = m.Env.PyLong_FromLong(m, H&65535)
	a = m.M
	q = ai
	goto l
w:
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	K = c
	t = F
	goto i
}
func Fn9077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, aa, r, ab, s, ac, o, ad, g, t, u, ae, af, ag, v int32
	var c, ah, w, ai, x, aj, ak, d, y, z, al, am, p, q, A, B int32
	var C, D, f, h, E, F, an, ao, i, G, H, I, J, ap, aq, K int32
	var e, L, ar, N, as, O, P, at, au, Q, k, l, R, S, j, av int32
	var T, aw, U, ax, V, W, X, Y, n int32
	Z = m.G0
	b = Z - 16
	m.G0 = b
	aa = m.G26
	r = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < r {
		goto n
	}
	ab = m.G26
	*(*int32)(unsafe.Add(a, uint32(ab))) = r + 1
n:
	s = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ac, o, ad)
	a = m.M
	if g == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	c = g
e:
	ah = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[293])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if x == 0 {
		goto p
	}
	aj = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = aj
q:
	if d == 0 {
		j = c
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = m.G28
	if al == am {
		goto r
	}
	f = 0
	h = d
	E = b + 12
	F = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	i = Fn8850(m, h, E, F)
	a = m.M
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[295])))
	K = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	e = m.Env.PyObject_VectorcallMethod(m, aq, b+8, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		goto i
	}
	ar = m.G26
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = N
	if N != 0 {
		goto i
	}
	as = m.G26
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if e == 0 {
		goto a
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[296])))
	Q = 0
	k = Fn8974(m, e, au, Q)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == Q {
		goto t
	}
	if 1073741823 < l {
		n = k
		goto d
	}
	R = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
d:
	m.G0 = b + 16
	return n
a:
	Y = m.G1
	Fn8860(m, Y+53028, 672, Y+2241)
	a = m.M
	n = 0
	goto d
k:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto a
f:
	av = m.G26
	T = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < T {
		goto l
	}
	aw = m.G26
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = U
	if U != 0 {
		goto l
	}
	ax = m.G26
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
l:
	if j == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto a
	}
	X = j
	goto k
c:
	j = 0
	goto f
o:
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u == 0 {
		goto u
	}
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_GivenExceptionMatches(m, u, af)
	a = m.M
	if ag == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	v = Fn8866(m, o)
	a = m.M
	if v == 0 {
		goto c
	}
	c = v
	goto e
p:
	ak = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = ak
	goto q
r:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
v:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	f = q
	h = p
	E = b + 8
	F = 2
	goto s
t:
	if 1073741823 < l {
		goto a
	}
	S = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto a
	}
	X = e
	goto k
}
func Fn9236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = m.G38
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+39158)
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
	ay = m.G39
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
	aM = Fn9239(m, c)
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
	aq = Fn9222(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 1 {
		goto y
	}
	e = ar
	goto a
e:
	Fn9240(m, l1, l2, l3, 0)
	a = m.M
	goto x
w:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[297])))
	if aO != aP {
		goto z
	}
	Z = Fn9236(m, c, l1, l2, l3)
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
	aE = m.G18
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
	aK = m.G18
	if f == aK {
		h = l
		goto d
	}
	goto c
N:
	Fn9227(m, l0)
	a = m.M
	goto e
z:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[298])))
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
	o = Fn9204(m, i, b|4, ad+base.B2i32(l3 != ae)|-2147483648, ae)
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
	aW = Fn9228(m, aV, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	al = Fn9222(m, l0, k, b+28)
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
	Fn9223(m, al, ap, 0)
	a = m.M
	e = ao
	goto a
y:
	Fn9223(m, aq, ar, 0)
	a = m.M
	e = q
	goto a
}
func Fn9379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, l, Z, aa, ab, n int32
	var x, g, y, o, z, ac, A, B, c, ad, p, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, q int32
	var K, L, i, N, O, P, Q, R, S, d, r, T, U, j int32
	var ao, k int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[299])))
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 13808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, p+88888, b)
	a = m.M
a:
	I = m.G1
	Fn9206(m, I+13656, 173, I+2134)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn9206(m, N+13656, 173, N+2134)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	q = Fn9381(m, aj, ai+5059, ak, f, al, am, an)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, 0)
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
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[301])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ac != 40 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[301]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+834260+B<<2)+1644))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ad = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn9333(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+13808, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 13808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+88888, b+32)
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
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, c, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[299])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 10487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+88888, b)
	a = m.M
a:
	I = m.G1
	Fn9206(m, I+10338, 179, I+2134)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn9206(m, N+10338, 179, N+2134)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	p = Fn9381(m, aj, ai+5060, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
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
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[306])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[307])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 36 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[307]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+834260+B<<2)+1680))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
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
	Y = Fn9333(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+10487, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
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
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, c, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[299])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15995
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+88888, b)
	a = m.M
a:
	I = m.G1
	Fn9206(m, I+15840, 198, I+2134)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn9206(m, N+15840, 198, N+2134)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	p = Fn9381(m, aj, ai+5062, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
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
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[311])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[312])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 36 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[312]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+834260+B<<2)+1752))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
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
	Y = Fn9333(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+15995, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 15995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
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
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, l, Z, aa, ab, n int32
	var x, g, y, o, z, ac, A, B, c, ad, p, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, q int32
	var K, L, i, N, O, P, Q, R, S, d, r, T, U, j int32
	var ao, k int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[299])))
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 13808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, p+88888, b)
	a = m.M
a:
	I = m.G1
	Fn9206(m, I+13624, 366, I+2134)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn9206(m, N+13624, 366, N+2134)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	q = Fn9381(m, aj, ai+5064, ak, f, al, am, an)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, 0)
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
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[316])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[317])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ac != 40 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[317]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+834260+B<<2)+1788))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ad = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn9333(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+13808, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 13808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+88888, b+32)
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
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[299])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 10487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+88888, b)
	a = m.M
a:
	I = m.G1
	Fn9206(m, I+10307, 372, I+2134)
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
	Fn9206(m, N+10307, 372, N+2134)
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	p = Fn9381(m, aj, ai+5065, ak, f, al, am, an)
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[320])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[321])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[321]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+834260+B<<2)+1824))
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
	Y = Fn9333(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+10487, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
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
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, c, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[299])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15995
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+88888, b)
	a = m.M
a:
	I = m.G1
	Fn9206(m, I+15807, 380, I+2134)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn9206(m, N+15807, 380, N+2134)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[327])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	p = Fn9381(m, aj, ai+5066, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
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
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[324])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[325])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 36 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[325]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+834260+B<<2)+1860))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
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
	Y = Fn9333(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+15995, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 15995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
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
func Fn9717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[329])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+88888, b)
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
	Fn9467(m, Q+59347, 578, Q+2593)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 59363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+88888, b+32)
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
	k = Fn9718(m, e, f)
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
	Z = Fn9620(m, l3, x, b+56, b+72, l2, i, Y+59363)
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
	U = Fn9620(m, l3, x, b+56, b+72, l2, i, T+59363)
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
func Fn9730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[331])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 82263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+88888, b)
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
	Fn9467(m, Q+82241, 731, Q+2593)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 82263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+88888, b+32)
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
	k = Fn9728(m, l0, e, f)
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
	Z = Fn9620(m, l3, x, b+56, b+72, l2, i, Y+82263)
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
	U = Fn9620(m, l3, x, b+56, b+72, l2, i, T+82263)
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
func Fn9740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, T, b, U, n, o, r, V, W, e, j, X, Y, Z, k, s int32
	var c, aa, t, ab, u, ac, l, ad, ae, af, v, w, ag, f, x, y int32
	var z, ah, A, B, C, ai, D, aj, E, ak, al, d, F, am, G, an int32
	var H, ao, ap, p, I, J, K, L, N, O, P, g, h, Q, R, S int32
	var i int32
	var aq int64
	_, _ = Z, af
	q = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	U = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == q {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 4177
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+88888, b)
	a = m.M
a:
	S = m.G1
	Fn9467(m, S+4152, 789, S+2593)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	x = 0
	if f != 0 {
		goto l
	}
	K = 794
m:
	L = 0
	N = K
n:
	Fn9445(m, L)
	a = m.M
	O = m.G1
	Fn9467(m, O+4152, N, O+2593)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		i = x
		goto b
	}
	g = x
	h = P
c:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		i = g
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	goto b
o:
	ag = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	f = ag
	goto g
p:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	aa = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[333])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if u == 0 {
		goto o
	}
	ac = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	f = ac
	goto g
e:
	if l2 != 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	V = m.G1
	W = Fn9620(m, l3, l1+l2<<2, b+64, b+76, l2, n, V+4177)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto p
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 4177
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+88888, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ah = m.G5
	if f != ah {
		goto s
	}
	A = m.G11
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		g = A
		h = c
		goto c
	}
	C = m.G11
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	g = C
	h = c
	goto c
s:
	ai = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[333])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if E == 0 {
		goto t
	}
	ak = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = ak
u:
	F = 796
	if d == 0 {
		K = F
		goto m
	}
	am = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[334])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if H == 0 {
		goto v
	}
	ao = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	p = ao
w:
	if p == 0 {
		L = d
		N = F
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	g = p
	h = c
	goto c
t:
	al = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = al
	goto u
v:
	ap = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	p = ap
	goto w
}
func Fn9824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, h, c, ag, ah, q, z, ai, aj, ak, d, A, al, am, an, B int32
	var ao, ap, C, D, E, j, aq, F, G, H, ar, as, k, b, i, e int32
	var at, au, I, av, r, J, s, K, L, t, u, N, O, aw, ax, ay int32
	var P, Q, R, S, T, v, U, l, V, W, az, X, Y, aA, aB, aC int32
	var aD, Z, w, aa, aE, ab, n, ac, ad, x, f, g, o, aF, ae, p int32
	var y int32
	_, _ = an, aC
	af = m.G0
	h = af - 32
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto m
	case 1:
		goto n
	default:
		y = 0
	}
h:
	m.G0 = h + 32
	return y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9496(m, l0)
	a = m.M
	y = p
	goto h
a:
	Fn9445(m, f)
	a = m.M
	o = 0
	Fn9445(m, o)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == o {
		p = o
		goto b
	}
	ae = m.G1
	Fn9634(m)
	a = m.M
	Fn9467(m, ae+22065, g, ae+2593)
	a = m.M
	p = o
	goto b
e:
	f = x
	g = 1940
	goto a
c:
	e = k
o:
	if i != 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = m.G20
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if at != au {
		goto q
	}
	if I <= e {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(av+e<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J < 1073741824 {
		L = J
		t = r
		goto i
	}
	u = r
j:
	v = e + 1
	U = u
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	if l == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if X != 0 {
		goto s
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y + 10607
	aA = m.G19
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, Y+48262, h+16)
	a = m.M
	f = b
	g = 1941
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	if l2 == H {
		x = G
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = as
	b = G
	i = ar
	goto c
m:
	ah = m.G5
	if l2 == ah {
		goto t
	}
	q = 0
	z = 1940
	if l2 == q {
		f = q
		g = z
		goto a
	}
	ai = m.G1
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+22475)
	a = m.M
	f = q
	g = z
	goto a
t:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = A + 82728
		al = m.G42
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = m.Env.PyErr_Format(m, am, A+6390, h)
		a = m.M
		x = 0
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = m.G20
	if B == ao {
		goto u
	}
	ap = m.G21
	if B != ap {
		goto v
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C <= 1073741823 {
		goto w
	}
	k = 0
	b = d
	i = 0
	goto c
v:
	E = 1940
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto x
	}
	f = 0
	g = E
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	D = 0
	k = D
	b = d
	i = D
	goto c
x:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	if F == 0 {
		f = j
		g = E
		goto a
	}
	k = -1
	b = j
	i = F
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		ab = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = aE
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	y = ab
	goto h
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		p = R
		goto b
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	p = T
	goto b
p:
	N = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if N != 0 {
		v = e
		U = N
		goto r
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto d
	}
	aw = m.G37
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = Fn9507(m, O, ax)
	a = m.M
	if ay == 0 {
		x = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	u = t
	goto j
q:
	if I <= e {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		u = s
		goto j
	}
	L = K
	t = s
	goto i
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = m.Env.PySequence_Contains(m, X, aD)
	a = m.M
	if !(0 <= Z) {
		f = b
		g = 1941
		goto a
	}
	if Z != 0 {
		e = v
		goto o
	}
	goto k
	goto k
}
func Fn10019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, l, n, t, o, S, T, e, g, U, V, W, h int32
	var u, d, X, v, Y, w, Z, i, aa, ab, ac, x, y, ad, c, p int32
	var z, q, ae, f, A, af, ag, B, C, D, E, F, G, H, r, I int32
	var J, K, L, j, N, O, P, k int32
	var ah int64
	_, _ = W, ac
	s = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	R = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	if l3 == s {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+88888, b)
	a = m.M
a:
	P = m.G1
	Fn9872(m, P+74179, 440, P+2403)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
g:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		q = p
		goto m
	}
	z = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	q = z
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ae = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[337])))
	if f == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
o:
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[338])))
	B = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483647), f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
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
	if B == 0 {
		goto b
	}
	j = B
p:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		k = j
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = j
	goto d
q:
	ad = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	c = ad
	goto g
r:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	X = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[336])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if w == 0 {
		goto q
	}
	Z = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	c = Z
	goto g
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
	d = h
	goto c
f:
	o = 0
	S = m.G1
	T = Fn9955(m, l3, l1+l2<<2, b+56, o, b+52, l2, l, S+74669, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < o {
		goto r
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+88888, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
b:
	L = m.G1
	Fn9872(m, L+74179, 441, L+2403)
	a = m.M
	j = 0
	goto p
n:
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		J = r
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto b
	}
	J = I
t:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn10087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, A, ab, q, r, B, s, C, t, ac, ad, D, ae, E, af int32
	var F, u, ag, g, ah, ai, aj, h, G, H, i, I, v, j, J, ak int32
	var K, al, L, w, am, d, k, an, N, ao, e, ap, O, P, Q, aq int32
	var ar, as, l, R, S, T, U, V, x, at, y, z, n, o, W, X int32
	var c, p, Y, Z, f int32
	var au int64
	_, _, _ = aj, ap, as
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 18232
	ap = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	O = e + 4318
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 1 {
		goto s
	}
	P = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	if l2 < 1 {
		goto u
	}
	Q = e + 18628
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, e+88888, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	T = m.G1
	Fn10033(m, T+18207, 24, T+1388)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		f = c
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		f = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = c
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		c = o
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		c = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto c
k:
	if y == 0 {
		c = z
		goto c
	}
	n = y
	o = z
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = at
	z = x
	goto k
w:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		y = d
		z = d
		goto k
	}
	V = U
	x = d
	goto l
m:
	an = m.G5
	if d != an {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = m.G5
	if N < 1073741824 {
		V = N
		x = k
		goto l
	}
	n = ao
	o = k
	goto j
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = am
	k = w
	goto m
g:
	switch l2 + -1 {
	case 0:
		v = 0
		goto n
	case 1:
		goto x
	default:
		goto p
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	t = 0
	ac = m.G1
	ad = Fn10079(m, l3, l1+l2<<2, b+56, t, b+72, l2, q, ac+18232, t)
	a = m.M
	if ad < t {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		u = D
		goto y
	}
	ae = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < E {
		goto z
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = E + 1
z:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	u = F
y:
	if l2 != 0 {
		w = u
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		w = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 18232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, g+88888, b+32)
	a = m.M
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto h
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	if v != 0 {
		d = j
		k = v
		goto m
	}
	ak = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < K {
		goto D
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = K + 1
D:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	w = L
	goto f
x:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	v = i
	goto n
q:
	O = e + 5029
	goto r
s:
	P = 1
	goto t
u:
	Q = e + 89434
	goto v
}
